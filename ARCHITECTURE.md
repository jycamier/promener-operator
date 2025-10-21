# Promener Operator Architecture

## Overview

The Promener Operator is a Kubernetes operator that automates the collection, aggregation, and publication of Prometheus metrics documentation from multiple services.

## Components

### 1. Service Controller

**Purpose**: Monitors Kubernetes Services and collects their Prometheus metrics specifications.

**Workflow**:
1. Watches native `Service` resources with label `promener.camier.family/enabled: "true"`
2. Validates required annotations:
   - `promener.camier.family/audience`: Target audience (e.g., "admin", "developer")
   - `promener.camier.family/route`: HTTP endpoint path for the spec (e.g., "/docs/metrics")
3. Constructs URL: `http://<service-name>.<namespace>.svc.cluster.local<route>`
4. Uses `promener/pkg/docs.LoadSpecFromURL()` to fetch and parse the YAML specification
5. Stores the spec in a ConfigMap named `promener-spec-<service-name>`
6. Labels the ConfigMap with:
   - `promener.camier.family/audience`: For filtering by Documentation controller
   - `promener.camier.family/source-service`: Original service name
   - `app.kubernetes.io/managed-by: promener-operator`

**Cleanup**:
- Uses a finalizer `promener.camier.family/service-finalizer`
- Deletes associated ConfigMaps when service is deleted or disabled

**RBAC**: Requires permissions for Services (get, list, watch, update, patch) and ConfigMaps (full CRUD)

### 2. Documentation Controller

**Purpose**: Aggregates specifications from multiple services and generates unified HTML documentation.

**Workflow**:
1. Watches `Documentation` custom resources
2. Lists all ConfigMaps with matching `promener.camier.family/audience` label
3. Loads and unmarshals all specs from the ConfigMaps
4. Uses `promener/pkg/docs.HTMLBuilder` to:
   - Create a new builder with title and version
   - Add all service specs via `AddFromSpec()`
   - Generate HTML via `BuildHTML()`
5. Creates/updates three resources:
   - **ConfigMap** (`promener-html-<doc-name>`): Stores the generated HTML
   - **Deployment** (`promener-server-<doc-name>`): nginx pod serving the HTML
   - **Service** (`promener-server-<doc-name>`): Exposes the nginx deployment

**Ownership**:
- All created resources are owned by the Documentation CR via `SetControllerReference`
- Automatic cleanup when Documentation CR is deleted

**RBAC**: Requires permissions for:
- Documentation CRs (full CRUD)
- ConfigMaps (full CRUD)
- Deployments (full CRUD)
- Services (full CRUD)

### 3. Documentation CRD

**Spec Fields**:
```yaml
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: admin-metrics
spec:
  audience: admin        # Filter services by this audience
  output:
    route: /docs/admin   # Route for accessing documentation (informational)
    format: html         # Output format (currently only html supported)
```

## Data Flow

```
┌─────────────────┐
│ Service         │
│ (enabled=true)  │
│ annotations:    │
│ - audience      │
│ - route         │
└────────┬────────┘
         │ 1. Service Controller watches
         ↓
┌─────────────────┐
│ HTTP GET        │
│ /docs/metrics   │
│ (YAML spec)     │
└────────┬────────┘
         │ 2. LoadSpecFromURL()
         ↓
┌──────────────────┐
│ ConfigMap        │
│ promener-spec-*  │
│ labels:          │
│ - audience: admin│
│ data:            │
│ - spec.yaml      │
└────────┬─────────┘
         │ 3. Documentation Controller
         │    lists by audience label
         ↓
┌──────────────────┐
│ HTMLBuilder      │
│ .AddFromSpec()   │
│ .BuildHTML()     │
└────────┬─────────┘
         │ 4. Generate HTML
         ↓
┌──────────────────┐
│ ConfigMap        │
│ promener-html-*  │
│ data:            │
│ - index.html     │
└────────┬─────────┘
         │ 5. Mount in nginx
         ↓
┌──────────────────┐
│ Deployment       │
│ nginx:alpine     │
│ serves HTML      │
└────────┬─────────┘
         │ 6. Expose via Service
         ↓
┌──────────────────┐
│ Service          │
│ ClusterIP:80     │
│ promener-server-*│
└──────────────────┘
```

## Example Scenario

### Step 1: Annotate a Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: billing-service
  namespace: default
  labels:
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: "admin"
    promener.camier.family/route: "/docs/metrics"
spec:
  selector:
    app: billing
  ports:
    - port: 80
```

### Step 2: Service Controller Actions

1. Detects the service
2. Fetches YAML from `http://billing-service.default.svc.cluster.local/docs/metrics`
3. Creates ConfigMap:
   ```yaml
   apiVersion: v1
   kind: ConfigMap
   metadata:
     name: promener-spec-billing-service
     labels:
       promener.camier.family/audience: admin
       promener.camier.family/source-service: billing-service
   data:
     spec.yaml: |
       # Prometheus metrics specification
       ...
   ```

### Step 3: Create Documentation CR

```yaml
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: admin-docs
spec:
  audience: admin
  output:
    route: /docs/admin
    format: html
```

### Step 4: Documentation Controller Actions

1. Lists all ConfigMaps with `promener.camier.family/audience: admin`
2. Loads all specs (billing-service + any others)
3. Builds aggregated HTML documentation
4. Creates:
   - ConfigMap `promener-html-admin-docs` with index.html
   - Deployment `promener-server-admin-docs` (nginx)
   - Service `promener-server-admin-docs`

### Step 5: Access Documentation

```bash
# Port-forward to access locally
kubectl port-forward svc/promener-server-admin-docs 8080:80

# Open browser
open http://localhost:8080/
```

## Adding More Services

Simply annotate additional services with the same audience:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: user-service
  labels:
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: "admin"
    promener.camier.family/route: "/metrics/spec"
```

The Documentation controller will automatically:
- Detect the new ConfigMap
- Regenerate the HTML with all services
- Update the nginx deployment

## Multi-Audience Support

Create multiple Documentation CRs for different audiences:

```yaml
---
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: admin-docs
spec:
  audience: admin
  output:
    route: /docs/admin
    format: html
---
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: developer-docs
spec:
  audience: developer
  output:
    route: /docs/developer
    format: html
```

Each will aggregate only services with matching audience annotations.

## Resource Ownership and Cleanup

- **Service Controller**: ConfigMaps are owned by their source Service (via `SetOwnerReference`)
  - Deleting a Service automatically deletes its ConfigMap

- **Documentation Controller**: nginx resources are owned by Documentation CR (via `SetControllerReference`)
  - Deleting a Documentation CR automatically deletes:
    - HTML ConfigMap
    - nginx Deployment
    - nginx Service

## Future Enhancements

1. **Ingress Support**: Automatically create Ingress resources based on `output.route`
2. **Multiple Formats**: Support for `format: markdown` or `format: pdf`
3. **Status Conditions**: Update Documentation status with generation timestamp, service count
4. **Custom nginx Configuration**: Allow customizing nginx behavior via annotations
5. **Caching**: Implement smart caching to avoid unnecessary HTML regeneration
6. **Webhooks**: Add admission webhooks for validation
