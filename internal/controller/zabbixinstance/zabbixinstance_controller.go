/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package zabbixinstance

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// components lists the Zabbix components in the order used by generateDeployments.
const (
	componentServer     = "server"
	componentWeb        = "web"
	componentAgent      = "agent"
	componentMySQL      = "mysql"
	appNameLabel        = "app.kubernetes.io/name"
	mysqlPasswordKey    = "MYSQL_PASSWORD"
	operatorUserIDField = "userid"
)

var components = []string{componentServer, componentWeb, componentAgent}

// ZabbixInstanceReconciler reconciles a ZabbixInstance object
type ZabbixInstanceReconciler struct {
	client.Client
	Scheme                     *runtime.Scheme
	OperatorConfigMapName      string
	OperatorConfigMapNamespace string
	// DefaultResyncPeriod is the interval after which the authentication settings are checked
	// for changes made in Zabbix. Zero disables the periodic check.
	DefaultResyncPeriod *time.Duration
	ResyncJitter        int
	// NewCaller creates Zabbix API clients authenticated with the operator token. Defaults to
	// zabbixsync.NewCaller.
	NewCaller func(apiURL, token string) (zabbixsync.Caller, error)
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=configmaps;services;secrets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=networking.k8s.io,resources=ingresses,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixusergroups;zabbixroles;zabbixmediatypes,verbs=get;list;watch

func (r *ZabbixInstanceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var zabbixInstance zabbixv1.ZabbixInstance
	if err := r.Get(ctx, req.NamespacedName, &zabbixInstance); err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("ZabbixInstance resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		log.Error(err, "Failed to get ZabbixInstance")
		return ctrl.Result{}, err
	}

	if r.Scheme == nil {
		return ctrl.Result{}, fmt.Errorf("scheme is required to set owner references")
	}

	operatorConfig, err := r.loadOperatorConfig(ctx)
	if err != nil {
		return ctrl.Result{}, err
	}
	applyOperatorDefaults(&zabbixInstance, operatorConfig)
	operatorSecret, err := r.ensureOperatorSecret(ctx, &zabbixInstance)
	if err != nil {
		return ctrl.Result{}, err
	}

	if zabbixInstance.Spec.MySQL != nil && zabbixInstance.Spec.MySQL.Enabled {
		if err := r.reconcileMySQL(ctx, &zabbixInstance); err != nil {
			return ctrl.Result{}, err
		}
	} else if err := r.deleteMySQLResources(ctx, &zabbixInstance); err != nil {
		return ctrl.Result{}, err
	}

	if err := r.reconcileZabbixServices(ctx, &zabbixInstance); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.reconcileWebIngress(ctx, &zabbixInstance); err != nil {
		return ctrl.Result{}, err
	}

	generatedConfig := map[string][]corev1.EnvVar{
		componentServer: nil,
		componentWeb: {
			{Name: "ZBX_SERVER_HOST", Value: zabbixInstance.Name + "-server"},
			{Name: "ZBX_SERVER_PORT", Value: strconv.Itoa(int(zabbixServicePort(zabbixInstance.Spec.ZabbixServer.Service, 10051)))},
		},
		componentAgent: {
			{Name: "ZBX_SERVER_HOST", Value: zabbixInstance.Name + "-server"},
			{Name: "ZBX_SERVER_PORT", Value: strconv.Itoa(int(zabbixServicePort(zabbixInstance.Spec.ZabbixServer.Service, 10051)))},
		},
	}
	for _, component := range []string{componentServer, componentWeb} {
		generatedConfig[component] = mergeEnv(generatedConfig[component], mysqlConnectionConfig(&zabbixInstance, component))
	}
	serviceConfigs, err := r.reconcileServiceConfigs(ctx, &zabbixInstance, operatorConfig, generatedConfig)
	if err != nil {
		return ctrl.Result{}, err
	}

	for i, deployment := range r.generateDeployments(&zabbixInstance) {
		component := components[i]
		serviceConfig := serviceConfigs[component]
		container := &deployment.Spec.Template.Spec.Containers[0]
		if serviceConfig.ConfigMapName != "" {
			container.EnvFrom = append(container.EnvFrom, corev1.EnvFromSource{
				ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: serviceConfig.ConfigMapName},
				},
			})
		}
		container.Env = mergeEnv(container.Env, serviceConfig.SecretEnv)
		if serviceConfig.ConfigHash != "" {
			deployment.Spec.Template.Annotations = map[string]string{configHashAnnotation: serviceConfig.ConfigHash}
		}
		// Inherit the instance labels so that resources are discovered by ArgoCD and other tools,
		// together with the common labels from ZabbixGlobal. The selector labels always win.
		labels := r.resourceLabels(&zabbixInstance, component)
		deployment.Labels = labels
		deployment.Spec.Template.Labels = labels

		if err := r.apply(ctx, &zabbixInstance, deployment); err != nil {
			return ctrl.Result{}, fmt.Errorf("reconcile %s Deployment: %w", component, err)
		}
	}

	webAvailable, err := r.deploymentAvailable(ctx, &zabbixInstance, componentWeb)
	if err != nil {
		return ctrl.Result{}, err
	}
	if !webAvailable {
		if err := r.setReadyCondition(ctx, &zabbixInstance, metav1.ConditionFalse,
			"WebDeploymentUnavailable", "Waiting for the Zabbix web Deployment to become available"); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if err := r.initializeOperatorUser(ctx, &zabbixInstance, operatorSecret); err != nil {
		statusErr := r.setReadyCondition(ctx, &zabbixInstance, metav1.ConditionFalse,
			"OperatorBootstrapFailed", "Zabbix API readiness or operator credential verification failed; see controller logs")
		return ctrl.Result{}, errors.Join(err, statusErr)
	}
	if err := r.setReadyCondition(ctx, &zabbixInstance, metav1.ConditionTrue,
		"OperatorAPIReady", "Zabbix API is reachable and operator credentials are verified"); err != nil {
		return ctrl.Result{}, err
	}

	resync, err := r.reconcileAuthentication(ctx, &zabbixInstance)
	if err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{RequeueAfter: zabbixsync.Jitter(resync, r.ResyncJitter)}, nil
}

