# zabbix-operator - AI Agent Guide

## Project Structure

**Single-group layout (default):**
```
cmd/main.go                    Manager entry (registers controllers/webhooks)
api/<version>/*_types.go       CRD schemas (+kubebuilder markers)
api/<version>/zz_generated.*   Auto-generated (DO NOT EDIT)
internal/controller/<kind>/*   Resource-specific reconciliation logic and tests
internal/controller/zabbixsync/*  Shared target reconciliation, instance indexes, scheduling, status and group handling for cluster-scoped resources
internal/controller/zabbixexport/*  configuration.import/export helpers and checksum drift detection shared by ZabbixTemplate and ZabbixHost
internal/controller/zabbixmacro/*  User macro parsing, value resolution and comparison shared by global and host macros
internal/controller/zabbixinstance/*  ZabbixInstance components, operator user bootstrap and authentication settings (authentication.update)
internal/controller/zabbixobject/*  Generic create/get/update/delete reconciliation, reference resolution and spec comparison shared by ZabbixRole, ZabbixUserGroup, ZabbixMediaType, ZabbixUser, ZabbixScript and ZabbixAction; also runs their CRD validation envtest suite
internal/controller/zabbixobject/fakezabbix/*  In-memory Zabbix API and fake Kubernetes client helpers for controller unit tests
internal/zabbixapi/*           Shared API transport, request metrics, error classification and operator credentials
internal/webhook/*             Validation/defaulting (if present)
config/crd/bases/*             Generated CRDs (DO NOT EDIT)
config/rbac/role.yaml          Generated RBAC (DO NOT EDIT)
config/samples/*               Example CRs (edit these)
Makefile                       Build/test/deploy commands
PROJECT                        Kubebuilder metadata Auto-generated (DO NOT EDIT)
```

**Multi-group layout** (for projects with multiple API groups):
```
api/<group>/<version>/*_types.go       CRD schemas by group
internal/controller/<group>/*          Controllers by group
internal/webhook/<group>/<version>/*   Webhooks by group and version (if present)
```

Multi-group layout organizes APIs by group name (e.g., `batch`, `apps`). Check the `PROJECT` file for `multigroup: true`.

**To convert to multi-group layout:**
1. Run: `kubebuilder edit --multigroup=true`
2. Move APIs: `mkdir -p api/<group> && mv api/<version> api/<group>/`
3. Move controllers: `mkdir -p internal/controller/<group> && mv internal/controller/*.go internal/controller/<group>/`
4. Move webhooks (if present): `mkdir -p internal/webhook/<group> && mv internal/webhook/<version> internal/webhook/<group>/`
5. Update import paths in all files
6. Fix `path` in `PROJECT` file for each resource
7. Update test suite CRD paths (add one more `..` to relative paths)

## Critical Rules

### Never Edit These (Auto-Generated)
- `config/crd/bases/*.yaml` - from `make manifests`
- `config/rbac/role.yaml` - from `make manifests`
- `config/webhook/manifests.yaml` - from `make manifests`
- `**/zz_generated.*.go` - from `make generate`
- `PROJECT` - from `kubebuilder [OPTIONS]`

### Never Remove Scaffold Markers
Do NOT delete `// +kubebuilder:scaffold:*` comments. CLI injects code at these markers.

### Keep Project Structure
Keep API types in `api/<version>` and organize each resource controller and its tests under `internal/controller/<kind>`. Preserve scaffold markers required by Kubebuilder. After scaffolding a controller, place its resource-specific implementation and tests in the matching kind directory and update `cmd/main.go` imports.

### Always Use CLI Commands
Always use `kubebuilder create api` and `kubebuilder create webhook` to scaffold. Do NOT create files manually.

