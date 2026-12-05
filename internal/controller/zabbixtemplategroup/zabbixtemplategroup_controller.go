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

package zabbixtemplategroup

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/Deepreo/gozabbix"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	templateGroupFinalizer = "zabbix.swisscom.com/templategroup-cleanup"
	templateGroupReady     = "Ready"
	defaultResyncPeriod    = 10 * time.Minute
)

type templateGroupAPI interface {
	Get(ctx context.Context, params gozabbix.TemplateGroupGetParams) ([]gozabbix.TemplateGroup, error)
	Create(ctx context.Context, groups ...gozabbix.TemplateGroup) ([]string, error)
	Update(ctx context.Context, groups ...gozabbix.TemplateGroup) ([]string, error)
	Delete(ctx context.Context, groupIDs ...string) ([]string, error)
}

type gozabbixTemplateGroupAPI struct {
	client *gozabbix.Client
}

func (a gozabbixTemplateGroupAPI) Get(ctx context.Context, params gozabbix.TemplateGroupGetParams) ([]gozabbix.TemplateGroup, error) {
	return a.client.TemplateGroup().Get(ctx, params)
}

func (a gozabbixTemplateGroupAPI) Create(ctx context.Context, groups ...gozabbix.TemplateGroup) ([]string, error) {
	return a.client.TemplateGroup().Create(ctx, groups...)
}

func (a gozabbixTemplateGroupAPI) Update(ctx context.Context, groups ...gozabbix.TemplateGroup) ([]string, error) {
	return a.client.TemplateGroup().Update(ctx, groups...)
}

func (a gozabbixTemplateGroupAPI) Delete(ctx context.Context, groupIDs ...string) ([]string, error) {
	return a.client.TemplateGroup().Delete(ctx, groupIDs...)
}

type ZabbixTemplateGroupReconciler struct {
	client.Client
	Scheme              *runtime.Scheme
	DefaultResyncPeriod *time.Duration
	NewAPI              func(apiURL, token string) (templateGroupAPI, error)
}

// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplategroups,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplategroups/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixtemplategroups/finalizers,verbs=update
// +kubebuilder:rbac:groups=zabbix.swisscom.com,resources=zabbixinstances,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
func (r *ZabbixTemplateGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("ZabbixTemplateGroup", req.Name)
	ctx = log.IntoContext(ctx, logger)
	templateGroup := &zabbixv1.ZabbixTemplateGroup{}
	if err := r.Get(ctx, req.NamespacedName, templateGroup); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("get ZabbixTemplateGroup %s: %w", req.NamespacedName, err)
	}
	originalStatus := cloneTemplateGroupStatus(templateGroup.Status)

	if !templateGroup.DeletionTimestamp.IsZero() {
		return r.reconcileTemplateGroupDeletion(ctx, templateGroup)
	}

	if !controllerutil.ContainsFinalizer(templateGroup, templateGroupFinalizer) {
		controllerutil.AddFinalizer(templateGroup, templateGroupFinalizer)
		if err := r.Update(ctx, templateGroup); err != nil {
			return ctrl.Result{}, fmt.Errorf("add ZabbixTemplateGroup finalizer: %w", err)
		}
		return ctrl.Result{Requeue: true}, nil
	}
	resyncPeriod := r.resyncPeriod(templateGroup.Spec.ResyncPeriod)
	if resyncPeriod < 0 {
		return r.setTemplateGroupFailure(ctx, templateGroup, "InvalidResyncPeriod", fmt.Errorf("resyncPeriod cannot be negative"))
	}

	selector, err := metav1.LabelSelectorAsSelector(&templateGroup.Spec.ZabbixInstanceSelector)
	if err != nil {
		return r.setTemplateGroupFailure(ctx, templateGroup, "InvalidInstanceSelector", err)
	}
	if selector.Empty() {
		err = errors.New("zabbixInstanceSelector must select at least one label")
		return r.setTemplateGroupFailure(ctx, templateGroup, "InvalidSpec", err)
	}

	instances := &zabbixv1.ZabbixInstanceList{}
	if err := r.List(ctx, instances, client.MatchingLabelsSelector{Selector: selector}); err != nil {
		return r.setTemplateGroupFailure(ctx, templateGroup, "InstanceLookupFailed", fmt.Errorf("list selected ZabbixInstances: %w", err))
	}
	sort.Slice(instances.Items, func(i, j int) bool {
		if instances.Items[i].Namespace == instances.Items[j].Namespace {
			return instances.Items[i].Name < instances.Items[j].Name
		}
		return instances.Items[i].Namespace < instances.Items[j].Namespace
	})

	oldTargets := make(map[types.NamespacedName]zabbixv1.ZabbixTemplateGroupTargetStatus, len(templateGroup.Status.Targets))
	for _, target := range templateGroup.Status.Targets {
		oldTargets[types.NamespacedName{Namespace: target.Namespace, Name: target.Name}] = target
	}
	targetStatuses := make([]zabbixv1.ZabbixTemplateGroupTargetStatus, 0, len(instances.Items))
	var reconcileErrors []error
	for i := range instances.Items {
		instance := &instances.Items[i]
		key := types.NamespacedName{Namespace: instance.Namespace, Name: instance.Name}
		target, reconcileErr := r.reconcileTemplateGroupTarget(ctx, templateGroup, instance, oldTargets[key])
		if reconcileErr != nil {
			target.Ready = false
			target.Message = reconcileErr.Error()
			reconcileErrors = append(reconcileErrors, fmt.Errorf("ZabbixInstance %s: %w", key, reconcileErr))
		}
		targetStatuses = append(targetStatuses, target)
		delete(oldTargets, key)
	}

	oldKeys := make([]types.NamespacedName, 0, len(oldTargets))
	for key := range oldTargets {
		oldKeys = append(oldKeys, key)
	}
	sort.Slice(oldKeys, func(i, j int) bool {
		if oldKeys[i].Namespace == oldKeys[j].Namespace {
			return oldKeys[i].Name < oldKeys[j].Name
		}
		return oldKeys[i].Namespace < oldKeys[j].Namespace
	})
	for _, key := range oldKeys {
		target := oldTargets[key]
		instance := &zabbixv1.ZabbixInstance{}
		if err := r.Get(ctx, key, instance); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			target.Ready = false
			target.Message = err.Error()
			targetStatuses = append(targetStatuses, target)
			reconcileErrors = append(reconcileErrors, fmt.Errorf("get previously selected ZabbixInstance %s: %w", key, err))
			continue
		}
		if err := r.deleteTemplateGroupFromInstance(ctx, templateGroup, instance, target); err != nil {
			target.Ready = false
			target.Message = err.Error()
			targetStatuses = append(targetStatuses, target)
			reconcileErrors = append(reconcileErrors, fmt.Errorf("remove template group from deselected ZabbixInstance %s: %w", key, err))
		}
	}

	templateGroup.Status.Targets = targetStatuses
	templateGroup.Status.ObservedGeneration = templateGroup.Generation
	if len(instances.Items) == 0 {
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: templateGroupReady, Status: metav1.ConditionFalse, Reason: "NoMatchingInstances",
			Message:            "No ZabbixInstance matches spec.zabbixInstanceSelector",
			ObservedGeneration: templateGroup.Generation,
		})
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: "Progressing", Status: metav1.ConditionTrue, Reason: "WaitingForInstances",
			Message:            "Waiting for a matching ZabbixInstance",
			ObservedGeneration: templateGroup.Generation,
		})
	} else if len(reconcileErrors) > 0 {
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: templateGroupReady, Status: metav1.ConditionFalse, Reason: "ReconciliationFailed",
			Message:            fmt.Sprintf("Template group reconciliation failed for %d ZabbixInstance(s); see status.targets for details", len(reconcileErrors)),
			ObservedGeneration: templateGroup.Generation,
		})
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: "Progressing", Status: metav1.ConditionTrue, Reason: "Reconciling",
			Message:            "Retrying template group reconciliation",
			ObservedGeneration: templateGroup.Generation,
		})
	} else {
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: templateGroupReady, Status: metav1.ConditionTrue, Reason: "Reconciled",
			Message:            fmt.Sprintf("Template group is reconciled to %d ZabbixInstance(s)", len(instances.Items)),
			ObservedGeneration: templateGroup.Generation,
		})
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: "Progressing", Status: metav1.ConditionFalse, Reason: "Reconciled",
			Message:            "Template group reconciliation is complete",
			ObservedGeneration: templateGroup.Generation,
		})
	}
	if err := r.updateTemplateGroupStatus(ctx, templateGroup, originalStatus); err != nil {
		return ctrl.Result{}, fmt.Errorf("update ZabbixTemplateGroup status: %w", err)
	}
	if err := errors.Join(reconcileErrors...); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: resyncPeriod}, nil
}