func (r *ZabbixInstanceReconciler) setReadyCondition(
	ctx context.Context, instance *zabbixv1.ZabbixInstance, status metav1.ConditionStatus, reason, message string,
) error {
	return r.patchInstanceConditions(ctx, instance, func(conditions *[]metav1.Condition) {
		meta.SetStatusCondition(conditions, metav1.Condition{
			Type:               "Ready",
			Status:             status,
			ObservedGeneration: instance.Generation,
			Reason:             reason,
			Message:            message,
		})
	})
}

func (r *ZabbixInstanceReconciler) patchInstanceConditions(
	ctx context.Context, instance *zabbixv1.ZabbixInstance, update func(*[]metav1.Condition),
) error {
	return r.patchInstanceStatus(ctx, instance, func(status *zabbixv1.ZabbixInstanceStatus) {
		update(&status.Conditions)
	})
}

func (r *ZabbixInstanceReconciler) patchInstanceStatus(
	ctx context.Context, instance *zabbixv1.ZabbixInstance, update func(*zabbixv1.ZabbixInstanceStatus),
) error {
	base := instance.DeepCopy()
	update(&instance.Status)
	if equality.Semantic.DeepEqual(base.Status, instance.Status) {
		return nil
	}
	// No optimistic lock: this controller is the only writer of the status, so a plain merge
	// patch is safe and avoids conflicts caused by a stale informer cache.
	if err := r.Status().Patch(ctx, instance, client.MergeFrom(base)); err != nil {
		return fmt.Errorf("update ZabbixInstance status: %w", err)
	}
	return nil
}

