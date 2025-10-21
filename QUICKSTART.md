# Promener Operator - Quick Start Guide

## Prerequisites

- Kubernetes cluster (v1.11.3+)
- kubectl configured
- Go 1.25.1+ (for building from source)
- Docker (for building images)

## Installation

### Option 1: Deploy from Source

```bash
# Clone the repository
git clone https://github.com/jycamier/promener-operator
cd promener-operator

# Install CRDs
make install

# Run locally (for development)
make run

# OR build and deploy to cluster
make docker-build docker-push IMG=<your-registry>/promener-operator:latest
make deploy IMG=<your-registry>/promener-operator:latest
```

### Option 2: Quick Deploy (assumes image is already built)

```bash
# Install CRDs
kubectl apply -f config/crd/bases/

# Deploy operator
kubectl apply -f config/default/
```

## Quick Example

### 1. Create a Service with Promener Annotations

Create a service that exposes Prometheus metrics documentation:

```yaml
# example-service.yaml
apiVersion: v1
kind: Service
metadata:
  name: my-api-service
  namespace: default
  labels:
    app: my-api
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: "admin"
    promener.camier.family/route: "/docs/metrics"
spec:
  selector:
    app: my-api
  ports:
    - protocol: TCP
      port: 80
      targetPort: 8080
```

Apply it:
```bash
kubectl apply -f example-service.yaml
```

**Important**: Your service must actually serve a Prometheus metrics YAML specification at the specified route!

Example response from `http://my-api-service.default.svc.cluster.local/docs/metrics`:

```yaml
info:
  title: My API Metrics
  description: Metrics exposed by My API service
  version: 1.0.0

service:
  name: my-api
  description: API for managing users

metrics:
  - name: http_requests_total
    type: counter
    help: Total number of HTTP requests
    labels:
      - name: method
        description: HTTP method
      - name: status
        description: HTTP status code
```

### 2. Create a Documentation Resource

Create a Documentation CR to aggregate and publish the docs:

```yaml
# documentation.yaml
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: admin-metrics-doc
  namespace: default
spec:
  audience: admin
  output:
    route: /docs/admin
    format: html
```

Apply it:
```bash
kubectl apply -f documentation.yaml
```

### 3. Verify Resources Were Created

Check that the operator created the necessary resources:

```bash
# Check ConfigMap with service spec
kubectl get configmap promener-spec-my-api-service

# Check ConfigMap with generated HTML
kubectl get configmap promener-html-admin-metrics-doc

# Check nginx deployment
kubectl get deployment promener-server-admin-metrics-doc

# Check service
kubectl get service promener-server-admin-metrics-doc
```

### 4. Access the Documentation

Port-forward to access the HTML documentation:

```bash
kubectl port-forward svc/promener-server-admin-metrics-doc 8080:80
```

Open your browser to: http://localhost:8080/

You should see the aggregated HTML documentation for all services with `audience: admin`.

## Adding More Services

Simply annotate additional services:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: billing-service
  labels:
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: "admin"
    promener.camier.family/route: "/api/docs/metrics"
spec:
  # ...service spec...
```

The Documentation will automatically update to include the new service's metrics!

## Multi-Audience Example

### Developer Documentation

```yaml
apiVersion: promener.camier.family/v1alpha1
kind: Documentation
metadata:
  name: developer-metrics-doc
spec:
  audience: developer
  output:
    route: /docs/developer
    format: html
```

### Mark Services for Developers

```yaml
apiVersion: v1
kind: Service
metadata:
  name: internal-api
  labels:
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: "developer"
    promener.camier.family/route: "/docs/spec"
spec:
  # ...
```

Now you have separate documentation portals for different audiences!

## Troubleshooting

### Service Not Appearing in Documentation

Check the operator logs:
```bash
kubectl logs -n promener-operator-system deployment/promener-operator-controller-manager
```

Common issues:
1. **Service doesn't have the correct labels**:
   - Verify `promener.camier.family/enabled: "true"` is present
2. **Service doesn't have required annotations**:
   - Both `promener.camier.family/audience` and `promener.camier.family/route` must be set
3. **Metrics endpoint is not reachable**:
   - The URL must be accessible from within the cluster
   - Check: `kubectl run -it --rm debug --image=curlimages/curl --restart=Never -- curl http://<service>.<namespace>.svc.cluster.local<route>`
4. **Metrics endpoint doesn't return valid YAML**:
   - The response must be valid YAML in the promener specification format

### ConfigMap Not Created

Check Service controller logs for errors:
```bash
kubectl logs -n promener-operator-system deployment/promener-operator-controller-manager | grep service-controller
```

Verify the service endpoint returns valid YAML:
```bash
# From within cluster
kubectl run test --image=curlimages/curl --rm -it -- \
  curl http://my-api-service.default.svc.cluster.local/docs/metrics
```

### HTML Not Generated

Check Documentation controller logs:
```bash
kubectl logs -n promener-operator-system deployment/promener-operator-controller-manager | grep documentation
```

Verify ConfigMaps exist with correct labels:
```bash
kubectl get configmap -l promener.camier.family/audience=admin
```

### Nginx Pod Not Starting

Check the deployment:
```bash
kubectl describe deployment promener-server-admin-metrics-doc
kubectl logs deployment/promener-server-admin-metrics-doc
```

## Cleanup

### Remove a Service from Documentation

Remove the label or set it to false:
```bash
kubectl label service my-api-service promener.camier.family/enabled=false --overwrite
```

Or delete the annotation:
```bash
kubectl annotate service my-api-service promener.camier.family/audience-
```

### Delete Documentation Portal

```bash
kubectl delete documentation admin-metrics-doc
```

This will automatically delete:
- HTML ConfigMap
- nginx Deployment
- nginx Service

### Uninstall Operator

```bash
make undeploy
make uninstall
```

## Example YAML Specification Format

Your service must return a YAML specification in this format:

```yaml
info:
  title: Service Name
  description: Service description
  version: 1.0.0

service:
  name: my-service
  description: Detailed service description
  server:
    url: http://my-service:8080/metrics

metrics:
  - name: metric_name
    type: counter  # counter, gauge, histogram, or summary
    help: Metric description
    labels:
      - name: label_name
        description: Label description
        values:
          - value1
          - value2

  - name: another_metric
    type: gauge
    help: Another metric
    # labels are optional
```

For the complete specification format, refer to the [promener documentation](https://github.com/jycamier/promener).

## Next Steps

- Read [ARCHITECTURE.md](./ARCHITECTURE.md) to understand how the operator works
- Check [SERVICE_CONTROLLER.md](./SERVICE_CONTROLLER.md) for Service controller details
- Explore examples in `config/samples/`
- Set up Ingress for external access to documentation