func (r *ZabbixTemplateGroupReconciler) resyncPeriod(resourcePeriod *metav1.Duration) time.Duration {
	if resourcePeriod != nil {
		return resourcePeriod.Duration
	}
	if r.DefaultResyncPeriod != nil {
		return *r.DefaultResyncPeriod
	}
	return defaultResyncPeriod
}

func (r *ZabbixTemplateGroupReconciler) reconcileTemplateGroupTarget(
	ctx context.Context,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
	instance *zabbixv1.ZabbixInstance,
	previous zabbixv1.ZabbixTemplateGroupTargetStatus,
) (zabbixv1.ZabbixTemplateGroupTargetStatus, error) {
	target := zabbixv1.ZabbixTemplateGroupTargetStatus{
		Name: instance.Name, Namespace: instance.Namespace, GroupID: previous.GroupID,
	}
	api, err := r.connectToInstance(ctx, instance)
	if err != nil {
		return target, err
	}
	group, exists, err := getTemplateGroup(ctx, api, templateGroup, target.GroupID)
	if err != nil {
		return target, fmt.Errorf("get template group: %w", err)
	}
	if !exists {
		ids, err := api.Create(ctx, gozabbix.TemplateGroup{Name: templateGroup.Spec.Name})
		if err != nil {
			return target, fmt.Errorf("create template group %q: %w", templateGroup.Spec.Name, err)
		}
		if len(ids) != 1 {
			return target, fmt.Errorf("create template group %q returned %d IDs, expected one", templateGroup.Spec.Name, len(ids))
		}
		createdGroups, err := api.Get(ctx, gozabbix.TemplateGroupGetParams{
			GetParams: gozabbix.GetParams{Output: []string{"groupid", "name"}},
			GroupIDs:  ids,
		})
		if err != nil {
			return target, fmt.Errorf("verify created template group %q: %w", ids[0], err)
		}
		if len(createdGroups) != 1 {
			return target, fmt.Errorf("created template group %q could not be confirmed", ids[0])
		}
		group = createdGroups[0]
		log.FromContext(ctx).Info("Created Zabbix template group",
			"name", group.Name,
			"groupID", group.GroupID,
			"ZabbixInstance", client.ObjectKeyFromObject(instance),
		)
	} else if group.Name != templateGroup.Spec.Name {
		previousName := group.Name
		if _, err := api.Update(ctx, gozabbix.TemplateGroup{GroupID: group.GroupID, Name: templateGroup.Spec.Name}); err != nil {
			return target, fmt.Errorf("update template group %q: %w", group.GroupID, err)
		}
		group.Name = templateGroup.Spec.Name
		log.FromContext(ctx).Info("Updated Zabbix template group",
			"previousName", previousName,
			"name", group.Name,
			"groupID", group.GroupID,
			"ZabbixInstance", client.ObjectKeyFromObject(instance),
		)
	}

	target.GroupID = group.GroupID
	target.Ready = true
	target.Message = ""
	return target, nil
}

