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

// Package zabbixsync synchronizes cluster-scoped resources to matching Zabbix instances.
// A Handler implements the API operations specific to each resource kind.
package zabbixsync

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	// DefaultResyncPeriod is used when neither the resource nor the operator configures one.
	DefaultResyncPeriod = 10 * time.Minute

	conditionReady       = "Ready"
	conditionProgressing = "Progressing"

	reasonInvalidSpec             = "InvalidSpec"
	reasonInvalidInstanceSelector = "InvalidInstanceSelector"
	reasonDependencyNotReady      = "DependencyNotReady"
)

// DependencyError reports that a resource the object depends on (for example a referenced
// resource or Secret) is not ready in a target instance. It is not retried with backoff: the
// controller watches the dependency and reconciles again when it changes.
type DependencyError struct {
	Err error
}

func (e *DependencyError) Error() string { return e.Err.Error() }

func (e *DependencyError) Unwrap() error { return e.Err }

// NewDependencyError returns a DependencyError with a formatted message.
func NewDependencyError(format string, args ...any) error {
	return &DependencyError{Err: fmt.Errorf(format, args...)}
}

// IsDependencyError reports whether err is caused by a dependency that is not ready.
func IsDependencyError(err error) bool {
	var dependencyErr *DependencyError
	return errors.As(err, &dependencyErr)
}

// Target is the per-instance status of a resource kind.
type Target[S any] interface {
	GetTargetStatus() zabbixv1.ZabbixTargetStatus
	// WithTargetStatus returns a copy of the target with the given synchronization result.
	WithTargetStatus(status zabbixv1.ZabbixTargetStatus) S
}

// Object is a Zabbix resource synchronized to the selected ZabbixInstances.
type Object[S Target[S]] interface {
	client.Object
	GetSyncSpec() *zabbixv1.ZabbixSyncSpec
	GetSyncStatus() *zabbixv1.ZabbixSyncStatus
	GetTargets() *[]S
}

// Handler synchronizes one resource kind with the Zabbix API of a single instance.
type Handler[T any, S any] interface {
	// Ensure creates or updates the Zabbix object so that it matches obj. target holds the
	// status of the last reconciliation in this instance, which is empty for a new target.
	// The returned target holds the observed identifiers and read-only properties; the
	// synchronization result is set by the reconciler. Return a DependencyError when a
	// dependency of obj is not ready in the instance.
	Ensure(ctx context.Context, obj T, target S) (S, error)
	// Delete deletes the Zabbix object of obj and confirms that it is gone. A missing object is not an error.
	Delete(ctx context.Context, obj T, target S) error
}

// Options holds the manager settings shared by all object controllers.
type Options struct {
	client.Client
	Scheme                 *runtime.Scheme
	OperatorNamespace      string
	DefaultResyncPeriod    *time.Duration
	MaxConcurrentInstances int
	ResyncJitter           int
	NewCaller              func(apiURL, token string) (Caller, error)
}

// Reconciler synchronizes a Zabbix resource with all selected ZabbixInstances.
type Reconciler[T Object[S], S Target[S]] struct {
	client.Client

	// Name is the controller name, e.g. "zabbixhostgroup".
	Name string
	// Description is the object type used in messages, e.g. "host group".
	Description string
	// Finalizer guards the deletion of the object from Zabbix.
	Finalizer string
	// NewObject and NewList create empty resources of the reconciled type.
	NewObject func() T
	NewList   func() client.ObjectList

	// DefaultResyncPeriod overrides DefaultResyncPeriod when set; zero disables periodic resync.
	DefaultResyncPeriod *time.Duration
	// MaxConcurrentInstances bounds fan-out for one resource. Zero runs serially.
	MaxConcurrentInstances int
	ResyncJitter           int
	// InstanceGone removes local resources when the remote instance no longer exists.
	InstanceGone func(context.Context, T, types.NamespacedName) error
	// NewHandler connects to the Zabbix API of an instance.
	NewHandler func(instance *zabbixv1.ZabbixInstance, apiURL, token string) (Handler[T, S], error)
	// Watches optionally adds watches of dependencies to the controller.
	Watches func(*builder.Builder) *builder.Builder
	// Validate optionally rejects specs that cannot be reconciled to any instance. The error is
	// reported as an InvalidSpec condition and not retried until the spec changes.
	Validate func(obj T) error
}

