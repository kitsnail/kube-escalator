# Deployment Configurations

This directory contains deployment configurations for Kube-Escalator.

## Directory Structure

```
deploy/
├── kubernetes/              # Kubernetes manifests (embedded deployment)
│   ├── configmap.yaml      # Application configuration
│   ├── secret.yaml         # Webhook URLs and secrets
│   ├── rbac.yaml           # Service account and permissions
│   ├── deployment.yaml     # Main deployment
│   ├── service.yaml        # ClusterIP service
│   ├── ingress.yaml        # Ingress for external access
│   ├── hpa.yaml            # Horizontal Pod Autoscaler
│   └── kustomization.yaml  # Kustomize configuration
│
└── nginx-standalone/        # Nginx standalone deployment (frontend/backend separation)
    ├── nginx.conf           # Nginx configuration
    ├── Dockerfile.frontend  # Frontend Docker image
    ├── deployment.yaml      # Frontend deployment manifests
    └── README.md            # Detailed guide

```

## Quick Start

### Option 1: Embedded Deployment (Recommended)

Single binary with embedded frontend.

```bash
# Build and deploy
make build-all
make docker-build
kubectl apply -k deploy/kubernetes/

# Access
kubectl port-forward svc/kube-escalator 8080:8080
```

See: [kubernetes/README.md](kubernetes/README.md)

### Option 2: Nginx Standalone

Separate frontend (Nginx) and backend (Go) containers.

```bash
# Build images
docker build -f deploy/nginx-standalone/Dockerfile.frontend -t kube-escalator-frontend:latest .
make docker-build

# Deploy
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/nginx-standalone/deployment.yaml
```

See: [nginx-standalone/README.md](nginx-standalone/README.md)

## Deployment Comparison

| Feature | Embedded | Nginx Standalone |
|---------|----------|------------------|
| **Complexity** | ⭐ Simple | ⭐⭐ Medium |
| **Containers** | 1 | 2 (frontend + backend) |
| **Scaling** | Together | Independent |
| **Caching** | Basic | Advanced |
| **Setup Time** | 5 minutes | 10 minutes |
| **Use Case** | Small-Medium | Medium-Large |

## Configuration Files

### Required Configurations

1. **ConfigMap** (`kubernetes/configmap.yaml`)
   - Routes, receivers, templates
   - Silence and inhibit rules

2. **Secret** (`kubernetes/secret.yaml`)
   - Feishu/WeChat/DingTalk webhook URLs
   - API tokens (future)

3. **Deployment** (`kubernetes/deployment.yaml`)
   - Container image
   - Resource limits
   - Health checks

### Optional Configurations

4. **Ingress** (`kubernetes/ingress.yaml`)
   - External access
   - TLS termination
   - Domain routing

5. **HPA** (`kubernetes/hpa.yaml`)
   - Autoscaling based on CPU/memory
   - Min/max replicas

## Common Operations

### Deploy

```bash
# Using kustomize (recommended)
kubectl apply -k deploy/kubernetes/

# Using individual files
kubectl apply -f deploy/kubernetes/
```

### Update Configuration

```bash
# Edit configmap
kubectl edit configmap kube-escalator-config

# Or update from file
kubectl apply -f deploy/kubernetes/configmap.yaml

# Restart pods to pick up changes
kubectl rollout restart deployment kube-escalator
```

### Update Image

```bash
# Update image tag
kubectl set image deployment/kube-escalator kube-escalator=kube-escalator:v0.2.0

# Or edit kustomization.yaml and reapply
```

### Scale

```bash
# Manual scaling
kubectl scale deployment kube-escalator --replicas=3

# Autoscaling (requires HPA)
kubectl autoscale deployment kube-escalator --cpu-percent=70 --min=2 --max=10
```

### View Logs

```bash
# All pods
kubectl logs -l app=kube-escalator -f

# Specific pod
kubectl logs kube-escalator-xxxxx -f

# Previous logs (after crash)
kubectl logs kube-escalator-xxxxx --previous
```

### Troubleshooting

```bash
# Check status
kubectl get pods -l app=kube-escalator
kubectl describe pod kube-escalator-xxxxx

# Port forward for local access
kubectl port-forward svc/kube-escalator 8080:8080

# Shell into pod
kubectl exec -it kube-escalator-xxxxx -- sh

# Check resources
kubectl top pod -l app=kube-escalator
```

## Environment-Specific Deployments

### Using Kustomize Overlays

```
deploy/kubernetes/
├── base/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── kustomization.yaml
└── overlays/
    ├── development/
    │   ├── kustomization.yaml
    │   └── configmap.yaml
    ├── staging/
    │   ├── kustomization.yaml
    │   └── configmap.yaml
    └── production/
        ├── kustomization.yaml
        ├── configmap.yaml
        └── ingress-tls.yaml
```

Deploy:

```bash
# Development
kubectl apply -k deploy/kubernetes/overlays/development/

# Production
kubectl apply -k deploy/kubernetes/overlays/production/
```

## Security Considerations

### 1. Secrets Management

```bash
# Use external secret management
# - Sealed Secrets
# - External Secrets Operator
# - Vault

# Example with Sealed Secrets
kubeseal --format yaml < secret.yaml > sealed-secret.yaml
kubectl apply -f sealed-secret.yaml
```

### 2. Network Policies

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: kube-escalator-netpol
spec:
  podSelector:
    matchLabels:
      app: kube-escalator
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
```

### 3. RBAC

The deployment includes minimal RBAC permissions. Review and adjust based on your requirements.

### 4. Security Context

Already configured:
- `runAsNonRoot: true`
- `runAsUser: 1000`
- `readOnlyRootFilesystem: true`
- Dropped all capabilities

## Monitoring

### Prometheus Integration

```yaml
apiVersion: v1
kind: Service
metadata:
  name: kube-escalator-metrics
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8080"
    prometheus.io/path: "/metrics"
```

### Grafana Dashboard

Import dashboard ID (to be created):
- Alert processing metrics
- HTTP request latency
- Notification success rate
- System health

## Documentation

- **Quick Start**: [../docs/deployment-quick-start.md](../docs/deployment-quick-start.md)
- **Full Deployment Guide**: [../docs/deployment-guide.md](../docs/deployment-guide.md)
- **Web UI Architecture**: [../docs/web-ui.md](../docs/web-ui.md)
- **Nginx Standalone**: [nginx-standalone/README.md](nginx-standalone/README.md)

## Support

For issues and questions:
- GitHub Issues: https://github.com/yourusername/kube-escalator/issues
- Documentation: [../docs/](../docs/)