// deploymentAvailable reports whether the Deployment of a component has an available replica.
// Status changes of owned Deployments trigger a new reconcile.
func (r *ZabbixInstanceReconciler) deploymentAvailable(ctx context.Context, z *zabbixv1.ZabbixInstance, component string) (bool, error) {
	deployment := &appsv1.Deployment{}
	key := client.ObjectKey{Namespace: z.Namespace, Name: z.Name + "-" + component}
	if err := r.Get(ctx, key, deployment); err != nil {
		if apierrors.IsNotFound(err) {
			// The cache has not observed the applied Deployment yet.
			return false, nil
		}
		return false, fmt.Errorf("get %s Deployment %s: %w", component, key, err)
	}
	return deployment.Status.AvailableReplicas > 0, nil
}

func (r *ZabbixInstanceReconciler) reconcileZabbixServices(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	serviceConfigs := []*zabbixv1.ZabbixService{
		z.Spec.ZabbixServer.Service,
		z.Spec.ZabbixWebServer.Service,
		z.Spec.ZabbixAgent.Service,
	}
	ports := []corev1.ServicePort{
		{Name: "zabbix-trapper", Port: 10051, TargetPort: intstr.FromInt(10051), Protocol: corev1.ProtocolTCP},
		{Name: "http", Port: 80, TargetPort: intstr.FromInt(8080), Protocol: corev1.ProtocolTCP},
		{Name: "zabbix-agent", Port: 10050, TargetPort: intstr.FromInt(10050), Protocol: corev1.ProtocolTCP},
	}

	for i, component := range components {
		name := z.Name + "-" + component
		port := ports[i]
		service := &corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace, Labels: r.resourceLabels(z, component)},
			Spec: corev1.ServiceSpec{
				Type:     corev1.ServiceTypeClusterIP,
				Selector: map[string]string{appNameLabel: name},
			},
		}
		// Unset fields (clusterIP, nodePort, ...) are left to the API server; they are allocated once
		// and kept, because the operator does not own them.
		if config := serviceConfigs[i]; config != nil {
			if config.Type != "" {
				service.Spec.Type = config.Type
			}
			service.Spec.ClusterIP = config.ClusterIP
			service.Spec.ExternalIPs = config.ExternalIPs
			service.Spec.LoadBalancerIP = config.LoadBalancerIP
			service.Spec.LoadBalancerSourceRanges = config.LoadBalancerSourceRanges
			service.Spec.LoadBalancerClass = config.LoadBalancerClass
			if config.Port != 0 {
				port.Port = config.Port
			}
			port.NodePort = config.NodePort
			service.Annotations = maps.Clone(config.Annotations)
		}
		service.Spec.Ports = []corev1.ServicePort{port}
		if err := r.apply(ctx, z, service); err != nil {
			return fmt.Errorf("reconcile %s Service: %w", component, err)
		}
	}
	return nil
}

func mergeEnv(existing, managed []corev1.EnvVar) []corev1.EnvVar {
	merged := append([]corev1.EnvVar(nil), existing...)
	for _, env := range managed {
		replaced := false
		for i := range merged {
			if merged[i].Name == env.Name {
				merged[i] = env
				replaced = true
				break
			}
		}
		if !replaced {
			merged = append(merged, env)
		}
	}
	return merged
}

func zabbixServicePort(config *zabbixv1.ZabbixService, defaultPort int32) int32 {
	if config != nil && config.Port != 0 {
		return config.Port
	}
	return defaultPort
}

func (r *ZabbixInstanceReconciler) resourceLabels(z *zabbixv1.ZabbixInstance, component string) map[string]string {
	labels := maps.Clone(z.Labels)
	if labels == nil {
		labels = make(map[string]string)
	}
	if z.Spec.ZabbixGlobal != nil {
		maps.Copy(labels, z.Spec.ZabbixGlobal.CommonLabels)
	}
	maps.Copy(labels, r.getLabels(component, z.Name))
	return labels
}