// Reconcile synchronizes the group to the selected instances and removes it from deselected ones.
func (r *Reconciler[T, S]) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	obj := r.NewObject()
	if err := r.Get(ctx, req.NamespacedName, obj); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("get %s %s: %w", r.Description, req.NamespacedName, err)
	}
	if !obj.GetDeletionTimestamp().IsZero() {
		return r.reconcileDeletion(ctx, obj)
	}
	if controllerutil.AddFinalizer(obj, r.Finalizer) {
		if err := r.Update(ctx, obj); err != nil {
			return ctrl.Result{}, fmt.Errorf("add %s finalizer: %w", r.Description, err)
		}
		// The update triggers a new watch event, no explicit requeue is needed.
		return ctrl.Result{}, nil
	}

	spec := obj.GetSyncSpec()
	original := obj.DeepCopyObject().(T)
	resyncPeriod := r.resyncPeriod(spec.ResyncPeriod)
	if resyncPeriod < 0 {
		return r.setFailure(ctx, obj, original, reasonInvalidSpec, errors.New("resyncPeriod cannot be negative"))
	}
	if spec.FullDriftCheckPeriod != nil && spec.FullDriftCheckPeriod.Duration < 0 {
		return r.setFailure(ctx, obj, original, reasonInvalidSpec, errors.New("fullDriftCheckPeriod cannot be negative"))
	}
	selector, err := metav1.LabelSelectorAsSelector(&spec.ZabbixInstanceSelector)
	if err != nil {
		return r.setFailure(ctx, obj, original, reasonInvalidInstanceSelector, err)
	}
	if selector.Empty() {
		return r.setFailure(ctx, obj, original, reasonInvalidSpec, errors.New("zabbixInstanceSelector must select at least one label"))
	}
	if r.Validate != nil {
		if err := r.Validate(obj); err != nil {
			return r.setFailure(ctx, obj, original, reasonInvalidSpec, err)
		}
	}
	// TODO: restrict the instance lookup to the allowed namespaces once namespace-wide mode exists.
	instances := &zabbixv1.ZabbixInstanceList{}
	if err := r.List(ctx, instances, client.MatchingLabelsSelector{Selector: selector}); err != nil {
		return r.setFailure(ctx, obj, original, "InstanceLookupFailed", fmt.Errorf("list selected ZabbixInstances: %w", err))
	}
	slices.SortFunc(instances.Items, func(a, b zabbixv1.ZabbixInstance) int {
		return compareKeys(client.ObjectKeyFromObject(&a), client.ObjectKeyFromObject(&b))
	})

	previousTargets := targetsByKey(*obj.GetTargets())
	targets := make([]S, len(instances.Items), max(len(instances.Items), len(previousTargets)))
	results := make([]error, len(instances.Items))
	var reconcileErrors []error
	var readyCount, validationFailures, waiting int

	workqueue.ParallelizeUntil(ctx, max(1, r.MaxConcurrentInstances), len(instances.Items), func(i int) {
		instance := &instances.Items[i]
		key := client.ObjectKeyFromObject(instance)
		start := time.Now()
		targets[i], results[i] = r.ensureInstance(ctx, obj.DeepCopyObject().(T), instance, previousTargets[key])
		observeAttempt(r.Name, start, results[i])
	})
	if err := ctx.Err(); err != nil {
		return ctrl.Result{}, err
	}
	// Fold results in instance order only after every worker has stopped reading previousTargets.
	for i := range instances.Items {
		key := client.ObjectKeyFromObject(&instances.Items[i])
		targets[i] = finishTarget(targets[i], &instances.Items[i], obj, results[i])
		if err := results[i]; err != nil {
			if IsDependencyError(err) {
				waiting++
			} else if targets[i].GetTargetStatus().Reason == reasonAPIValidation {
				validationFailures++
			} else {
				reconcileErrors = append(reconcileErrors, fmt.Errorf("ZabbixInstance %s: %w", key, err))
			}
		} else {
			readyCount++
		}
		delete(previousTargets, key)
	}
	remaining, cleanupErrors := r.deleteTargets(ctx, obj, previousTargets, "remove "+r.Description+" from deselected")
	if err := ctx.Err(); err != nil {
		return ctrl.Result{}, err
	}
	targets = append(targets, remaining...)
	reconcileErrors = append(reconcileErrors, cleanupErrors...)

	*obj.GetTargets() = targets
	obj.GetSyncStatus().ObservedGeneration = obj.GetGeneration()
	r.summarize(obj, readyCount, len(reconcileErrors), validationFailures, waiting)
	if err := r.updateStatus(ctx, obj, original); err != nil {
		return ctrl.Result{}, errors.Join(append(reconcileErrors, err)...)
	}
	if err := errors.Join(reconcileErrors...); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{RequeueAfter: nextCheck(Jitter(resyncPeriod, r.ResyncJitter), spec.FullDriftCheckPeriod, targets)}, nil
}

