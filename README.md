# zabbix-operator
// TODO(user): Add simple overview of use/purpose

## Description
// TODO(user): An in-depth paragraph about your project and overview of use

## Getting Started

### Prerequisites
- go version v1.24.6+
- docker version 17.03+.
- kubectl version v1.11.3+.
- Access to a Kubernetes v1.11.3+ cluster.

### Fast to minikube
```sh
make manifests docker-build IMG=njuhaandrej/zabbix-operator:0.0.3
minikube image load njuhaandrej/zabbix-operator:0.0.3
make deploy IMG=njuhaandrej/zabbix-operator:0.0.3
kubectl apply -k config/samples/
kubectl rollout restart deployment/zabbix-operator-controller-manager -n zabbix-operator-system
```

### To Deploy on the cluster
**Build and push your image to the location specified by `IMG`:**

```sh
make docker-build docker-push IMG=njuhaandrej/zabbix-operator:0.0.3
```

**NOTE:** This image ought to be published in the personal registry you specified.
And it is required to have access to pull the image from the working environment.
Make sure you have the proper permission to the registry if the above commands don’t work.

**Install the CRDs into the cluster:**

```sh
make install
```

**Deploy the Manager to the cluster with the image specified by `IMG`:**

```sh
make deploy IMG=njuhaandrej/zabbix-operator:0.0.3
```

> **NOTE**: If you encounter RBAC errors, you may need to grant yourself cluster-admin
privileges or be logged in as admin.

**Create instances of your solution**
You can apply the samples (examples) from the config/sample:

```sh
kubectl apply -k config/samples/
```

>**NOTE**: Ensure that the samples has default values to test it out.

### Optional managed MySQL

Set `spec.mysql.enabled: true` to have the operator create a persistent MySQL StatefulSet and
cluster-local Service. The operator generates the database and root passwords in a Secret named
`<zabbixinstance-name>-mysql`; MySQL consumes it and the Zabbix server and webserver reference it
for their database credentials. MySQL storage defaults to an 1 GiB persistent volume and can be
configured with `storageSizeGi` and `storageClassName` when first created. Disabling MySQL deletes
its persistent volume and database; the generated Secret remains while the ZabbixInstance exists
so credentials are stable if it is enabled again. Deleting the ZabbixInstance removes both the
Secret and the MySQL volume. The MySQL server uses `utf8` with `utf8_bin` collation and enables
`log_bin_trust_function_creators`. MySQL's PVC deletion policy requires Kubernetes 1.27 or newer.

The operator creates ClusterIP Services for the Zabbix server (`10051`), web UI (`80` to container
port `8080`), and agent (`10050`). The webserver and agent are configured to connect to the server
through its Service. Configure a component's `service.type` as `NodePort` or `LoadBalancer` to
expose it outside the cluster; the sample exposes the web UI as a NodePort. The optional
`service.port` and `service.nodePort` fields customize its Service ports.

### Zabbix resource resynchronization

After a successful Zabbix API sync, `ZabbixHostGroup` resources are periodically reconciled to
overwrite out-of-band changes made directly in Zabbix. The default interval is `10m`; configure the
operator-wide default with `--default-resync-period` on the manager. A resource can override this
using `spec.resyncPeriod`. Set it to `0s` to disable periodic reconciliation for that resource;
changes to the CR, selected `ZabbixInstance`s, or credentials still trigger reconciliation. Failed
reconciliations are retried by controller-runtime with exponential backoff rather than waiting for
the normal resync interval.

```yaml
spec:
  resyncPeriod: 30m
  zabbixInstanceSelector:
    matchLabels:
      env: production
  name: Linux servers
  uuid: 00000000000000000000000000000001
```

### Zabbix environment configuration

Operator-wide defaults are stored in the `zabbix-operator-config` ConfigMap in the operator
namespace, under `data.config.yaml`. Use `global` for shared Zabbix defaults and `images` for
service-specific image defaults. Configure `server`, `webServer`, and `agent` separately for
environment-variable entries with `name` and either `value` or `valueFrom.secretKeyRef`.
Referenced Secrets must be in each ZabbixInstance's namespace. Changes to this ConfigMap are
reconciled for every ZabbixInstance.

Operator-level `global` values and each `images` entry are defaults: values explicitly set in an
instance's `spec.global` or service `image` override the corresponding operator value. Unset
values fall back to the built-in defaults (`docker.io/zabbix`, `alpine-latest`, and each service's
standard image name). Global `commonLabels` are merged, with instance labels taking precedence.

