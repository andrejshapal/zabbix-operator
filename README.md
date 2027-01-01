# zabbix-operator
The Zabbix Operator is intended to simplify the deployment, configuration and management of Zabbix instances in Kubernetes. Its primary users are DevOps, systems and monitoring engineers, as well as other IT infrastructure specialists responsible for maintaining and configuring Zabbix systems. The operator will allow users to manage Zabbix configuration declaratively and integrate configuration changes into software development workflows through version control and CI/CD automation.
## Description
- The operator provides 14 custom resource types with their controllers. It deploys a Zabbix instance and manages its host groups, template groups, templates, hosts, proxy groups, proxies, roles, user groups, users, media types, global macros, scripts and actions.
- One configuration resource can be synchronised to several Zabbix instances selected by labels. The state of every instance is reported in the resource status.
- Secret values are read from Kubernetes Secrets, and dependencies between resources are resolved by the operator.

## Getting Started

### Prerequisites
- go version v1.24.6+
- docker version 17.03+.
- kubectl version v1.11.3+.
- Access to a Kubernetes v1.11.3+ cluster.

### Fast to minikube
```sh
make manifests docker-build IMG=njuhaandrej/zabbix-operator:0.0.4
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

After a successful Zabbix API sync, cluster-scoped resources are periodically reconciled to
overwrite out-of-band changes made directly in Zabbix. The default interval is `10m`; configure the
operator-wide default with `--default-resync-period` on the manager. A resource can override this
using `spec.resyncPeriod`. Set it to `0s` to disable periodic reconciliation for that resource;
changes to the CR, selected `ZabbixInstance`s, or credentials still trigger reconciliation.
`--resync-jitter=20` spreads the default interval over 8–12 minutes; use `0` for fixed intervals.
Transient errors retry with backoff. Invalid specs wait for a correction. Requests rejected as
invalid parameters are revisited on changes or the next periodic check, not in a tight retry loop.

Hosts and templates check the full Zabbix export on every reconciliation by default. To reduce
export traffic, set `spec.fullDriftCheckPeriod: 1h` alongside `spec.resyncPeriod: 10m`.
Healthy, unchanged targets still check existence and identity on every sync. Changes to desired
configuration, failed attempts and manual requests bypass this optimization. With periodic
reconciliation disabled, the drift period does not schedule a separate timer.

To request a full check, change the annotation value, for example:

```sh
kubectl annotate zabbixhost my-host zabbix.swisscom.com/reconcile-at="$(date +%s)" --overwrite
```

`status.targets` reports each instance UID, last successful generation, reason and transition time.
An unsuccessful follow-up step retains the remote ID; only successful targets consume the request.
The manager metrics endpoint exposes `zabbix_api_requests_total`, `zabbix_api_errors_total`,
`zabbix_api_request_duration_seconds`, `zabbix_api_requests_in_flight` and
`zabbix_api_resource_operations_total` by API method. Batched writes count as one operation.
`zabbix_operator_target_reconcile_duration_seconds`, `zabbix_operator_dependency_waits_total`
and `zabbix_operator_drift_detected_total` distinguish controller work, blocked targets and export
drift. Metric labels do not contain individual resource names or token values.

The manager accepts three positive concurrency limits: `--max-concurrent-reconciles` (5 resources
per controller), `--max-concurrent-instances` (3 targets per resource, including cleanup), and
`--max-concurrent-requests-per-instance` (10 in-flight API requests per instance across controllers
in one manager). Requests time out individually after 30 seconds. A failed target does not cancel
other targets. Dependencies must be ready for the current generation on the specific instance.

```yaml
spec:
  resyncPeriod: 30m
  zabbixInstanceSelector:
    matchLabels:
      env: production
  name: Linux servers
  uuid: 00000000000000000000000000000001