func (r *Reconciler[T, S]) summarize(obj T, readyCount, failures, validationFailures, waiting int) {
	count := len(*obj.GetTargets())
	switch {
	case readyCount > 0 && readyCount < count:
		r.setConditions(obj, metav1.ConditionFalse, "PartiallyReconciled",
			fmt.Sprintf("Reconciled %d of %d targets; see status.targets for details", readyCount, count),
			metav1.ConditionTrue, "Reconciling", "Waiting for remaining targets")
	case count == 0:
		r.setConditions(obj, metav1.ConditionFalse, "NoMatchingInstances",
			"No ZabbixInstance matches spec.zabbixInstanceSelector",
			metav1.ConditionTrue, "WaitingForInstances", "Waiting for a matching ZabbixInstance")
	case failures > 0:
		r.setConditions(obj, metav1.ConditionFalse, "ReconciliationFailed",
			fmt.Sprintf("Zabbix %s reconciliation failed for %d ZabbixInstance(s); see status.targets for details",
				r.Description, failures),
			metav1.ConditionTrue, "Reconciling", fmt.Sprintf("Retrying Zabbix %s reconciliation", r.Description))
	case validationFailures > 0:
		r.setConditions(obj, metav1.ConditionFalse, reasonAPIValidation,
			"Zabbix rejected the configuration; see status.targets for details",
			metav1.ConditionFalse, "Failed", "Correct the rejected configuration")
	case waiting > 0:
		r.setConditions(obj, metav1.ConditionFalse, reasonDependencyNotReady,
			fmt.Sprintf("Dependencies of the Zabbix %s are not ready in %d ZabbixInstance(s); see status.targets for details",
				r.Description, waiting),
			metav1.ConditionTrue, "WaitingForDependencies", "Waiting for dependencies to become ready")
	default:
		r.setConditions(obj, metav1.ConditionTrue, "Reconciled",
			fmt.Sprintf("Zabbix %s is reconciled to %d ZabbixInstance(s)", r.Description, count),
			metav1.ConditionFalse, "Reconciled", fmt.Sprintf("Zabbix %s reconciliation is complete", r.Description))
	}
}

func nextCheck[S Target[S]](next time.Duration, period *metav1.Duration, targets []S) time.Duration {
	if next > 0 && period != nil && period.Duration > 0 {
		for _, target := range targets {
			if s := target.GetTargetStatus(); s.Ready && s.LastDriftCheck != nil {
				next = min(next, max(time.Second, time.Until(s.LastDriftCheck.Add(period.Duration))))
			}
		}
	}
	return next
}

func (r *Reconciler[T, S]) resyncPeriod(resourcePeriod *metav1.Duration) time.Duration {
	if resourcePeriod != nil {
		return resourcePeriod.Duration
	}
	if r.DefaultResyncPeriod != nil {
		return *r.DefaultResyncPeriod
	}
	return DefaultResyncPeriod
}

