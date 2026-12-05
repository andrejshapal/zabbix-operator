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
	"fmt"
	"maps"
	"strconv"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// ZabbixInstanceReconciler reconciles a ZabbixInstance object
type ZabbixInstanceReconciler struct {
	client.Client
	Scheme                     *runtime.Scheme
	OperatorConfigMapName      string
	OperatorConfigMapNamespace string
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=configmaps;services;secrets,verbs=get;list;watch;create;update;patch;delete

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

	generatedConfig := map[string][]corev1.EnvVar{
		"server": nil,
		"web": {
			{Name: "ZBX_SERVER_HOST", Value: zabbixInstance.Name + "-server"},
			{Name: "ZBX_SERVER_PORT", Value: strconv.Itoa(int(zabbixServicePort(zabbixInstance.Spec.ZabbixServer.Service, 10051)))},
		},
		"agent": {
			{Name: "ZBX_SERVER_HOST", Value: zabbixInstance.Name + "-server"},
			{Name: "ZBX_SERVER_PORT", Value: strconv.Itoa(int(zabbixServicePort(zabbixInstance.Spec.ZabbixServer.Service, 10051)))},
		},
	}
	for _, component := range []string{"server", "web"} {
		generatedConfig[component] = mergeEnv(generatedConfig[component], mysqlConnectionConfig(&zabbixInstance, component))
	}
	serviceConfigs, err := r.reconcileServiceConfigs(ctx, &zabbixInstance, operatorConfig, generatedConfig)
	if err != nil {
		return ctrl.Result{}, err
	}

	desiredDeployments := r.generateDeployments(&zabbixInstance)
	deployments, err := r.getDeployments(ctx, &zabbixInstance)
	if err != nil {
		log.Error(err, "Failed to get existing deployments", "error", err)
		return ctrl.Result{}, err
	}

	for i, d := range deployments {
		dd := desiredDeployments[i]
		component := []string{"server", "web", "agent"}[i]
		serviceConfig := serviceConfigs[component]
		container := &dd.Spec.Template.Spec.Containers[0]
		if serviceConfig.ConfigMapName != "" {
			container.EnvFrom = append(container.EnvFrom, corev1.EnvFromSource{
				ConfigMapRef: &corev1.ConfigMapEnvSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: serviceConfig.ConfigMapName},
				},
			})
		}
		container.Env = mergeEnv(container.Env, serviceConfig.SecretEnv)
		if serviceConfig.ConfigHash != "" {
			dd.Spec.Template.Annotations = map[string]string{configHashAnnotation: serviceConfig.ConfigHash}
		}
		log.Info("Reconciling deployment", "deploymentType", desiredDeployments[i].Name)

		if d == nil {
			log.Info("Deployment not found, creating a new one", "deploymentType", desiredDeployments[i].Name)
			d = &appsv1.Deployment{}
			d.Name = dd.Name
			d.Namespace = dd.Namespace
		}
		// The method makes the object state match desired state
		_, err := controllerutil.CreateOrUpdate(
			ctx,
			r.Client,
			d,
			func() error {
				selector := dd.Spec.Selector.DeepCopy()
				if d.Spec.Selector != nil {
					selector = d.Spec.Selector.DeepCopy()
				}
				d.Name = dd.Name
				d.Namespace = dd.Namespace
				d.Spec = dd.Spec
				d.Spec.Selector = selector

				// We need to inherit labels from cr to ensure resources are discovered by ArgoCD and other tools.
				// We also need to inherit common labels from ZabbixGlobal.
				labels := maps.Clone(zabbixInstance.Labels)
				if labels == nil {
					labels = make(map[string]string)
				}
				maps.Copy(labels, d.Labels)
				if zabbixInstance.Spec.ZabbixGlobal != nil {
					maps.Copy(labels, zabbixInstance.Spec.ZabbixGlobal.CommonLabels)
				}
				maps.Copy(labels, dd.Labels)
				maps.Copy(labels, selector.MatchLabels)
				d.Labels = labels
				d.Spec.Template.Labels = labels

				return controllerutil.SetControllerReference(&zabbixInstance, d, r.Scheme)
			},
		)
		if err != nil {
			return ctrl.Result{}, err
		}
		log.Info("Deployment reconciled", "deploymentType", desiredDeployments[i].Name)
	}

	if deployments[1] == nil || deployments[1].Status.AvailableReplicas < 1 {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}
	if err := r.initializeOperatorUser(ctx, &zabbixInstance, operatorSecret); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

