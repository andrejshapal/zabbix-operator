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

package zabbixsync

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
)

const (
	ManualRequestAnnotation = "zabbix.swisscom.com/reconcile-at"
	reasonReconciled        = "Reconciled"
	reasonAPIValidation     = "APIValidationFailed"
	controllerLabel         = "controller"
)

var (
	targetDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "zabbix_operator_target_reconcile_duration_seconds", Help: "Time spent synchronizing one target.",
		Buckets: prometheus.ExponentialBuckets(0.01, 2, 15),
	}, []string{controllerLabel, "result"})
	dependencyWaits = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "zabbix_operator_dependency_waits_total", Help: "Target attempts waiting for a dependency.",
	}, []string{controllerLabel})
	driftDetected = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "zabbix_operator_drift_detected_total", Help: "Unchanged documents with a different remote export.",
	}, []string{controllerLabel})
)

func init() {
	metrics.Registry.MustRegister(targetDuration, dependencyWaits, driftDetected)
}

type attemptKey struct{}
type attempt struct {
	controller string
	force      bool
}

func ForceRequested(ctx context.Context) bool {
	a, _ := ctx.Value(attemptKey{}).(attempt)
	return a.force
}

func RecordDrift(ctx context.Context) {
	if a, ok := ctx.Value(attemptKey{}).(attempt); ok {
		driftDetected.WithLabelValues(a.controller).Inc()
	}
}

func requestID(obj client.Object) string {
	value := obj.GetAnnotations()[ManualRequestAnnotation]
	if value == "" {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(value)))
}

func targetReason(err error) string {
	switch {
	case err == nil:
		return reasonReconciled
	case IsDependencyError(err):
		return reasonDependencyNotReady
	case apierrors.IsConflict(err):
		return "Conflict"
	default:
		return zabbixapi.ErrorReason(err)
	}
}

func finishTarget[S Target[S]](target S, instance *zabbixv1.ZabbixInstance, obj client.Object, err error) S {
	status := target.GetTargetStatus()
	reason := targetReason(err)
	if status.LastTransitionTime == nil || status.Ready != (err == nil) || status.Reason != reason {
		now := metav1.Now()
		status.LastTransitionTime = &now
	}
	status.Name, status.Namespace, status.InstanceUID = instance.Name, instance.Namespace, string(instance.UID)
	status.Reason, status.Ready = reason, err == nil
	if err == nil {
		status.Message = ""
		status.ObservedGeneration = obj.GetGeneration()
		status.LastReconcileRequest = requestID(obj)
	} else {
		status.Message = err.Error()
	}
	return target.WithTargetStatus(status)
}

func observeAttempt(controller string, start time.Time, err error) {
	reason := targetReason(err)
	targetDuration.WithLabelValues(controller, reason).Observe(time.Since(start).Seconds())
	if reason == reasonDependencyNotReady {
		dependencyWaits.WithLabelValues(controller).Inc()
	}
}

// Jitter spreads periodic work without changing zero's "disabled" meaning.
func Jitter(period time.Duration, percent int) time.Duration {
	if period <= 0 || percent == 0 {
		return period
	}
	span := time.Duration(float64(period) * float64(percent) / 100)
	low := max(time.Nanosecond, period-span)
	high := period + min(span, time.Duration(math.MaxInt64)-period)
	return low + rand.N(high-low+1)
}