// ensureInstance synchronizes the object to one instance and returns the target status.
func (r *Reconciler[T, S]) ensureInstance(
	ctx context.Context,
	obj T,
	instance *zabbixv1.ZabbixInstance,
	previous S,
) (S, error) {
	status := previous.GetTargetStatus()
	if status.InstanceUID != "" && status.InstanceUID != string(instance.UID) {
		var empty S
		previous = empty
		status = previous.GetTargetStatus()
	}
	status.Name, status.Namespace = instance.Name, instance.Namespace
	target := previous.WithTargetStatus(status)
	id := requestID(obj)
	ctx = context.WithValue(ctx, attemptKey{}, attempt{controller: r.Name, force: id != "" && id != status.LastReconcileRequest})
	zabbix, err := r.connect(ctx, instance)
	if err != nil {
		return target, err
	}
	ctx = log.IntoContext(ctx, log.FromContext(ctx).WithValues("ZabbixInstance", client.ObjectKeyFromObject(instance)))
	return zabbix.Ensure(ctx, obj, target)
}

func (r *Reconciler[T, S]) deleteTargets(ctx context.Context, obj T, targets map[types.NamespacedName]S, action string) ([]S, []error) {
	keys := slices.SortedFunc(maps.Keys(targets), compareKeys)
	results := make([]error, len(keys))
	workqueue.ParallelizeUntil(ctx, max(1, r.MaxConcurrentInstances), len(keys), func(i int) {
		results[i] = r.deleteFromInstance(ctx, obj.DeepCopyObject().(T), targets[keys[i]])
	})
	var remaining []S
	var failures []error
	for i, key := range keys {
		if err := results[i]; err != nil {
			remaining = append(remaining, failedDeletion(targets[key], err))
			failures = append(failures, fmt.Errorf("%s ZabbixInstance %s: %w", action, key, err))
		}
	}
	return remaining, failures
}

// deleteFromInstance removes the object from the instance of a target.
func (r *Reconciler[T, S]) deleteFromInstance(ctx context.Context, obj T, target S) error {
	status := target.GetTargetStatus()
	key := client.ObjectKey{Namespace: status.Namespace, Name: status.Name}
	instance := &zabbixv1.ZabbixInstance{}
	if err := r.Get(ctx, key, instance); err != nil {
		if apierrors.IsNotFound(err) {
			if r.InstanceGone != nil {
				return r.InstanceGone(ctx, obj, key)
			}
			return nil
		}
		return fmt.Errorf("get ZabbixInstance %s: %w", key, err)
	}
	if status.InstanceUID != "" && status.InstanceUID != string(instance.UID) {
		if r.InstanceGone != nil {
			return r.InstanceGone(ctx, obj, key)
		}
		return nil
	}
	zabbix, err := r.connect(ctx, instance)
	if err != nil {
		return err
	}
	ctx = log.IntoContext(ctx, log.FromContext(ctx).WithValues("ZabbixInstance", key))
	return zabbix.Delete(ctx, obj, target)
}

// reconcileDeletion removes the group from all known and selected instances before releasing the finalizer.
func (r *Reconciler[T, S]) reconcileDeletion(ctx context.Context, obj T) (ctrl.Result, error) {
	if !controllerutil.ContainsFinalizer(obj, r.Finalizer) {
		return ctrl.Result{}, nil
	}
	original := obj.DeepCopyObject().(T)
	var deletionErrors []error
	targets := targetsByKey(*obj.GetTargets())
	// Instances may have been selected after the last successful status update.
	if selector, err := metav1.LabelSelectorAsSelector(&obj.GetSyncSpec().ZabbixInstanceSelector); err == nil && !selector.Empty() {
		instances := &zabbixv1.ZabbixInstanceList{}
		if err := r.List(ctx, instances, client.MatchingLabelsSelector{Selector: selector}); err != nil {
			deletionErrors = append(deletionErrors, fmt.Errorf("list selected ZabbixInstances during deletion: %w", err))
		} else {
			for i := range instances.Items {
				key := client.ObjectKeyFromObject(&instances.Items[i])
				if _, exists := targets[key]; !exists {
					var target S
					targets[key] = target.WithTargetStatus(zabbixv1.ZabbixTargetStatus{
						Name: key.Name, Namespace: key.Namespace, InstanceUID: string(instances.Items[i].UID),
					})
				}
			}
		}
	}

	remaining, failures := r.deleteTargets(ctx, obj, targets, "delete from")
	if err := ctx.Err(); err != nil {
		return ctrl.Result{}, err
	}
	deletionErrors = append(deletionErrors, failures...)
	if len(deletionErrors) > 0 {
		*obj.GetTargets() = remaining
		r.setConditions(obj, metav1.ConditionFalse, "DeletionFailed",
			fmt.Sprintf("Zabbix %s deletion failed for %d ZabbixInstance(s); see status.targets for details",
				r.Description, len(deletionErrors)),
			metav1.ConditionTrue, "Deleting",
			fmt.Sprintf("Waiting for the Zabbix %s to be deleted from all target ZabbixInstances", r.Description))
		if err := r.updateStatus(ctx, obj, original); err != nil {
			deletionErrors = append(deletionErrors, err)
		}
		return ctrl.Result{}, errors.Join(deletionErrors...)
	}
	controllerutil.RemoveFinalizer(obj, r.Finalizer)
	if err := r.Update(ctx, obj); err != nil {
		return ctrl.Result{}, fmt.Errorf("remove %s finalizer: %w", r.Description, err)
	}
	return ctrl.Result{}, nil
}