func getTemplateGroup(
	ctx context.Context,
	api templateGroupAPI,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
	groupID string,
) (gozabbix.TemplateGroup, bool, error) {
	if groupID != "" {
		groups, err := api.Get(ctx, gozabbix.TemplateGroupGetParams{
			GetParams: gozabbix.GetParams{Output: []string{"groupid", "name"}},
			GroupIDs:  []string{groupID},
		})
		if err != nil {
			return gozabbix.TemplateGroup{}, false, err
		}
		if len(groups) > 1 {
			return gozabbix.TemplateGroup{}, false, fmt.Errorf("lookup by group ID matched %d template groups", len(groups))
		}
		if len(groups) == 1 {
			return groups[0], true, nil
		}
	}
	filter := map[string]any{"name": []string{templateGroup.Spec.Name}}
	groups, err := api.Get(ctx, gozabbix.TemplateGroupGetParams{
		GetParams: gozabbix.GetParams{Output: []string{"groupid", "name"}, Filter: filter},
	})
	if err != nil {
		return gozabbix.TemplateGroup{}, false, err
	}
	if len(groups) > 1 {
		return gozabbix.TemplateGroup{}, false, fmt.Errorf("lookup matched %d template groups", len(groups))
	}
	if len(groups) == 0 {
		return gozabbix.TemplateGroup{}, false, nil
	}
	return groups[0], true, nil
}

func (r *ZabbixTemplateGroupReconciler) connectToInstance(ctx context.Context, instance *zabbixv1.ZabbixInstance) (templateGroupAPI, error) {
	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: instance.Namespace, Name: zabbixapi.OperatorSecretName(instance.Name)}
	if err := r.Get(ctx, key, secret); err != nil {
		return nil, fmt.Errorf("get Zabbix API credentials Secret %s: %w", key, err)
	}
	if string(secret.Data[zabbixapi.OperatorConfiguredKey]) != "true" {
		return nil, errors.New("Zabbix operator API token has not been initialized")
	}
	token := string(secret.Data[zabbixapi.OperatorAPITokenKey])
	if token == "" {
		return nil, fmt.Errorf("Zabbix API credentials Secret %s has no API token", key)
	}
	apiURL := fmt.Sprintf("http://%s-web.%s.svc.cluster.local/api_jsonrpc.php", instance.Name, instance.Namespace)
	newAPI := r.NewAPI
	if newAPI == nil {
		newAPI = func(apiURL, token string) (templateGroupAPI, error) {
			apiClient, err := gozabbix.New(apiURL, gozabbix.WithToken(token))
			if err != nil {
				return nil, err
			}
			return gozabbixTemplateGroupAPI{client: apiClient}, nil
		}
	}
	api, err := newAPI(apiURL, token)
	if err != nil {
		return nil, fmt.Errorf("create Zabbix API client: %w", err)
	}
	return api, nil
}

func (r *ZabbixTemplateGroupReconciler) deleteTemplateGroupFromInstance(
	ctx context.Context,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
	instance *zabbixv1.ZabbixInstance,
	target zabbixv1.ZabbixTemplateGroupTargetStatus,
) error {
	api, err := r.connectToInstance(ctx, instance)
	if err != nil {
		return err
	}
	group, exists, err := getTemplateGroup(ctx, api, templateGroup, target.GroupID)
	if err != nil {
		return fmt.Errorf("get template group before delete: %w", err)
	}
	if !exists {
		return nil
	}
	if _, err := api.Delete(ctx, group.GroupID); err != nil {
		return fmt.Errorf("delete template group %q: %w", group.GroupID, err)
	}
	log.FromContext(ctx).Info("Deleted Zabbix template group",
		"name", group.Name,
		"groupID", group.GroupID,
		"ZabbixInstance", client.ObjectKeyFromObject(instance),
	)
	remaining, err := api.Get(ctx, gozabbix.TemplateGroupGetParams{
		GetParams: gozabbix.GetParams{Output: []string{"groupid"}},
		GroupIDs:  []string{group.GroupID},
	})
	if err != nil {
		return fmt.Errorf("confirm deletion of template group %q: %w", group.GroupID, err)
	}
	if len(remaining) != 0 {
		return fmt.Errorf("template group %q still exists after delete", group.GroupID)
	}
	return nil
}