### E2E Tests Require an Isolated Kind Cluster
The e2e tests are designed to validate the solution in an isolated environment (similar to GitHub Actions CI).
Ensure you run them against a dedicated [Kind](https://kind.sigs.k8s.io/) cluster (not your “real” dev/prod cluster).

## After Making Changes

**After editing `*_types.go` or markers:**
```
make manifests  # Regenerate CRDs/RBAC from markers
make generate   # Regenerate DeepCopy methods
```

**After editing `*.go` files:**
```
make lint-fix   # Auto-fix code style
make test       # Run unit tests
```

## CLI Commands Cheat Sheet

### Create API (your own types)
```bash
kubebuilder create api --group <group> --version <version> --kind <Kind>
```

### Deploy Image Plugin (scaffold to deploy/manage ANY container image)

Generate a controller that deploys and manages a container image (nginx, redis, memcached, your app, etc.):

```bash
# Example: deploying memcached
kubebuilder create api --group example.com --version v1alpha1 --kind Memcached \
  --image=memcached:alpine \
  --plugins=deploy-image.go.kubebuilder.io/v1-alpha
```

Scaffolds good-practice code: reconciliation logic, status conditions, finalizers, RBAC. Use as a reference implementation.


### Create Webhooks
```bash
# Validation + defaulting
kubebuilder create webhook --group <group> --version <version> --kind <Kind> \
  --defaulting --programmatic-validation

# Conversion webhook (for multi-version APIs)
kubebuilder create webhook --group <group> --version v1 --kind <Kind> \
  --conversion --spoke v2
```

### Controller for Core Kubernetes Types
```bash
# Watch Pods
kubebuilder create api --group core --version v1 --kind Pod \
  --controller=true --resource=false

# Watch Deployments
kubebuilder create api --group apps --version v1 --kind Deployment \
  --controller=true --resource=false
```

### Controller for External Types (e.g., from other operators)

Watch resources from external APIs (cert-manager, Argo CD, Istio, etc.):

```bash
# Example: watching cert-manager Certificate resources
kubebuilder create api \
  --group cert-manager --version v1 --kind Certificate \
  --controller=true --resource=false \
  --external-api-path=github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1 \
  --external-api-domain=io \
  --external-api-module=github.com/cert-manager/cert-manager
```

**Note:** Use `--external-api-module=<module>@<version>` only if you need a specific version. Otherwise, omit `@<version>` to use what's in go.mod.

### Webhook for External Types

```bash
# Example: validating external resources
kubebuilder create webhook \
  --group cert-manager --version v1 --kind Issuer \
  --defaulting \
  --external-api-path=github.com/cert-manager/cert-manager/pkg/apis/certmanager/v1 \
  --external-api-domain=io \
  --external-api-module=github.com/cert-manager/cert-manager
```

## Testing & Development

```bash
make test              # Run unit tests (uses envtest: real K8s API + etcd)
make run               # Run locally (uses current kubeconfig context)
```

Tests use **Ginkgo + Gomega** (BDD style). Check `suite_test.go` for setup.

## Deployment Workflow

```bash
# 1. Regenerate manifests
make manifests generate

# 2. Build & deploy
export IMG=<registry>/<project>:tag
make docker-build docker-push IMG=$IMG  # Or: kind load docker-image $IMG --name <cluster>
make deploy IMG=$IMG

# 3. Test
kubectl apply -k config/samples/

# 4. Debug
kubectl logs -n <project>-system deployment/<project>-controller-manager -c manager -f
```

### API Design

**Key markers for** `api/<version>/*_types.go`:

```go
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:printcolumn:name="Status",type=string,JSONPath=".status.conditions[?(@.type=='Ready')].status"

// On fields:
// +kubebuilder:validation:Required
// +kubebuilder:validation:Minimum=1
// +kubebuilder:validation:MaxLength=100
// +kubebuilder:validation:Pattern="^[a-z]+$"
// +kubebuilder:default="value"
```

- **Use** `metav1.Condition` for status (not custom string fields)
- **Use predefined types**: `metav1.Time` instead of `string` for dates
- **Follow K8s API conventions**: Standard field names (`spec`, `status`, `metadata`)

### Controller Design

**RBAC markers in** `internal/controller/*_controller.go`:

```go
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=mygroup.example.com,resources=mykinds/finalizers,verbs=update
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
```

**Implementation rules:**
- **Idempotent reconciliation**: Safe to run multiple times
- **Re-fetch before updates**: `r.Get(ctx, req.NamespacedName, obj)` before `r.Update` to avoid conflicts
- **Structured logging**: `log := log.FromContext(ctx); log.Info("msg", "key", val)`
- **Owner references**: Enable automatic garbage collection (`SetControllerReference`)
- **Watch secondary resources**: Use `.Owns()` or `.Watches()`, not just `RequeueAfter`
- **Finalizers**: Clean up external resources (buckets, VMs, DNS entries)

### Zabbix Resource Reconciliation Strategy

`ZabbixInstance` manages the Kubernetes components that make up an instance and is responsible for making the Zabbix API available. After the API is ready, bootstrap a dedicated `zabbix-operator` user using the initial Admin account, create and generate an API token for it, and store the user ID and token in an owned Kubernetes Secret. On upgrades from the previous Admin-password bootstrap, fall back to the credentials in the legacy Admin Secret if the initial Admin credentials no longer work. The operator user must have the role and user-group permissions required by managed APIs (some operations, including host-group creation, require Super admin); never store credentials in CR status or logs. All subsequent Zabbix API controllers authenticate with the stored API token, not the Admin account. Reconciliation of objects inside Zabbix (such as template groups, templates, host groups, hosts, and macros) is a separate concern and must use the Zabbix API only after the target instance is ready.

#### CRD and ownership contract

- Model Zabbix objects as cluster-scoped Kubernetes custom resources so one resource can be discovered cluster-wide and applied across namespaces. Select target namespaced `ZabbixInstance` resources using a `spec.zabbixInstanceSelector` LabelSelector that matches labels on the instances, rather than requiring a single-instance reference. This lets one CR declare the desired object once and reconcile it into every matching Zabbix instance. If no instances match, report that state clearly and watch for label/instance changes so reconciliation starts when a target becomes available. Use separate controllers for independently managed object types rather than putting every Zabbix object into the `ZabbixInstance` reconcile loop.
- The operator owns **all fields** of every Zabbix object represented by a CR. CRD specs must expose all fields of the corresponding supported Zabbix API object; do not silently omit fields that the operator would then be unable to preserve or manage. Keep the API schema aligned with the supported Zabbix version (currently 7.4).
- Reflect API mutability in the CRD: writable properties belong in `spec`; read-only API properties belong in per-instance `status`; properties writable only at creation must be treated as immutable after creation. For example, a host group's `name` is managed, `uuid` may be supplied on creation but cannot be changed later, and `groupid`/`flags` are observed fields.
- Do not distinguish objects created or modified manually in Zabbix from objects created by the operator. On reconciliation, the CR is authoritative: overwrite manual changes so the Zabbix object matches the CR spec.
- Normalize defaults and canonicalize equivalent representations before comparing desired and observed state. Make no Zabbix API update when the effective object has not changed. Store observed identifiers and useful synchronization state in status, but never treat status as the source of desired state.
- Before creating or updating an object, read the current object from Zabbix, compare its normalized managed fields with the desired spec, and write only when there is a real difference. Prefer a bulk read/list per target instance when the Zabbix API supports filtering by the operator's stable UID/tag; build an in-memory lookup and reconcile the relevant objects from that result instead of issuing one GET per CR. Use targeted GETs when bulk retrieval is unavailable or would return an unbounded/excessive result set. Bulk reads are an optimization only: retain per-object comparison, bounded memory/concurrency, and correct handling of pagination and partial failures.

#### Reconciliation, dependencies, and scale

- Reconcile one object at a time per selected target instance. Resolve its declared dependencies (for example, host groups and linked templates) within that instance before applying it. If a dependency is not ready, set a `Ready=False` condition with a dependency reason for that target and requeue when the dependency changes; do not repeatedly list and rebuild the entire object graph. Track per-target outcomes in status when a CR fans out to multiple instances so success on one instance does not hide failure on another.
- Watch referenced resources and map changes to only the dependent CRs. Use field indexes or equivalent indexed lookups for references; avoid listing every host or template on each reconcile.
- A template change updates the template itself. Do not proactively update every linked host: Zabbix applies linked-template changes to hosts. Host reconciliation changes a host only when that host's own desired state or its dependency reference changes.
- Limit per-instance API concurrency and use batching where supported. Isolate work between instances so a large or slow instance does not block unrelated instances. Reconciliation must remain idempotent and safe under retries. A bulk read may reduce API calls, but must not trigger writes for unchanged objects or cause a template update to fan out into host updates.

#### Errors, status, and deletion

- Report reconciliation state with Kubernetes conditions (`metav1.Condition`), including `observedGeneration`, a clear reason, and an actionable message. Keep transient API errors visible in status while returning/requeueing errors using controller-runtime backoff. Do not hide errors or report success when the Zabbix API operation failed.
- Treat invalid specs and permanent API validation errors as failed conditions; avoid tight retry loops. Retry transient connectivity, timeout, and rate-limit failures with backoff. Never include secret macro values or credentials in status or logs.
- Add a finalizer before creating a Zabbix object on any target instance. When its CR is deleted, delete the corresponding object from every target instance where it may have been reconciled, including instances no longer selected by the current label. If deletion fails or the API cannot confirm deletion on any target, retain the finalizer, report `Ready=False`/progressing deletion state with per-target error details in status, and retry. Remove the finalizer only after the object is confirmed absent from all applicable instances.
- Apply this delete policy regardless of whether the object was originally created or later modified manually. Do not leave an orphan in Zabbix merely because its fields or provenance differ from the CR.

### Logging

**Follow Kubernetes logging message style guidelines:**

- Start from a capital letter
- Do not end the message with a period
- Active voice: subject present (`"Deployment could not create Pod"`) or omitted (`"Could not create Pod"`)
- Past tense: `"Could not delete Pod"` not `"Cannot delete Pod"`
- Specify object type: `"Deleted Pod"` not `"Deleted"`
- Balanced key-value pairs

```go
log.Info("Starting reconciliation")
log.Info("Created Deployment", "name", deploy.Name)
log.Error(err, "Failed to create Pod", "name", name)
```

**Reference:** https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md#message-style-guidelines

### Webhooks
- **Create all types together**: `--defaulting --programmatic-validation --conversion`
- **When`--force`is used**: Backup custom logic first, then restore after scaffolding
- **For multi-version APIs**: Use hub-and-spoke pattern (`--conversion --spoke v2`)
  - Hub version: Usually oldest stable version (v1)
  - Spoke versions: Newer versions that convert to/from hub (v2, v3)
  - Example: `--group crew --version v1 --kind Captain --conversion --spoke v2` (v1 is hub, v2 is spoke)

### Learning from Examples

The **deploy-image plugin** scaffolds a complete controller following good practices. Use it as a reference implementation:

```bash
kubebuilder create api --group example --version v1alpha1 --kind MyApp \
  --image=<your-image> --plugins=deploy-image.go.kubebuilder.io/v1-alpha
```

Generated code includes: status conditions (`metav1.Condition`), finalizers, owner references, events, idempotent reconciliation.

## Distribution Options

### Option 1: YAML Bundle (Kustomize)

```bash
# Generate dist/install.yaml from Kustomize manifests
make build-installer IMG=<registry>/<project>:tag
```

**Key points:**
- The `dist/install.yaml` is generated from Kustomize manifests (CRDs, RBAC, Deployment)
- Commit this file to your repository for easy distribution
- Users only need `kubectl` to install (no additional tools required)

**Example:** Users install with a single command:
```bash
kubectl apply -f https://raw.githubusercontent.com/<org>/<repo>/<tag>/dist/install.yaml
```

### Option 2: Helm Chart

```bash
kubebuilder edit --plugins=helm/v2-alpha                      # Generates dist/chart/ (default)
kubebuilder edit --plugins=helm/v2-alpha --output-dir=charts  # Generates charts/chart/
```

**For development:**
```bash
make helm-deploy IMG=<registry>/<project>:<tag>          # Deploy manager via Helm
make helm-deploy IMG=$IMG HELM_EXTRA_ARGS="--set ..."    # Deploy with custom values
make helm-status                                         # Show release status
make helm-uninstall                                      # Remove release
make helm-history                                        # View release history
make helm-rollback                                       # Rollback to previous version
```

**For end users/production:**
```bash
helm install my-release ./<output-dir>/chart/ --namespace <ns> --create-namespace
```

**Important:** If you add webhooks or modify manifests after initial chart generation:
1. Backup any customizations in `<output-dir>/chart/values.yaml` and `<output-dir>/chart/manager/manager.yaml`
2. Re-run: `kubebuilder edit --plugins=helm/v2-alpha --force` (use same `--output-dir` if customized)
3. Manually restore your custom values from the backup

### Publish Container Image

```bash
export IMG=<registry>/<project>:<version>
make docker-build docker-push IMG=$IMG
```

## References

### Essential Reading
- **Kubebuilder Book**: https://book.kubebuilder.io (comprehensive guide)
- **controller-runtime FAQ**: https://github.com/kubernetes-sigs/controller-runtime/blob/main/FAQ.md (common patterns and questions)
- **Good Practices**: https://book.kubebuilder.io/reference/good-practices.html (why reconciliation is idempotent, status conditions, etc.)
- **Logging Conventions**: https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md#message-style-guidelines (message style, verbosity levels)

### API Design & Implementation
- **API Conventions**: https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md
- **Operator Pattern**: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
- **Markers Reference**: https://book.kubebuilder.io/reference/markers.html

### Tools & Libraries
- **controller-runtime**: https://github.com/kubernetes-sigs/controller-runtime
- **controller-tools**: https://github.com/kubernetes-sigs/controller-tools
- **Kubebuilder Repo**: https://github.com/kubernetes-sigs/kubebuilder

### Qualification Work Document
- **Working Google Doc ("Zabbix Operators")**: https://docs.google.com/document/d/1jW4sePwOxhCTAAs0CIL-BPr3hJHvP6RyiYm4sYrDPCQ (document ID `1jW4sePwOxhCTAAs0CIL-BPr3hJHvP6RyiYm4sYrDPCQ`). Use this document for all qualification-work edits and reviews; do not ask the user for the link again.
- Do not generate the CRD field reference appendix (Appendix 1) in the document unless the user explicitly asks for it.

### Zabbix Design
- **Zabbix Target Version**: 7.4
- **Zabbix Official Documentation**: https://www.zabbix.com/documentation/current/manual
- **Zabbix API Documentation**: https://www.zabbix.com/documentation/current/manual/api
- **Zabbix API Client Repository**: https://github.com/Deepreo/gozabbix