// setFailure reports an error that prevents reconciliation. Spec errors cannot be fixed by
// retrying, so they are not returned and the next spec change triggers a new attempt.
func (r *Reconciler[T, S]) setFailure(
	ctx context.Context,
	obj T,
	original T,
	reason string,
	reconcileErr error,
) (ctrl.Result, error) {
	terminal := reason == reasonInvalidInstanceSelector || reason == reasonInvalidSpec
	obj.GetSyncStatus().ObservedGeneration = obj.GetGeneration()
	if terminal {
		r.setConditions(obj, metav1.ConditionFalse, reason, reconcileErr.Error(),
			metav1.ConditionFalse, "Failed",
			fmt.Sprintf("Zabbix %s spec must be corrected before reconciliation can continue", r.Description))
	} else {
		r.setConditions(obj, metav1.ConditionFalse, reason, reconcileErr.Error(),
			metav1.ConditionTrue, "Reconciling", fmt.Sprintf("Retrying Zabbix %s reconciliation", r.Description))
	}
	if err := r.updateStatus(ctx, obj, original); err != nil {
		return ctrl.Result{}, errors.Join(reconcileErr, err)
	}
	if terminal {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, reconcileErr
}

func (r *Reconciler[T, S]) setConditions(
	obj T,
	ready metav1.ConditionStatus, readyReason, readyMessage string,
	progressing metav1.ConditionStatus, progressingReason, progressingMessage string,
) {
	conditions := &obj.GetSyncStatus().Conditions
	meta.SetStatusCondition(conditions, metav1.Condition{
		Type: conditionReady, Status: ready, Reason: readyReason, Message: readyMessage,
		ObservedGeneration: obj.GetGeneration(),
	})
	meta.SetStatusCondition(conditions, metav1.Condition{
		Type: conditionProgressing, Status: progressing, Reason: progressingReason, Message: progressingMessage,
		ObservedGeneration: obj.GetGeneration(),
	})
}

// updateStatus writes the status only when it changed.
func (r *Reconciler[T, S]) updateStatus(ctx context.Context, obj T, original T) error {
	if equality.Semantic.DeepEqual(original.GetSyncStatus(), obj.GetSyncStatus()) &&
		equality.Semantic.DeepEqual(*original.GetTargets(), *obj.GetTargets()) {
		return nil
	}
	if err := r.Status().Update(ctx, obj); err != nil {
		return fmt.Errorf("update %s status: %w", r.Description, err)
	}
	return nil
}

func (r *Reconciler[T, S]) connect(ctx context.Context, instance *zabbixv1.ZabbixInstance) (Handler[T, S], error) {
	token, err := zabbixapi.Token(ctx, r.Client, instance)
	if err != nil {
		return nil, err
	}
	zabbix, err := r.NewHandler(instance, zabbixapi.URL(instance), token)
	if err != nil {
		return nil, fmt.Errorf("create Zabbix API client: %w", err)
	}
	return zabbix, nil
}

// mapInstance enqueues the objects that select the instance now or targeted it before.
func (r *Reconciler[T, S]) mapInstance(ctx context.Context, object client.Object) []reconcile.Request {
	instance, ok := object.(*zabbixv1.ZabbixInstance)
	if !ok {
		return nil
	}
	instanceKey := client.ObjectKeyFromObject(instance)
	seen := make(map[client.ObjectKey]bool)
	var requests []reconcile.Request
	collect := func(item runtime.Object) error {
		obj, ok := item.(T)
		if !ok {
			return nil
		}
		key := client.ObjectKeyFromObject(obj)
		if seen[key] {
			return nil
		}
		selector, err := metav1.LabelSelectorAsSelector(&obj.GetSyncSpec().ZabbixInstanceSelector)
		selected := err == nil && !selector.Empty() && selector.Matches(labels.Set(instance.Labels))
		if selected || slices.ContainsFunc(*obj.GetTargets(), func(target S) bool {
			status := target.GetTargetStatus()
			return status.Namespace == instanceKey.Namespace && status.Name == instanceKey.Name
		}) {
			seen[key] = true
			requests = append(requests, reconcile.Request{NamespacedName: key})
		}
		return nil
	}
	for _, value := range instanceLookupKeys(instance) {
		list := r.NewList()
		if err := r.List(ctx, list, client.MatchingFields{instanceIndex: value}); err != nil {
			// Direct callers may not have installed the manager's cache index.
			log.FromContext(ctx).V(1).Info("Falling back to unindexed instance lookup", "kind", r.Description, "error", err)
			list = r.NewList()
			if err := r.List(ctx, list); err != nil {
				log.FromContext(ctx).Error(err, "Failed to list Zabbix resources after ZabbixInstance changed", "kind", r.Description)
				break
			}
			_ = meta.EachListItem(list, collect)
			break
		}
		_ = meta.EachListItem(list, collect)
	}
	return requests
}

// mapCredentialSecret enqueues the objects of the instance owning a changed credentials Secret.
func (r *Reconciler[T, S]) mapCredentialSecret(ctx context.Context, object client.Object) []reconcile.Request {
	owner := credentialOwner(object)
	if owner == nil {
		return nil
	}
	key := client.ObjectKey{Namespace: object.GetNamespace(), Name: owner.Name}
	instance := &zabbixv1.ZabbixInstance{}
	if err := r.Get(ctx, key, instance); err != nil {
		if !apierrors.IsNotFound(err) {
			log.FromContext(ctx).Error(err, "Failed to get ZabbixInstance after credentials Secret changed", "instance", key)
		}
		return nil
	}
	return r.mapInstance(ctx, instance)
}

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler[T, S]) SetupWithManager(mgr ctrl.Manager) error {
	if err := mgr.GetFieldIndexer().IndexField(context.Background(), r.NewObject(), instanceIndex, r.instanceIndexKeys); err != nil {
		return fmt.Errorf("index %s by ZabbixInstance: %w", r.Description, err)
	}
	// Scope filters to each source: dependency watches also need status updates.
	b := ctrl.NewControllerManagedBy(mgr).
		For(r.NewObject(), builder.WithPredicates(primaryPredicate())).
		Watches(&zabbixv1.ZabbixInstance{}, handler.EnqueueRequestsFromMapFunc(r.mapInstance), builder.WithPredicates(instancePredicate())).
		Watches(&corev1.Secret{}, handler.EnqueueRequestsFromMapFunc(r.mapCredentialSecret), builder.WithPredicates(credentialPredicate()))
	if r.Watches != nil {
		b = r.Watches(b)
	}
	return b.Named(r.Name).Complete(r)
}

func failedDeletion[S Target[S]](target S, err error) S {
	status := target.GetTargetStatus()
	if status.Reason != "DeletionFailed" || status.LastTransitionTime == nil {
		now := metav1.Now()
		status.LastTransitionTime = &now
	}
	status.Ready, status.Message, status.Reason = false, err.Error(), "DeletionFailed"
	return target.WithTargetStatus(status)
}

func targetsByKey[S Target[S]](targets []S) map[types.NamespacedName]S {
	byKey := make(map[types.NamespacedName]S, len(targets))
	for _, target := range targets {
		status := target.GetTargetStatus()
		byKey[types.NamespacedName{Namespace: status.Namespace, Name: status.Name}] = target
	}
	return byKey
}

func compareKeys(a, b types.NamespacedName) int {
	return cmp.Or(cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.Name, b.Name))
}