func (r *ZabbixInstanceReconciler) generateDeployments(z *zabbixv1.ZabbixInstance) []*appsv1.Deployment {
	serverDeployment := r.generateDeployment(componentServer, z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixServer.ZabbixBase, z.Spec.ZabbixServer.ZabbixImage, "zabbix-server-mysql")
	webDeployment := r.generateDeployment(componentWeb, z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixWebServer.ZabbixBase, z.Spec.ZabbixWebServer.ZabbixImage, "zabbix-web-nginx-mysql")
	agentDeployment := r.generateDeployment(componentAgent, z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixAgent.ZabbixBase, z.Spec.ZabbixAgent.ZabbixImage, "zabbix-agent2")
	return []*appsv1.Deployment{serverDeployment, webDeployment, agentDeployment}
}

func (r *ZabbixInstanceReconciler) generateDeployment(deploymentType string, name string, ns string, g *zabbixv1.ZabbixGlobal, z *zabbixv1.ZabbixBase, image *zabbixv1.ZabbixImage, defaultImageName string) *appsv1.Deployment {
	image = defaultZabbixImage(image, defaultImageName)
	var port corev1.ContainerPort
	switch deploymentType {
	case componentServer:
		port = corev1.ContainerPort{Name: "zabbix-trapper", ContainerPort: 10051, Protocol: corev1.ProtocolTCP}
	case componentWeb:
		port = corev1.ContainerPort{Name: "http", ContainerPort: 8080, Protocol: corev1.ProtocolTCP}
	case componentAgent:
		port = corev1.ContainerPort{Name: "zabbix-agent", ContainerPort: 10050, Protocol: corev1.ProtocolTCP}
	}
	livenessProbe := z.LivenessProbe
	if livenessProbe == nil {
		livenessProbe = zabbixProbe(deploymentType)
	}
	readinessProbe := z.ReadinessProbe
	if readinessProbe == nil {
		readinessProbe = zabbixProbe(deploymentType)
	}
	startupProbe := z.StartupProbe
	if startupProbe == nil {
		startupProbe = zabbixStartupProbe(deploymentType)
	}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name + "-" + deploymentType,
			Namespace: ns,
			Labels:    r.getLabels(deploymentType, name),
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: new(int32(1)),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					appNameLabel: name + "-" + deploymentType,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: r.getLabels(deploymentType, name),
				},
				Spec: corev1.PodSpec{
					Containers: append([]corev1.Container{
						{
							Name:            deploymentType,
							Image:           r.getImage(g, image),
							Ports:           []corev1.ContainerPort{port},
							Resources:       *z.Resources,
							VolumeMounts:    z.ExtraVolumeMounts,
							LivenessProbe:   livenessProbe,
							ReadinessProbe:  readinessProbe,
							StartupProbe:    startupProbe,
							ImagePullPolicy: image.PullPolicy,
						},
					}, z.ExtraContainers...),
					InitContainers:   z.ExtraInitContainers,
					Volumes:          z.ExtraVolumes,
					SecurityContext:  z.PodSecurityContext,
					NodeSelector:     z.NodeSelector,
					ImagePullSecrets: image.PullSecrets,
				},
			},
		},
	}
}

func zabbixProbe(deploymentType string) *corev1.Probe {
	probe := &corev1.Probe{}
	switch deploymentType {
	case componentWeb:
		probe.HTTPGet = &corev1.HTTPGetAction{
			Path: "/",
			Port: intstr.FromInt(8080),
		}
	default:
		port := int32(10051)
		if deploymentType == componentAgent {
			port = 10050
		}
		probe.TCPSocket = &corev1.TCPSocketAction{Port: intstr.FromInt32(port)}
	}
	return probe
}

func zabbixStartupProbe(deploymentType string) *corev1.Probe {
	probe := zabbixProbe(deploymentType)
	probe.PeriodSeconds = 10
	probe.FailureThreshold = 40
	return probe
}

func defaultZabbixImage(image *zabbixv1.ZabbixImage, defaultName string) *zabbixv1.ZabbixImage {
	if image == nil {
		image = &zabbixv1.ZabbixImage{}
	} else {
		image = image.DeepCopy()
	}
	if image.Name == "" {
		image.Name = defaultName
	}
	if image.PullPolicy == "" {
		image.PullPolicy = corev1.PullIfNotPresent
	}
	return image
}

