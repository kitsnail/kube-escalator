# Kube-Escalator Deployment Guide

Complete guide for deploying the Kube-Escalator Web UI.

## Quick Links

- **Quick Start**: [docs/deployment-quick-start.md](docs/deployment-quick-start.md) - Get started in 5 minutes
- **Full Guide**: [docs/deployment-guide.md](docs/deployment-guide.md) - Complete deployment documentation
- **Architecture**: [docs/deployment-architecture.md](docs/deployment-architecture.md) - Visual diagrams and comparisons
- **Nginx Standalone**: [deploy/nginx-standalone/README.md](deploy/nginx-standalone/README.md) - Alternative deployment option

## TL;DR - Fastest Path to Production

```bash
# 1. Build everything
make build-all

# 2. Build Docker image  
make docker-build

# 3. Push to your registry (update with your registry)
docker tag kube-escalator:v0.1.0 your-registry/kube-escalator:v0.1.0
docker push your-registry/kube-escalator:v0.1.0

# 4. Update deployment image
vim deploy/kubernetes/deployment.yaml
# Change: image: 192.168.3.81/library/kube-escalator:dev
# To: image: your-registry/kube-escalator:v0.1.0

# 5. Deploy
kubectl apply -k deploy/kubernetes/

# 6. Access
kubectl port-forward svc/kube-escalator 8080:8080
open http://localhost:8080
```

## What's New

This deployment guide adds support for the Vue.js Web UI:

### New Features

✅ **Multi-stage Docker build** - Optimized production images (~20MB)
✅ **Embedded deployment** - Single binary with UI (recommended)
✅ **Nginx standalone option** - Separate frontend/backend scaling
✅ **Kubernetes manifests** - Ingress, HPA, Network Policies
✅ **Production-ready configs** - Security, monitoring, scaling
✅ **Complete documentation** - Quick start, full guide, architecture diagrams

### New Files

```
├── Dockerfile                          # Multi-stage build (frontend + backend)
├── Makefile                            # Enhanced with build-web, build-all
├── DEPLOYMENT.md                       # This file
│
├── deploy/
│   ├── README.md                       # Deployment overview
│   ├── kubernetes/
│   │   ├── ingress.yaml               # NEW: External access
│   │   ├── hpa.yaml                   # NEW: Autoscaling
│   │   └── kustomization.yaml         # Updated
│   └── nginx-standalone/               # NEW: Alternative deployment
│       ├── nginx.conf
│       ├── Dockerfile.frontend
│       ├── deployment.yaml
│       └── README.md
│
└── docs/
    ├── deployment-quick-start.md       # NEW: 5-minute guide
    ├── deployment-guide.md             # NEW: Complete guide
    └── deployment-architecture.md      # NEW: Visual diagrams
```

## Deployment Options

### Option 1: Embedded (Recommended) ⭐

**Best for**: Small to medium deployments, simplicity

- Single binary with embedded Vue.js UI
- Simplest deployment (one container)
- 5-minute setup time

[→ Quick Start Guide](docs/deployment-quick-start.md)

### Option 2: Nginx Standalone

**Best for**: Large deployments, independent scaling

- Separate Nginx (frontend) and Go (backend) containers
- Better caching and CDN integration
- Independent scaling of frontend/backend

[→ Nginx Standalone Guide](deploy/nginx-standalone/README.md)

### Option 3: CDN + Object Storage

**Best for**: Global distribution, very high traffic

- Frontend served from CDN edge locations
- Backend deployed in Kubernetes
- Best performance for global users