Each service can override operator-wide values in its `spec.server.config`,
`spec.webServer.config`, or `spec.agent.config` list. Entries with the same environment variable
name are replaced by the instance-level entry. Existing service `extraEnv` entries also override
operator-wide defaults; explicit `config` entries take precedence over `extraEnv`. Literal values
are written to service-specific ConfigMaps in the ZabbixInstance namespace; secret references
remain pod environment references. Configuration changes update the pod template and roll the
affected service pods. Secret updates also restart pods that consume them. Operator-managed
connection settings take precedence over user settings. Literal operator-managed values,
including `ZBX_SERVER_HOST`, `ZBX_SERVER_PORT`, `DB_SERVER_HOST`, `DB_SERVER_PORT`,
`MYSQL_DATABASE`, and `MYSQL_USER`, are stored in generated ConfigMaps rather than embedded
directly in pod environment specs. With managed MySQL enabled, the database settings are also
present in the MySQL ConfigMap, while `MYSQL_PASSWORD` and `MYSQL_ROOT_PASSWORD` remain in its
generated Secret.

For example, the operator-wide ConfigMap can contain:

```yaml
data:
  config.yaml: |
    global:
      imageRegistry: registry.example.com
      imageRepository: zabbix
      zabbixImageTag: "7.0"
      commonLabels:
        managed-by: platform-team
    images:
      server:
        name: zabbix-server-mysql
        pullPolicy: IfNotPresent
      webServer:
        name: zabbix-web-nginx-mysql
      agent:
        name: zabbix-agent2
    # Existing operator-wide environment-variable config:
    server:
      - name: ZBX_DEBUGLEVEL
        value: "3"
      - name: ZBX_DB_PASSWORD
        valueFrom:
          secretKeyRef:
            name: zabbix-credentials
            key: db-password
    webServer: []
    agent: []
```

An instance can override a literal value and add service-specific configuration:

```yaml
spec:
  server:
    config:
      - name: ZBX_DEBUGLEVEL
        value: "4"
  webServer:
    config:
      - name: ZBX_SERVER_NAME
        value: "Production"
```

By default, the Zabbix server and agent use TCP liveness and readiness checks on ports `10051` and
`10050`; the web UI uses HTTP GET `/` on port `8080`. All three also have matching startup probes
that allow up to five minutes for startup. Managed MySQL uses `mysqladmin ping` for its liveness,
readiness, and startup probes. Set a component's `livenessProbe`, `readinessProbe`, or `startupProbe`
to override its defaults.

### To Uninstall
**Delete the instances (CRs) from the cluster:**

```sh
kubectl delete -k config/samples/
```

**Delete the APIs(CRDs) from the cluster:**

```sh
make uninstall
```

**UnDeploy the controller from the cluster:**

```sh
make undeploy
```

## Project Distribution

Following the options to release and provide this solution to the users.

### By providing a bundle with all YAML files

1. Build the installer for the image built and published in the registry:

```sh
make build-installer IMG=<some-registry>/zabbix-operator:tag
```

**NOTE:** The makefile target mentioned above generates an 'install.yaml'
file in the dist directory. This file contains all the resources built
with Kustomize, which are necessary to install this project without its
dependencies.

2. Using the installer

Users can just run 'kubectl apply -f <URL for YAML BUNDLE>' to install
the project, i.e.:

```sh
kubectl apply -f https://raw.githubusercontent.com/<org>/zabbix-operator/<tag or branch>/dist/install.yaml
```

### By providing a Helm Chart

1. Build the chart using the optional helm plugin

```sh
kubebuilder edit --plugins=helm/v2-alpha
```

2. See that a chart was generated under 'dist/chart', and users
can obtain this solution from there.

**NOTE:** If you change the project, you need to update the Helm Chart
using the same command above to sync the latest changes. Furthermore,
if you create webhooks, you need to use the above command with
the '--force' flag and manually ensure that any custom configuration
previously added to 'dist/chart/values.yaml' or 'dist/chart/manager/manager.yaml'
is manually re-applied afterwards.

## Contributing
// TODO(user): Add detailed information on how you would like others to contribute to this project

**NOTE:** Run `make help` for more information on all potential `make` targets

More information can be found via the [Kubebuilder Documentation](https://book.kubebuilder.io/introduction.html)

## License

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