```

Zabbix proxy groups have no UUID. A `ZabbixProxyGroup` is tracked by the proxy group ID recorded in
`status.targets` and, if that is lost, found by its unique name. It manages `name`, `description`,
`failoverDelay` (default `1m`) and `minOnline` (default `1`); `status.targets[].state` reports the
proxy group state observed during the last reconciliation.

A `ZabbixProxy` manages all writable Zabbix proxy properties and is tracked like a proxy group (ID,
then unique name). Instead of a Zabbix ID, `spec.proxyGroupRef.name` names a `ZabbixProxyGroup`
resource; in every selected instance the operator uses the proxy group ID from that resource's
`status.targets`. Until the proxy group is ready in an instance, the proxy reports `Ready=False`
with reason `DependencyNotReady` and is reconciled again when the proxy group changes.
`localAddress` is required with a proxy group. Properties that do not apply to the operating mode
(`address`, `port` and `tlsConnect` for passive proxies; `allowedAddresses` and `tlsAccept` for
active ones) are rejected by validation. Setting `customTimeouts` enables proxy-specific timeouts.

PSK encryption reads `tlsPSKIdentity` and `tlsPSK` from Secrets in the operator namespace
(`--operator-namespace`, defaulting to `POD_NAMESPACE`) through `secretKeyRef`:

```yaml
spec:
  operatingMode: Active
  tlsAccept: [PSK]
  tlsPSKIdentity:
    secretKeyRef: {name: proxy-psk, key: identity}
  tlsPSK:
    secretKeyRef: {name: proxy-psk, key: psk}
```

Zabbix does not return PSKs, so the operator stores a SHA-256 checksum in
`status.targets[].tlsPSKChecksum` and writes the PSK again when the Secret changes. A PSK changed
directly in Zabbix cannot be detected.

A `ZabbixGlobalMacro` manages a Zabbix global macro (`macro`, `type`, `value`, `description`). It is
tracked by the global macro ID and, if that is lost, by the macro name and context. Equivalent
forms, e.g. `{$PATH:"/tmp"}` and `{$PATH:/tmp}`, identify the same macro and do not cause updates.
`type` is `TEXT` (default), `SECRET_TEXT` or `VAULT`, as in Zabbix exports. `value` and `valueFrom`
are mutually exclusive; `valueFrom` reads the value from a Secret in the operator namespace, and
`SECRET_TEXT` macros must use it:

```yaml
spec:
  zabbixInstanceSelector:
    matchLabels:
      env: production
  macro: '{$SNMP_COMMUNITY}'
  type: SECRET_TEXT
  valueFrom:
    secretKeyRef: {name: zabbix-macros, key: snmp-community}
```

Zabbix does not return secret macro values, so the operator stores an HMAC-SHA256 checksum keyed
with its API token in `status.targets[].valueChecksum` and writes the value again when the Secret
changes or the token is rotated. A secret value changed directly in Zabbix cannot be detected. Host,
host prototype and template macros have no resource of their own; they are declared in the specs
of those resources.

A `ZabbixTemplate` manages a Zabbix template with all its entities: macros, value maps, items,
triggers, graphs, discovery rules (with item, trigger, graph and host prototypes and overrides),
web scenarios and dashboards. Apart from the operator fields, the spec uses the format of a Zabbix
YAML export (version 7.4), so an exported template can be copied into the spec with few changes:

- Replace `groups` with `templateGroupRefs` naming `ZabbixTemplateGroup` resources.
- Replace `templates` (linked templates) with `templateRefs` naming `ZabbixTemplate` resources;
  the same applies to host prototype `templates` and discovery rule override operations.
- Replace host prototype `group_links` with `hostGroupRefs` naming `ZabbixHostGroup` resources.
- Move the top-level `triggers` and `graphs` of the export (those using several items) into the spec.
- Replace secret macro values with `valueFrom`.

```yaml
spec:
  zabbixInstanceSelector:
    matchLabels:
      env: production
  templateGroupRefs:
    - name: templates-custom
  template: Custom Linux
  name: Custom Linux
  macros:
    - macro: '{$CPU.UTIL.CRIT}'
      value: '90'
  items:
    - name: CPU utilization
      type: DEPENDENT
      key: system.cpu.util
      value_type: FLOAT
      units: '%'
      master_item:
        key: system.cpu.util.raw
