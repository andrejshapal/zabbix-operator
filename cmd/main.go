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

package main

import (
	"crypto/tls"
	"flag"
	"os"
	"time"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	zabbixv1 "github.com/andrejshapal/zabbix-operator/api/v1"
	zabbixactioncontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixaction"
	zabbixglobalmacrocontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixglobalmacro"
	zabbixhostcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixhost"
	zabbixhostgroupcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixhostgroup"
	zabbixinstancecontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixinstance"
	zabbixmediatypecontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixmediatype"
	zabbixproxycontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixproxy"
	zabbixproxygroupcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixproxygroup"
	zabbixrolecontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixrole"
	zabbixscriptcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixscript"
	"github.com/andrejshapal/zabbix-operator/internal/controller/zabbixsync"
	zabbixtemplatecontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixtemplate"
	zabbixtemplategroupcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixtemplategroup"
	zabbixusercontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixuser"
	zabbixusergroupcontroller "github.com/andrejshapal/zabbix-operator/internal/controller/zabbixusergroup"
	"github.com/andrejshapal/zabbix-operator/internal/zabbixapi"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(zabbixv1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

// nolint:gocyclo
func main() {
	var metricsAddr string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var webhookCertPath, webhookCertName, webhookCertKey string
	var webhookPort int
	var enableLeaderElection bool
	var probeAddr string
	var secureMetrics bool
	var enableHTTP2 bool
	var operatorConfigMapName, operatorConfigMapNamespace, operatorNamespace string
	var defaultResyncPeriod time.Duration
	var resyncJitter int
	var maxConcurrentReconciles int
	var maxConcurrentInstances int
	var maxConcurrentRequestsPerInstance int
	var tlsOpts []func(*tls.Config)
	flag.StringVar(&metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
	flag.StringVar(&webhookCertPath, "webhook-cert-path", "", "The directory that contains the webhook certificate.")
	flag.StringVar(&webhookCertName, "webhook-cert-name", "tls.crt", "The name of the webhook certificate file.")
	flag.StringVar(&webhookCertKey, "webhook-cert-key", "tls.key", "The name of the webhook key file.")
	flag.IntVar(&webhookPort, "webhook-port", 9443, "Port the webhook server listens on. "+
		"Defaults to 9443. Set -1 to disable the webhook server.")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "",
		"The directory that contains the metrics server certificate.")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt", "The name of the metrics server certificate file.")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key", "The name of the metrics server key file.")
	flag.BoolVar(&enableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics and webhook servers")
	flag.StringVar(&operatorConfigMapName, "operator-config-map-name", "",
		"Name of the ConfigMap containing operator-wide Zabbix environment configuration.")
	flag.StringVar(&operatorConfigMapNamespace, "operator-config-map-namespace", os.Getenv("POD_NAMESPACE"),
		"Namespace of the ConfigMap containing operator-wide Zabbix environment configuration.")
	flag.StringVar(&operatorNamespace, "operator-namespace", os.Getenv("POD_NAMESPACE"),
		"Namespace of the operator, from which Secrets referenced by cluster-scoped resources "+
			"(e.g. proxy PSKs, macro values and passwords) are read.")
	flag.DurationVar(&defaultResyncPeriod, "default-resync-period", 10*time.Minute,
		"Default resynchronization interval of successfully reconciled Zabbix host/template/proxy groups, "+
			"proxies, global macros, templates, hosts, roles, user groups, users, media types, scripts and actions. "+
			"Set to 0 to disable periodic resynchronization.")
	flag.IntVar(&resyncJitter, "resync-jitter", 20, "Percentage variation of periodic resync intervals (0-99).")
	flag.IntVar(&maxConcurrentReconciles, "max-concurrent-reconciles", 5,
		"Maximum concurrent resource reconciliations per controller.")
	flag.IntVar(&maxConcurrentInstances, "max-concurrent-instances", 3,
		"Maximum concurrent target instances per resource.")
	flag.IntVar(&maxConcurrentRequestsPerInstance, "max-concurrent-requests-per-instance", 10,
		"Maximum number of concurrent requests per instance.")
	opts := zap.Options{
		Development: true,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))
	if maxConcurrentReconciles < 1 || maxConcurrentInstances < 1 || maxConcurrentRequestsPerInstance < 1 {
		setupLog.Error(nil, "Concurrency limits must all be positive")
		os.Exit(1)
	}
	if resyncJitter < 0 || resyncJitter > 99 || defaultResyncPeriod < 0 {
		setupLog.Error(nil, "Resync period must be nonnegative and jitter must be between 0 and 99")
		os.Exit(1)
	}
	zabbixapi.ConfigureTransport(maxConcurrentRequestsPerInstance)

	// if the enable-http2 flag is false (the default), http/2 should be disabled
	// due to its vulnerabilities. More specifically, disabling http/2 will
	// prevent from being vulnerable to the HTTP/2 Stream Cancellation and
	// Rapid Reset CVEs. For more information see:
	// - https://github.com/advisories/GHSA-qppj-fm5r-hxr3
	// - https://github.com/advisories/GHSA-4374-p667-p6c8
	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("Disabling HTTP/2")
		c.NextProtos = []string{"http/1.1"}
	}

	if !enableHTTP2 {
		tlsOpts = append(tlsOpts, disableHTTP2)
	}

	// Initial webhook TLS options
	webhookTLSOpts := tlsOpts
	webhookServerOptions := webhook.Options{
		TLSOpts: webhookTLSOpts,
		Port:    webhookPort,
	}

	if len(webhookCertPath) > 0 {
		setupLog.Info("Initializing webhook certificate watcher using provided certificates",
			"webhook-cert-path", webhookCertPath, "webhook-cert-name", webhookCertName, "webhook-cert-key", webhookCertKey)

		webhookServerOptions.CertDir = webhookCertPath
		webhookServerOptions.CertName = webhookCertName
		webhookServerOptions.KeyName = webhookCertKey
	}

	webhookServer := webhook.NewServer(webhookServerOptions)

	// Metrics endpoint is enabled in 'config/default/kustomization.yaml'. The Metrics options configure the server.
	// More info:
	// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/metrics/server
	// - https://book.kubebuilder.io/reference/metrics.html
	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}

	if secureMetrics {
		// FilterProvider is used to protect the metrics endpoint with authn/authz.
		// These configurations ensure that only authorized users and service accounts
		// can access the metrics endpoint. The RBAC are configured in 'config/rbac/kustomization.yaml'. More info:
		// https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/metrics/filters#WithAuthenticationAndAuthorization
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	// If the certificate is not specified, controller-runtime will automatically
	// generate self-signed certificates for the metrics server. While convenient for development and testing,
	// this setup is not recommended for production.
	//
	// TODO(user): If you enable certManager, uncomment the following lines:
	// - [METRICS-WITH-CERTS] at config/default/kustomization.yaml to generate and use certificates
	// managed by cert-manager for the metrics server.
	// - [PROMETHEUS-WITH-CERTS] at config/prometheus/kustomization.yaml for TLS certification.
	if len(metricsCertPath) > 0 {
		setupLog.Info("Initializing metrics certificate watcher using provided certificates",
			"metrics-cert-path", metricsCertPath, "metrics-cert-name", metricsCertName, "metrics-cert-key", metricsCertKey)

		metricsServerOptions.CertDir = metricsCertPath
		metricsServerOptions.CertName = metricsCertName
		metricsServerOptions.KeyName = metricsCertKey
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Controller:             config.Controller{MaxConcurrentReconciles: maxConcurrentReconciles},
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "af6360db.swisscom.com",
		// LeaderElectionReleaseOnCancel defines if the leader should step down voluntarily
		// when the Manager ends. This requires the binary to immediately end when the
		// Manager is stopped, otherwise, this setting is unsafe. Setting this significantly
		// speeds up voluntary leader transitions as the new leader don't have to wait
		// LeaseDuration time first.
		//
		// In the default scaffold provided, the program ends immediately after
		// the manager stops, so would be fine to enable this option. However,
		// if you are doing or is intended to do any operation such as perform cleanups
		// after the manager stops then its usage might be unsafe.
		// LeaderElectionReleaseOnCancel: true,
	})
	if err != nil {
		setupLog.Error(err, "Failed to start manager")
		os.Exit(1)
	}

	if err := (&zabbixinstancecontroller.ZabbixInstanceReconciler{
		Client:                     mgr.GetClient(),
		Scheme:                     mgr.GetScheme(),
		OperatorConfigMapName:      operatorConfigMapName,
		OperatorConfigMapNamespace: operatorConfigMapNamespace,
		DefaultResyncPeriod:        &defaultResyncPeriod,
		ResyncJitter:               resyncJitter,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "zabbixinstance")
		os.Exit(1)
	}
	options := zabbixsync.Options{Client: mgr.GetClient(), Scheme: mgr.GetScheme(), OperatorNamespace: operatorNamespace,
		DefaultResyncPeriod: &defaultResyncPeriod, MaxConcurrentInstances: maxConcurrentInstances, ResyncJitter: resyncJitter}
	controllers := []struct {
		name       string
		controller interface{ SetupWithManager(ctrl.Manager) error }
	}{
		{"zabbixhostgroup", zabbixhostgroupcontroller.NewReconciler(options)},
		{"zabbixtemplategroup", zabbixtemplategroupcontroller.NewReconciler(options)},
		{"zabbixproxygroup", zabbixproxygroupcontroller.NewReconciler(options)},
		{"zabbixproxy", zabbixproxycontroller.NewReconciler(options)},
		{"zabbixglobalmacro", zabbixglobalmacrocontroller.NewReconciler(options)},
		{"zabbixtemplate", zabbixtemplatecontroller.NewReconciler(options)},
		{"zabbixhost", zabbixhostcontroller.NewReconciler(options)},
		{"zabbixrole", (*zabbixrolecontroller.ZabbixRoleReconciler)(&options)},
		{"zabbixusergroup", (*zabbixusergroupcontroller.ZabbixUserGroupReconciler)(&options)},
		{"zabbixmediatype", (*zabbixmediatypecontroller.ZabbixMediaTypeReconciler)(&options)},
		{"zabbixuser", (*zabbixusercontroller.ZabbixUserReconciler)(&options)},
		{"zabbixscript", (*zabbixscriptcontroller.ZabbixScriptReconciler)(&options)},
		{"zabbixaction", (*zabbixactioncontroller.ZabbixActionReconciler)(&options)},
	}
	for _, entry := range controllers {
		if err := entry.controller.SetupWithManager(mgr); err != nil {
			setupLog.Error(err, "Failed to create controller", "controller", entry.name)
			os.Exit(1)
		}
	}
	// +kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("Starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Failed to run manager")
		os.Exit(1)
	}
}