func (r *ZabbixTemplateGroupReconciler) reconcileTemplateGroupDeletion(
	ctx context.Context,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
) (ctrl.Result, error) {
	originalStatus := cloneTemplateGroupStatus(templateGroup.Status)
	var deletionErrors []error
	targets := make(map[types.NamespacedName]zabbixv1.ZabbixTemplateGroupTargetStatus, len(templateGroup.Status.Targets))
	for _, target := range templateGroup.Status.Targets {
		targets[types.NamespacedName{Namespace: target.Namespace, Name: target.Name}] = target
	}
	if selector, err := metav1.LabelSelectorAsSelector(&templateGroup.Spec.ZabbixInstanceSelector); err == nil && !selector.Empty() {
		var instances zabbixv1.ZabbixInstanceList
		if err := r.List(ctx, &instances, client.MatchingLabelsSelector{Selector: selector}); err != nil {
			deletionErrors = append(deletionErrors, fmt.Errorf("list selected ZabbixInstances during deletion: %w", err))
		} else {
			for i := range instances.Items {
				instance := &instances.Items[i]
				key := types.NamespacedName{Namespace: instance.Namespace, Name: instance.Name}
				if _, exists := targets[key]; !exists {
					targets[key] = zabbixv1.ZabbixTemplateGroupTargetStatus{Name: instance.Name, Namespace: instance.Namespace}
				}
			}
		}
	}
	keys := make([]types.NamespacedName, 0, len(targets))
	for key := range targets {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Namespace == keys[j].Namespace {
			return keys[i].Name < keys[j].Name
		}
		return keys[i].Namespace < keys[j].Namespace
	})
	remainingTargets := make([]zabbixv1.ZabbixTemplateGroupTargetStatus, 0, len(targets))
	for _, key := range keys {
		target := targets[key]
		instance := &zabbixv1.ZabbixInstance{}
		objectKey := client.ObjectKey{Namespace: target.Namespace, Name: target.Name}
		if err := r.Get(ctx, objectKey, instance); err != nil {
			if apierrors.IsNotFound(err) {
				continue
			}
			target.Ready = false
			target.Message = err.Error()
			remainingTargets = append(remainingTargets, target)
			deletionErrors = append(deletionErrors, fmt.Errorf("get ZabbixInstance %s: %w", objectKey, err))
			continue
		}
		if err := r.deleteTemplateGroupFromInstance(ctx, templateGroup, instance, target); err != nil {
			target.Ready = false
			target.Message = err.Error()
			remainingTargets = append(remainingTargets, target)
			deletionErrors = append(deletionErrors, fmt.Errorf("delete from ZabbixInstance %s: %w", objectKey, err))
		}
	}
	if len(deletionErrors) > 0 {
		templateGroup.Status.Targets = remainingTargets
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: templateGroupReady, Status: metav1.ConditionFalse, Reason: "DeletionFailed",
			Message:            fmt.Sprintf("Template group deletion failed for %d ZabbixInstance(s); see status.targets for details", len(deletionErrors)),
			ObservedGeneration: templateGroup.Generation,
		})
		meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
			Type: "Progressing", Status: metav1.ConditionTrue, Reason: "Deleting",
			Message:            "Waiting for the template group to be deleted from all target ZabbixInstances",
			ObservedGeneration: templateGroup.Generation,
		})
		if err := r.updateTemplateGroupStatus(ctx, templateGroup, originalStatus); err != nil {
			return ctrl.Result{}, errors.Join(errors.Join(deletionErrors...), fmt.Errorf("update deletion status: %w", err))
		}
		return ctrl.Result{}, errors.Join(deletionErrors...)
	}
	controllerutil.RemoveFinalizer(templateGroup, templateGroupFinalizer)
	if err := r.Update(ctx, templateGroup); err != nil {
		return ctrl.Result{}, fmt.Errorf("remove ZabbixTemplateGroup finalizer: %w", err)
	}
	return ctrl.Result{}, nil
}

