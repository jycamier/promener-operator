# Promener Operator Helm Chart

This Helm chart deploys the Promener Operator, a Kubernetes operator for managing Promener documentation aggregation.

## Prerequisites

- Kubernetes 1.19+
- Helm 3.0+

## Installation

### Install from local chart

```bash
helm install promener-operator ./helm/promener-operator
```

### Install in a specific namespace

```bash
helm install promener-operator ./helm/promener-operator --namespace promener-system --create-namespace
```

### Install with custom values

```bash
helm install promener-operator ./helm/promener-operator -f my-values.yaml
```

## Configuration

The following table lists the configurable parameters of the Promener Operator chart and their default values.

| Parameter | Description | Default |
|-----------|-------------|---------|
| `replicaCount` | Number of operator replicas | `1` |
| `image.repository` | Operator image repository | `ghcr.io/jycamier/promener-operator` |
| `image.pullPolicy` | Image pull policy | `IfNotPresent` |
| `image.tag` | Image tag (defaults to chart appVersion) | `""` |
| `promener.image.repository` | Promener CLI image repository | `ghcr.io/jycamier/promener/promener` |
| `promener.image.tag` | Promener CLI image tag | `latest` |
| `serviceAccount.create` | Create service account | `true` |
| `serviceAccount.name` | Service account name | `""` |
| `resources.limits.cpu` | CPU limit | `500m` |
| `resources.limits.memory` | Memory limit | `128Mi` |
| `resources.requests.cpu` | CPU request | `10m` |
| `resources.requests.memory` | Memory request | `64Mi` |
| `leaderElection.enabled` | Enable leader election | `true` |
| `metrics.enabled` | Enable metrics endpoint | `true` |
| `metrics.secure` | Use HTTPS for metrics | `true` |
| `metrics.port` | Metrics port | `8443` |
| `healthProbe.port` | Health probe port | `8081` |
| `rbac.create` | Create RBAC resources | `true` |

## Usage

After installing the operator, you can create an Audience resource:

```yaml
apiVersion: promener.camier.family/v1alpha1
kind: Audience
metadata:
  name: developer
spec:
  name: developer
  title: "Developer API Documentation"
  watchInterval: "5m"
```

Then annotate your services to include them in the audience:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: my-service
  labels:
    promener.camier.family/enabled: "true"
  annotations:
    promener.camier.family/audience: developer
    promener.camier.family/route: /api/docs
spec:
  # ... service spec
```

## Uninstallation

```bash
helm uninstall promener-operator
```

To also delete the CRDs:

```bash
kubectl delete crd audiences.promener.camier.family
```

## Support

For issues and questions, please visit: https://github.com/jycamier/promener-operator/issues
