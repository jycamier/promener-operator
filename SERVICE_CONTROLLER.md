# Service Controller Documentation

## Overview

The Service Controller watches native Kubernetes `Service` resources and automatically fetches documentation from services that participate in the Promener auto-documentation protocol.

## How It Works

The controller reconciles on Service CRUD operations (create, update, delete) and checks for specific labels and annotations:

### Required Label

```yaml
promener.camier.family/enabled: "true"
```

When this label is set to `"true"`, the controller will process the Service.

### Required Annotations

```yaml
promener.camier.family/audience: "admin"      # Target audience (e.g., admin, developer, user)
promener.camier.family/route: "/docs/metrics" # Documentation endpoint path
```

## Behavior

When a Service has the required label and annotations:

1. The controller constructs the documentation URL:
   ```
   http://<service-name>.<namespace>.svc.cluster.local<route>
   ```

2. Makes an HTTP GET request to this URL (timeout: 5 seconds)

3. Logs the response:
   - HTTP status code
   - Response body size (in bytes)
   - Audience value

4. Example log output:
   ```
   2025-10-21T12:00:03Z INFO  fetched metrics from service
     url=billing-admin.default.svc.cluster.local/docs/metrics
     audience=admin
     size=1420 bytes
     status=200
   ```

When a Service loses the `promener.camier.family/enabled` label or is deleted:
- The controller logs: `service disabled or deleted`

## Example Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: billing-admin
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
    - protocol: TCP
      port: 80
      targetPort: 8080
```

## Implementation Details

- **Idempotent**: Safe to run multiple times on the same Service
- **Non-blocking**: Uses context with timeout (10s for reconciliation, 5s for HTTP)
- **Error handling**: HTTP failures are logged but don't cause infinite requeue
- **RBAC**: Requires `get`, `list`, and `watch` permissions on Services

## Testing

1. Deploy the operator:
   ```bash
   make deploy IMG=<your-registry>/promener-operator:latest
   ```

2. Create a test Service:
   ```bash
   kubectl apply -f config/samples/service_with_promener.yaml
   ```

3. Check the operator logs:
   ```bash
   kubectl logs -n promener-operator-system deployment/promener-operator-controller-manager
   ```

## Configuration

The HTTP client uses a 5-second timeout by default. This is defined in the controller as:

```go
const httpTimeout = 5 * time.Second
```

To modify this timeout, edit `internal/controller/service_controller.go` and rebuild.