func (r *ZabbixTemplateGroupReconciler) setTemplateGroupFailure(
	ctx context.Context,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
	reason string,
	reconcileErr error,
) (ctrl.Result, error) {
	originalStatus := cloneTemplateGroupStatus(templateGroup.Status)
	templateGroup.Status.ObservedGeneration = templateGroup.Generation
	meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
		Type: templateGroupReady, Status: metav1.ConditionFalse, Reason: reason,
		Message: reconcileErr.Error(), ObservedGeneration: templateGroup.Generation,
	})
	progressing := metav1.ConditionTrue
	progressingReason := "Reconciling"
	progressingMessage := "Retrying template group reconciliation"
	if reason == "InvalidInstanceSelector" || reason == "InvalidSpec" {
		progressing = metav1.ConditionFalse
		progressingReason = "Failed"
		progressingMessage = "Template group spec must be corrected before reconciliation can continue"
	}
	meta.SetStatusCondition(&templateGroup.Status.Conditions, metav1.Condition{
		Type: "Progressing", Status: progressing, Reason: progressingReason,
		Message: progressingMessage, ObservedGeneration: templateGroup.Generation,
	})
	if err := r.updateTemplateGroupStatus(ctx, templateGroup, originalStatus); err != nil {
		return ctrl.Result{}, errors.Join(reconcileErr, fmt.Errorf("update ZabbixTemplateGroup status: %w", err))
	}
	if reason == "InvalidInstanceSelector" || reason == "InvalidSpec" {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, reconcileErr
}

func cloneTemplateGroupStatus(status zabbixv1.ZabbixTemplateGroupStatus) zabbixv1.ZabbixTemplateGroupStatus {
	status.Targets = append([]zabbixv1.ZabbixTemplateGroupTargetStatus(nil), status.Targets...)
	status.Conditions = append([]metav1.Condition(nil), status.Conditions...)
	return status
}

func (r *ZabbixTemplateGroupReconciler) updateTemplateGroupStatus(
	ctx context.Context,
	templateGroup *zabbixv1.ZabbixTemplateGroup,
	original zabbixv1.ZabbixTemplateGroupStatus,
) error {
	if reflect.DeepEqual(original, templateGroup.Status) {
		return nil
	}
	return r.Status().Update(ctx, templateGroup)
}

func (r *ZabbixTemplateGroupReconciler) mapInstanceToTemplateGroups(ctx context.Context, object client.Object) []reconcile.Request {
	instance, ok := object.(*zabbixv1.ZabbixInstance)
	if !ok {
		return nil
	}
	var groups zabbixv1.ZabbixTemplateGroupList
	if err := r.List(ctx, &groups); err != nil {
		log.FromContext(ctx).Error(err, "Failed to list ZabbixTemplateGroups after ZabbixInstance changed")
		return nil
	}
	requests := make([]reconcile.Request, 0)
	for i := range groups.Items {
		group := &groups.Items[i]
		selector, err := metav1.LabelSelectorAsSelector(&group.Spec.ZabbixInstanceSelector)
		selectedNow := err == nil && selector.Matches(labels.Set(instance.Labels))
		selectedBefore := false
		for _, target := range group.Status.Targets {
			if target.Namespace == instance.Namespace && target.Name == instance.Name {
				selectedBefore = true
				break
			}
		}
		if selectedNow || selectedBefore {
			requests = append(requests, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(group)})
		}
	}
	return requests
}

func (r *ZabbixTemplateGroupReconciler) mapCredentialSecret(ctx context.Context, object client.Object) []reconcile.Request {
	secret, ok := object.(*corev1.Secret)
	if !ok {
		return nil
	}
	owner := metav1.GetControllerOf(secret)
	if owner == nil || owner.APIVersion != zabbixv1.GroupVersion.String() || owner.Kind != "ZabbixInstance" {
		return nil
	}
	instance := &zabbixv1.ZabbixInstance{}
	if err := r.Get(ctx, client.ObjectKey{Namespace: secret.Namespace, Name: owner.Name}, instance); err != nil {
		if !apierrors.IsNotFound(err) {
			log.FromContext(ctx).Error(err, "Failed to get ZabbixInstance after credentials Secret changed",
				"instance", client.ObjectKey{Namespace: secret.Namespace, Name: owner.Name},
			)
		}
		return nil
	}
	return r.mapInstanceToTemplateGroups(ctx, instance)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ZabbixTemplateGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&zabbixv1.ZabbixTemplateGroup{}).
		Watches(&zabbixv1.ZabbixInstance{}, handler.EnqueueRequestsFromMapFunc(r.mapInstanceToTemplateGroups)).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapCredentialSecret)).
		Named("zabbixtemplategroup").
		Complete(r)
}