```

The operator writes the template with `configuration.import`. It stores a checksum of the imported
document (`status.targets[].documentChecksum`) and of the template's export
(`status.targets[].exportChecksum`), and imports again only when the spec, a referenced Secret or
the export changes, so manual changes are reverted and entities missing from the spec are deleted.
`interface_ref` is not allowed in templates. Referenced resources must be ready in the same instance first.
UUIDs from the export are kept, so the template and its entities keep their identity in Zabbix.
The template UUID is immutable. Missing UUIDs are derived from the resource name and each entity's
key or name, so they stay stable; changing a key, or a trigger's name or expressions, then recreates
the entity and loses its history. Copies of an export used for different templates must not share
UUIDs; remove them from the copy to let the operator derive new ones.
Template and host prototype macros of type `SECRET_TEXT` are tracked with a checksum in
`status.targets[].valueChecksum`, as for global macros.
To keep the CRD validation cost within Kubernetes limits, a template has at most 500 discovery
rules, a discovery rule at most 10 host prototypes and a host prototype at most 100 macros.

A `ZabbixHost` manages a Zabbix host with its interfaces, macros, inventory, tags, value maps,
items, triggers, graphs, discovery rules and web scenarios. Like templates, the spec uses the format
of a Zabbix YAML export (version 7.4), with these changes:

- Replace `groups` with `hostGroupRefs` naming `ZabbixHostGroup` resources.
- Replace `templates` with `templateRefs` naming `ZabbixTemplate` resources.
- Replace `proxy` and `proxy_group` with `proxyRef` (a `ZabbixProxy`) and `proxyGroupRef`
  (a `ZabbixProxyGroup`); `monitored_by` must be `PROXY` or `PROXY_GROUP` respectively.
- Move the top-level `triggers` and `graphs` of the export into the spec.
- Replace secret macro values with `valueFrom`, and `ipmi_password` with `ipmiPasswordFrom`.

```yaml
spec:
  zabbixInstanceSelector:
    matchLabels:
      env: production
  hostGroupRefs:
    - name: linux-servers
  templateRefs:
    - name: custom-linux
  host: web-01
  interfaces:
    - interface_ref: if1
      type: AGENT
      ip: 10.0.0.10
      port: '10050'
  items:
    - name: Agent ping
      key: agent.ping
      interface_ref: if1
```

Host exports contain no UUIDs; UUIDs in the spec are ignored. Drift is detected with the same
document and export checksums as for templates. Changing `host` renames the host with
`host.update` before importing. In `AUTOMATIC` inventory mode only the inventory fields set in the
spec are managed. Encryption is not part of exports and is set with `host.update`: `tlsConnect`,
`tlsAccept`, `tlsIssuer`, `tlsSubject`, `tlsPSKIdentity` and `tlsPSK` (read from a Secret). Zabbix
does not return the PSK, so it is tracked with a checksum in `status.targets[].tlsPSKChecksum`.

#### Users, notifications and actions

These kinds are reconciled with the Zabbix `create`, `get`, `update` and `delete` methods. Objects
are matched by name, so existing objects with the same name are adopted and overwritten. References
use the names of Kubernetes resources and are resolved to the Zabbix IDs of each instance; a
reference that is not ready yet sets `Ready=False` with reason `DependencyNotReady`.

| Kind | Zabbix object | References |
|------|---------------|------------|
| `ZabbixRole` | User role (`role`) | Frontend modules by manifest ID |
| `ZabbixUserGroup` | User group (`usergroup`) | `ZabbixHostGroup`, `ZabbixTemplateGroup` |
| `ZabbixMediaType` | Media type (`mediatype`), using the field names of media type exports | — |
| `ZabbixUser` | User (`user`) | `ZabbixRole`, `ZabbixUserGroup`, `ZabbixMediaType` |
| `ZabbixScript` | Global script (`script`) | `ZabbixHostGroup`, `ZabbixUserGroup` |
| `ZabbixAction` | Trigger, discovery, autoregistration and internal actions (`action`) | `ZabbixHostGroup`, `ZabbixHost`, `ZabbixTemplate`, `ZabbixProxy`, `ZabbixMediaType`, `ZabbixUserGroup`, `ZabbixUser`, `ZabbixScript` |

Passwords and secrets (`passwordFrom`, `clientSecretFrom`) are read from Secrets in the operator
namespace. Zabbix does not return them, so they are tracked with checksums in status and resent
when the Secret changes. The `zabbix-operator` user cannot be managed with a `ZabbixUser`; take care
when managing the built-in Super admin role or the groups of the operator user, because removing
its permissions breaks reconciliation.

`spec.apiTokens` of a `ZabbixUser` manages the API tokens of the user (name, description, status
and expiry). The operator owns all tokens of the user and deletes tokens that are not listed. The
generated token values are written to the Secret `<instance name>-<ZabbixUser name>-api-tokens` in the namespace of
every selected `ZabbixInstance`, with one key per token name, since every instance issues its own
tokens. The Secret is controlled by the `ZabbixUser` and deleted with it; delete a key from the
Secret to regenerate that token. A Secret with that name that is not controlled by the user is
never modified. If the combined name exceeds 253 characters, the Secret name is
`zabbix-<SHA-256 of instance name, NUL, and user resource name>-api-tokens`.

```yaml
spec:
  apiTokens:
    - name: grafana
      description: Grafana data source
    - name: ci
      status: Enabled
      expiresAt: "2030-01-01T00:00:00Z"