[→ Full Deployment Guide](docs/deployment-guide.md#option-3-cdn--object-storage)

## Architecture

### Current: Embedded Deployment

```
┌──────────┐     ┌─────────┐     ┌────────────────┐
│  User    │────▶│ Ingress │────▶│  Pod (Go)      │
│ Browser  │     │         │     │  ┌──────────┐  │
└──────────┘     └─────────┘     │  │ API      │  │
                                  │  │ +        │  │
                                  │  │ Web UI   │  │
                                  │  └──────────┘  │
                                  │   Port: 8080   │
                                  └────────────────┘
```

See [deployment-architecture.md](docs/deployment-architecture.md) for detailed diagrams.

## Prerequisites

- **Go**: 1.21+
- **Node.js**: 20+
- **Docker**: 20.10+
- **Kubernetes**: 1.20+
- **kubectl**: Configured for your cluster

## Build Commands

```bash
# Build frontend only
make build-web

# Build backend only
make build

# Build both (recommended)
make build-all

# Build Docker image (production)
make docker-build

# Build Docker image (development, faster)
make docker-build-dev

# Clean all artifacts
make clean
```

## Development Workflow

### Local Development

```bash
# Terminal 1: Run backend
go run cmd/server/main.go --config examples/config.yaml

# Terminal 2: Run frontend dev server
cd web/kube-escalator-ui
npm install
npm run dev

# Access at http://localhost:3000
# API calls proxied to http://localhost:8080
```

### Docker Development

```bash
# Build and run with Docker
make docker-build-dev
docker run -p 8080:8080 \
  -v $(pwd)/examples/config.yaml:/etc/kube-escalator/config.yaml \
  kube-escalator:dev

# Access at http://localhost:8080
```

## Production Deployment

### Step 1: Configure

```bash
# Update configuration
vim deploy/kubernetes/configmap.yaml

# Update secrets (webhook URLs)
vim deploy/kubernetes/secret.yaml
```

### Step 2: Build and Push

```bash
# Build production image
make build-all
make docker-build

# Tag and push
docker tag kube-escalator:v0.1.0 your-registry/kube-escalator:v0.1.0
docker push your-registry/kube-escalator:v0.1.0
```

### Step 3: Deploy

```bash
# Update image in deployment
vim deploy/kubernetes/deployment.yaml
# Or use kustomize to set image

# Deploy all resources
kubectl apply -k deploy/kubernetes/

# Or deploy individually
kubectl apply -f deploy/kubernetes/secret.yaml
kubectl apply -f deploy/kubernetes/configmap.yaml
kubectl apply -f deploy/kubernetes/rbac.yaml
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml
kubectl apply -f deploy/kubernetes/ingress.yaml
kubectl apply -f deploy/kubernetes/hpa.yaml
```

### Step 4: Verify

```bash
# Check deployment status
kubectl get pods -l app=kube-escalator
kubectl get svc kube-escalator
kubectl get ingress kube-escalator

# Check logs
kubectl logs -l app=kube-escalator -f

# Test health
kubectl exec -it $(kubectl get pod -l app=kube-escalator -o name | head -1) \
  -- wget -qO- http://localhost:8080/healthz
```

### Step 5: Configure Ingress

```bash
# Update your DNS to point to Ingress IP
kubectl get ingress kube-escalator -o wide

# If using cert-manager for TLS
kubectl get certificate kube-escalator-tls
```

## Configuration

### Required Environment Variables

Set in `deploy/kubernetes/secret.yaml`:

```yaml
FEISHU_WEBHOOK_CRITICAL: "https://..."
FEISHU_WEBHOOK_WARNING: "https://..."
FEISHU_WEBHOOK_DEFAULT: "https://..."
```

### Application Configuration

Edit `deploy/kubernetes/configmap.yaml`:

- Routes: Alert routing rules
- Receivers: Notification channels
- Templates: Message templates
- Silences: Silence rules
- Inhibit rules: Alert suppression

## Monitoring

### Prometheus Metrics

Available at `/metrics`:

- `kube_escalator_alerts_received_total`
- `kube_escalator_alerts_processed_total`
- `kube_escalator_notifications_sent_total`
- `kube_escalator_alert_processing_duration_seconds`

### Health Endpoints

- `/healthz` - Liveness probe
- `/readyz` - Readiness probe

### Logs

```bash
# Stream logs
kubectl logs -l app=kube-escalator -f

# Logs with timestamps
kubectl logs -l app=kube-escalator --timestamps

# Previous container logs (after crash)
kubectl logs -l app=kube-escalator --previous
```

## Troubleshooting

### Common Issues

**Issue**: Frontend not loading (404 errors)

```bash
# Check if frontend is embedded
kubectl exec -it <pod> -- ls -la internal/server/web/dist

# Solution: Rebuild with frontend
make clean build-all docker-build
```

**Issue**: API calls failing

```bash
# Port forward and test
kubectl port-forward svc/kube-escalator 8080:8080
curl http://localhost:8080/api/v1/alerts

# Check backend logs
kubectl logs -l app=kube-escalator --tail=100
```

**Issue**: Pod CrashLoopBackOff

```bash
# Check logs
kubectl logs <pod> --previous

# Check events
kubectl describe pod <pod>

# Common causes:
# - Missing ConfigMap/Secret
# - Invalid config.yaml
# - Insufficient resources
```

See [deployment-guide.md](docs/deployment-guide.md#monitoring-and-troubleshooting) for more troubleshooting tips.

## Scaling

### Manual Scaling

```bash
# Scale to 3 replicas
kubectl scale deployment kube-escalator --replicas=3
```

### Autoscaling (HPA)

```bash
# Apply HPA
kubectl apply -f deploy/kubernetes/hpa.yaml

# Check HPA status
kubectl get hpa kube-escalator-hpa

# Watch autoscaling
kubectl get hpa kube-escalator-hpa -w
```

HPA configuration:
- Min replicas: 2
- Max replicas: 10
- Target CPU: 70%
- Target Memory: 80%

## Security

### Current Security Features

✅ Non-root user (UID 1000)
✅ Read-only root filesystem
✅ Dropped all capabilities
✅ Resource limits configured
✅ Health checks configured

### Recommended Additions

- Enable TLS/HTTPS via Ingress
- Add authentication (OAuth2 Proxy)
- Configure Network Policies
- Use external secret management (Vault, Sealed Secrets)
- Enable audit logging

See [deployment-guide.md](docs/deployment-guide.md#security) for details.

## Backup and Recovery

```bash
# Backup configuration
kubectl get configmap kube-escalator-config -o yaml > backup/config.yaml
kubectl get secret kube-escalator-secrets -o yaml > backup/secrets.yaml

# Restore
kubectl apply -f backup/config.yaml
kubectl apply -f backup/secrets.yaml
kubectl rollout restart deployment kube-escalator
```

## Upgrading

```bash
# Build new version
make build-all
make docker-build
docker tag kube-escalator:v0.1.0 your-registry/kube-escalator:v0.2.0
docker push your-registry/kube-escalator:v0.2.0

# Update deployment
kubectl set image deployment/kube-escalator \
  kube-escalator=your-registry/kube-escalator:v0.2.0

# Or edit and apply
kubectl edit deployment kube-escalator
kubectl apply -k deploy/kubernetes/

# Monitor rollout
kubectl rollout status deployment kube-escalator

# Rollback if needed
kubectl rollout undo deployment kube-escalator
```

## Performance Tuning

### Resource Requests/Limits

Edit `deploy/kubernetes/deployment.yaml`:

```yaml
resources:
  requests:
    cpu: 200m      # Start with this
    memory: 256Mi
  limits:
    cpu: 1000m     # Adjust based on load
    memory: 1Gi
```

### Replica Count

```bash
# For high availability
kubectl scale deployment kube-escalator --replicas=3

# With HPA (recommended)
kubectl apply -f deploy/kubernetes/hpa.yaml
```

### Ingress Optimization

- Enable HTTP/2
- Enable compression (gzip)
- Configure connection pooling
- Add rate limiting

## Next Steps

1. ✅ Deploy basic embedded version
2. ⬜ Configure monitoring (Prometheus + Grafana)
3. ⬜ Set up alerts on system metrics
4. ⬜ Enable HTTPS with cert-manager
5. ⬜ Add authentication (OAuth2 Proxy)
6. ⬜ Configure backup strategy
7. ⬜ Load testing
8. ⬜ Document runbooks for operations team

## Documentation Index

- **[Quick Start](docs/deployment-quick-start.md)** - 5-minute deployment guide
- **[Full Guide](docs/deployment-guide.md)** - Complete deployment documentation
- **[Architecture](docs/deployment-architecture.md)** - Diagrams and comparisons
- **[Nginx Standalone](deploy/nginx-standalone/README.md)** - Alternative deployment
- **[Web UI Design](docs/web-ui.md)** - Frontend architecture and features
- **[Deploy Directory](deploy/README.md)** - Deployment configurations overview

## Support

- **Issues**: https://github.com/yourusername/kube-escalator/issues
- **Documentation**: [docs/](docs/)
- **Examples**: [examples/](examples/)

## Contributing

Contributions welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md).

## License

See [LICENSE](LICENSE).