func (r *ZabbixInstanceReconciler) reconcileZabbixServices(ctx context.Context, z *zabbixv1.ZabbixInstance) error {
	serviceConfigs := []*zabbixv1.ZabbixService{
		z.Spec.ZabbixServer.Service,
		z.Spec.ZabbixWebServer.Service,
		z.Spec.ZabbixAgent.Service,
	}
	serviceNames := []string{"server", "web", "agent"}
	ports := []corev1.ServicePort{
		{Name: "zabbix-trapper", Port: 10051, TargetPort: intstr.FromInt(10051), Protocol: corev1.ProtocolTCP},
		{Name: "http", Port: 80, TargetPort: intstr.FromInt(8080), Protocol: corev1.ProtocolTCP},
		{Name: "zabbix-agent", Port: 10050, TargetPort: intstr.FromInt(10050), Protocol: corev1.ProtocolTCP},
	}

	for i, component := range serviceNames {
		name := z.Name + "-" + component
		labels := r.resourceLabels(z, component)
		service := &corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: z.Namespace}}
		config := serviceConfigs[i]
		_, err := controllerutil.CreateOrUpdate(ctx, r.Client, service, func() error {
			service.Labels = labels
			service.Spec.Type = corev1.ServiceTypeClusterIP
			service.Spec.Selector = map[string]string{"app.kubernetes.io/name": name}
			nodePort := int32(0)
			if len(service.Spec.Ports) > 0 {
				nodePort = service.Spec.Ports[0].NodePort
			}
			service.Spec.Ports = []corev1.ServicePort{ports[i]}
			service.Spec.ExternalIPs = nil
			service.Spec.LoadBalancerIP = ""
			service.Spec.LoadBalancerSourceRanges = nil
			service.Spec.LoadBalancerClass = nil
			service.Annotations = nil
			serviceType := corev1.ServiceTypeClusterIP
			if config != nil {
				if config.Type != "" {
					serviceType = config.Type
				}
				if config.ClusterIP != "" {
					service.Spec.ClusterIP = config.ClusterIP
				}
				service.Spec.ExternalIPs = config.ExternalIPs
				service.Spec.LoadBalancerIP = config.LoadBalancerIP
				service.Spec.LoadBalancerSourceRanges = config.LoadBalancerSourceRanges
				service.Spec.LoadBalancerClass = config.LoadBalancerClass
				if config.Port != 0 {
					service.Spec.Ports[0].Port = config.Port
				}
				if config.NodePort != 0 {
					service.Spec.Ports[0].NodePort = config.NodePort
				} else if serviceType == corev1.ServiceTypeNodePort || serviceType == corev1.ServiceTypeLoadBalancer {
					service.Spec.Ports[0].NodePort = nodePort
				}
				if config.Annotations != nil {
					service.Annotations = maps.Clone(config.Annotations)
				}
			}
			service.Spec.Type = serviceType
			return controllerutil.SetControllerReference(z, service, r.Scheme)
		})
		if err != nil {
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
	serverDeployment := r.generateDeployment("server", z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixServer.ZabbixBase, z.Spec.ZabbixServer.ZabbixImage, "zabbix-server-mysql")
	webDeployment := r.generateDeployment("web", z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixWebServer.ZabbixBase, z.Spec.ZabbixWebServer.ZabbixImage, "zabbix-web-nginx-mysql")
	agentDeployment := r.generateDeployment("agent", z.Name, z.Namespace, z.Spec.ZabbixGlobal, &z.Spec.ZabbixAgent.ZabbixBase, z.Spec.ZabbixAgent.ZabbixImage, "zabbix-agent2")
	return []*appsv1.Deployment{serverDeployment, webDeployment, agentDeployment}
}

func (r *ZabbixInstanceReconciler) generateDeployment(deploymentType string, name string, ns string, g *zabbixv1.ZabbixGlobal, z *zabbixv1.ZabbixBase, image *zabbixv1.ZabbixImage, defaultImageName string) *appsv1.Deployment {
	image = defaultZabbixImage(image, defaultImageName)
	var port corev1.ContainerPort
	switch deploymentType {
	case "server":
		port = corev1.ContainerPort{Name: "zabbix-trapper", ContainerPort: 10051, Protocol: corev1.ProtocolTCP}
	case "web":
		port = corev1.ContainerPort{Name: "http", ContainerPort: 8080, Protocol: corev1.ProtocolTCP}
	case "agent":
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
			Replicas: &[]int32{1}[0],
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"app.kubernetes.io/name": name + "-" + deploymentType,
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
	case "web":
		probe.ProbeHandler.HTTPGet = &corev1.HTTPGetAction{
			Path: "/",
			Port: intstr.FromInt(8080),
		}
	default:
		port := int32(10051)
		if deploymentType == "agent" {
			port = 10050
		}
		probe.ProbeHandler.TCPSocket = &corev1.TCPSocketAction{Port: intstr.FromInt32(port)}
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
		"app.kubernetes.io/name":       name + "-" + deploymentType,
		"app.kubernetes.io/instance":   name + "-" + deploymentType,
		"app.kubernetes.io/component":  deploymentType,
		"app.kubernetes.io/managed-by": "zabbix-operator",
		"app.kubernetes.io/part-of":    name,
	}
}

func (r *ZabbixInstanceReconciler) getDeployments(ctx context.Context, z *zabbixv1.ZabbixInstance) ([]*appsv1.Deployment, error) {
	serverDeployment, err := r.getDeployment(ctx, "server", z)
	if err != nil {
		return nil, err
	}
	webDeployment, err := r.getDeployment(ctx, "web", z)
	if err != nil {
		return nil, err
	}
	agentDeployment, err := r.getDeployment(ctx, "agent", z)
	if err != nil {
		return nil, err
	}
	return []*appsv1.Deployment{serverDeployment, webDeployment, agentDeployment}, nil
}

func (r *ZabbixInstanceReconciler) getDeployment(ctx context.Context, deploymentType string, z *zabbixv1.ZabbixInstance) (*appsv1.Deployment, error) {
	var deployment appsv1.Deployment
	namespacedName := client.ObjectKey{
		Name:      z.Name + "-" + deploymentType,
		Namespace: z.Namespace,
	}
	if err := r.Get(ctx, namespacedName, &deployment); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		// Error reading the object - requeue the request.
		return nil, fmt.Errorf("failed to get deployment: %v", map[string]interface{}{"deploymentType": deploymentType, "name": z.Name, "namespace": z.Namespace, "error": err})
	}
	return &deployment, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixInstanceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&zabbixv1.ZabbixInstance{}).
		Named("zabbixinstance").
		Watches(&corev1.ConfigMap{}, handler.EnqueueRequestsFromMapFunc(r.mapOperatorConfigToInstances)).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapSecretToInstances)).
		Owns(&appsv1.Deployment{}).
		Owns(&appsv1.StatefulSet{}).
		Owns(&corev1.Service{}).
		Complete(r)
}
