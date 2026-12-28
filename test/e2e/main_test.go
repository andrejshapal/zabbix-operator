//go:build e2e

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

package e2e

import (
	"log"
	"os"
	"testing"

	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/e2e-framework/pkg/env"
	"sigs.k8s.io/e2e-framework/pkg/envconf"
	"sigs.k8s.io/e2e-framework/pkg/envfuncs"

	zabbixV1 "github.com/andrejshapal/zabbix-operator/api/v1"
)

const (
	// namespace holds the ZabbixInstances created by the tests.
	namespace = "zabbix"
	// operatorNamespace is where the operator runs and reads referenced Secrets from.
	operatorNamespace = "zabbix-operator-system"
)

var testEnv env.Environment

func TestMain(m *testing.M) {
	cfg, err := envconf.NewFromFlags()
	if err != nil {
		log.Fatalf("failed to parse e2e flags: %v", err)
	}
	if err := zabbixV1.AddToScheme(clientgoscheme.Scheme); err != nil {
		log.Fatalf("failed to add zabbix scheme: %v", err)
	}

	testEnv = env.NewWithConfig(cfg)
	testEnv.Setup(envfuncs.CreateNamespace(namespace))
	testEnv.Finish(envfuncs.DeleteNamespace(namespace))
	os.Exit(testEnv.Run(m))
}