func (r *ZabbixInstanceReconciler) getImage(g *zabbixv1.ZabbixGlobal, image *zabbixv1.ZabbixImage) string {
	imageRegistry := g.ImageRegistry
	if image.Registry != "" {
		imageRegistry = image.Registry
	}
	imageRepository := g.ImageRepository
	if image.Repository != "" {
		imageRepository = image.Repository
	}
	imageTag := g.ZabbixImageTag
	if image.Tag != "" {
		imageTag = image.Tag
	}
	if image.Name != "" {
		imageRepository = imageRepository + "/" + image.Name
	}
	return imageRegistry + "/" + imageRepository + ":" + imageTag
}

func (r *ZabbixInstanceReconciler) getLabels(deploymentType string, name string) map[string]string {
	return map[string]string{
		appNameLabel:                   name + "-" + deploymentType,
		"app.kubernetes.io/instance":   name + "-" + deploymentType,
		"app.kubernetes.io/component":  deploymentType,
		"app.kubernetes.io/managed-by": "zabbix-operator",
		"app.kubernetes.io/part-of":    name,
	}
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixInstanceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), &zabbixv1.ZabbixInstance{},
		authenticationReferenceIndex, func(obj client.Object) []string {
			return authenticationReferences(obj.(*zabbixv1.ZabbixInstance).Spec.Authentication)
		}); err != nil {
		return err
	}
	return ctrl.NewControllerManagedBy(mgr).
		For(&zabbixv1.ZabbixInstance{}).
		Named("zabbixinstance").
		Watches(&corev1.ConfigMap{}, handler.EnqueueRequestsFromMapFunc(r.mapOperatorConfigToInstances)).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapSecretToInstances)).
		Watches(&zabbixv1.ZabbixUserGroup{}, handler.EnqueueRequestsFromMapFunc(r.mapReferenceToInstances("ZabbixUserGroup"))).
		Watches(&zabbixv1.ZabbixRole{}, handler.EnqueueRequestsFromMapFunc(r.mapReferenceToInstances("ZabbixRole"))).
		Watches(&zabbixv1.ZabbixMediaType{}, handler.EnqueueRequestsFromMapFunc(r.mapReferenceToInstances("ZabbixMediaType"))).
		Owns(&appsv1.Deployment{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Owns(&networkingv1.Ingress{}).
		Complete(r)
}

// mapReferenceToInstances returns a map function that enqueues the ZabbixInstances whose
// authentication settings refer to a resource of the given kind.
func (r *ZabbixInstanceReconciler) mapReferenceToInstances(kind string) handler.MapFunc {
	return func(ctx context.Context, obj client.Object) []reconcile.Request {
		var instances zabbixv1.ZabbixInstanceList
		if err := r.List(ctx, &instances, client.MatchingFields{
			authenticationReferenceIndex: authenticationReference(kind, obj.GetName()),
		}); err != nil {
			logf.FromContext(ctx).Error(err, "Failed to list ZabbixInstances", "kind", kind, "name", obj.GetName())
			return nil
		}
		requests := make([]reconcile.Request, 0, len(instances.Items))
		for _, instance := range instances.Items {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&instance)})
		}
		if kind == "ZabbixUserGroup" {
			group := obj.(*zabbixv1.ZabbixUserGroup)
			for _, target := range group.Status.Targets {
				status := target.GetTargetStatus()
				if status.Name != "" && status.Namespace != "" {
					requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKey{
						Namespace: status.Namespace, Name: status.Name,
					}})
				}
			}
			if name := group.Spec.UserDirectoryName; name != "" {
				var referencingInstances zabbixv1.ZabbixInstanceList
				if err := r.List(ctx, &referencingInstances, client.MatchingFields{
					authenticationReferenceIndex: authenticationReference("LDAPUserDirectory", name),
				}); err != nil {
					logf.FromContext(ctx).Error(err, "Failed to list ZabbixInstances for LDAP user directory", "name", name)
					return requests
				}
				for _, instance := range referencingInstances.Items {
					requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(&instance)})
				}
			}
		}
		return requests
	}
}