```

Action trigger conditions reference a trigger by the host or template it belongs to and its name:

```yaml
conditions:
  - type: Trigger
    trigger:
      templateRef:
        name: example-service-by-http
      name: 'Example: Request rate is too high'
```

The name must match exactly one trigger. GlobalScript operations require a `ZabbixScript` with
scope `ActionOperation`. `eventSource` is immutable. Service actions, discovery rule and discovery check
conditions, MFA methods and user directories are not supported.

#### Authentication settings

`spec.authentication` of a `ZabbixInstance` manages the frontend authentication settings
(`authentication.update`). When it is omitted, the settings are left untouched; when it is set, the
operator owns all of them and resets unspecified settings to the Zabbix defaults. HTTP, LDAP, SAML
and MFA authentication are enabled by adding their section:

```yaml
spec:
  authentication:
    defaultAuthentication: LDAP       # Internal (default) or LDAP
    passwordPolicy:
      minLength: 12
      requireMixedCase: true
      requireDigits: true
      requireSpecialCharacters: false
      avoidEasyToGuess: true
    http:                             # requires $ALLOW_HTTP_AUTH in the frontend configuration
      loginForm: Zabbix
      stripDomains: [example.com]
    ldap:
      userDirectory: Corporate LDAP   # default LDAP directory (managed here or created manually)
      userDirectories:
        - name: Corporate LDAP
          host: ldap.example.com
          port: 389
          baseDN: dc=example,dc=com
          searchAttribute: uid
          bindDN: cn=zabbix,dc=example,dc=com
          bindPasswordSecretKeyRef:
            name: ldap-bind
            key: password
      provisioning: true
      provisionInterval: 1h
    saml:
      provisioning: false
    deprovisionedUserGroupRef:
      name: deprovisioned-users       # ZabbixUserGroup with status Disabled
    mfa:
      defaultMethod: TOTP             # name of an MFA method in Zabbix
```

LDAP directories listed in `ldap.userDirectories` and the optional `saml.userDirectory` are
created or updated before authentication is applied. Only directories recorded as managed by this
instance are removed when deleted from the list; pre-existing directories are not adopted or
deleted. A removed directory is retained while it remains selected as the default, is referenced
by an LDAP-enabled `ZabbixUserGroup`, or is still enabled in Zabbix authentication. LDAP bind
passwords and SAML certificates/private keys are read from Secrets in the
`ZabbixInstance` namespace and are not stored in status. A `ZabbixUserGroup` can select a managed
LDAP directory with `spec.userDirectoryName` when `guiAccess: LDAP`; empty uses Zabbix's default
LDAP directory. MFA methods and LDAP directories omitted from the managed lists are not managed
by the operator and may still be referenced by name. Provisioning requires
`deprovisionedUserGroupRef`; its role, user-group and media-type references must be ready in the
instance. Until they are, directories are created without provisioning enabled. The outcome is reported in the
`AuthenticationConfigured` condition of the instance, and the settings are checked for drift every
`--default-resync-period`. The operator authenticates with an API token, so changing the default
authentication or the password policy does not affect it.

The `ZabbixInstance` `Ready` condition becomes `True` once the web Deployment is available
and the operator has verified access to the Zabbix API with its own credentials.
`AuthenticationConfigured` separately reports whether the requested authentication settings were applied.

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

### Zabbix API integration checks

`go test -tags=integration ./internal/controller/zabbixsync -run TestGroupAPIIntegration -count=1`
uses `ZABBIX_TEST_URL` (the JSON-RPC endpoint) and `ZABBIX_TEST_TOKEN` for an isolated Zabbix
instance. It creates temporary host and template groups, checks unchanged sync, renaming and
drift repair, and deletes them during cleanup. It needs no Kubernetes cluster.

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
