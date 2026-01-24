# Kube-Escalator Web UI Deployment - Quick Start

## TL;DR - Fastest Deployment

### Embedded Deployment (Recommended)

```bash
# 1. Build everything
make build-all

# 2. Build Docker image
make docker-build

# 3. Deploy to Kubernetes
kubectl apply -k deploy/kubernetes/

# 4. Access the UI
kubectl port-forward svc/kube-escalator 8080:8080
open http://localhost:8080
```

## Directory Structure

```
kube-escalator/
├── Makefile                         # Build commands
├── Dockerfile                       # Production multi-stage build
├── Dockerfile-dev                   # Development build
│
├── web/kube-escalator-ui/          # Frontend source
│   ├── src/
│   ├── vite.config.ts              # Build config (output to internal/server/web/dist)
│   └── package.json
│
├── internal/server/
│   ├── server.go                   # HTTP server with embedded UI
│   └── web/
│       ├── embed.go                # Embeds dist/ into binary
│       └── dist/                   # Built frontend (gitignored)
│
├── deploy/
│   ├── kubernetes/                 # K8s manifests
│   │   ├── deployment.yaml
│   │   ├── service.yaml
│   │   ├── ingress.yaml           # NEW: Ingress config
│   │   ├── hpa.yaml               # NEW: Autoscaling
│   │   └── kustomization.yaml     # Kustomize config
│   │
│   └── nginx-standalone/           # NEW: Standalone Nginx deployment
│       ├── nginx.conf
│       ├── Dockerfile.frontend
│       ├── deployment.yaml
│       └── README.md
│
└── docs/
    ├── deployment-guide.md         # NEW: Complete guide
    └── web-ui.md                   # UI architecture design
```

## Available Make Targets

```bash
make build              # Build backend only
make build-web          # Build frontend only
make build-all          # Build both (recommended)
make clean              # Clean artifacts (bin/ and web/dist/)

make docker-build       # Build production image (multi-stage)
make docker-build-dev   # Build dev image (faster, pre-built binary)

make test               # Run tests
make run                # Build and run locally
make help               # Show all targets
```

## Quick Commands

### Local Development

```bash
# Terminal 1: Run backend
make run

# Terminal 2: Run frontend dev server
cd web/kube-escalator-ui
npm run dev

# Access at http://localhost:3000
# API proxied to http://localhost:8080
```

### Docker Build

```bash
# Production build (recommended)
make docker-build
# Creates: kube-escalator:v0.1.0 and kube-escalator:latest

# Development build (faster, binary built on host)
make docker-build-dev
# Creates: kube-escalator:dev
```

### Kubernetes Deployment

```bash
# Option 1: Using kustomize (recommended)
kubectl apply -k deploy/kubernetes/

# Option 2: Individual files
kubectl apply -f deploy/kubernetes/

# Option 3: With Helm (future)
helm install kube-escalator ./charts/kube-escalator
```

### Verification

```bash
# Check deployment
kubectl get pods -l app=kube-escalator
kubectl get svc kube-escalator
kubectl get ingress kube-escalator

# Check logs
kubectl logs -l app=kube-escalator -f

# Port forward
kubectl port-forward svc/kube-escalator 8080:8080

# Test health
curl http://localhost:8080/healthz
```

## Deployment Options Comparison

| Feature | Embedded | Nginx Standalone | CDN |
|---------|----------|------------------|-----|
| **Complexity** | ⭐ Simple | ⭐⭐ Medium | ⭐⭐⭐ Complex |
| **Build Time** | 5-10 min | 8-15 min | 3-5 min |
| **Image Size** | ~20MB | Frontend: ~15MB<br>Backend: ~15MB | N/A |
| **Containers** | 1 | 2 | 1 (backend only) |
| **Scaling** | Together | Independent | Frontend: ∞<br>Backend: As needed |
| **Setup Steps** | 3 | 5 | 7+ |

## Configuration Files

### Vite Config (`web/kube-escalator-ui/vite.config.ts`)

```typescript
export default defineConfig({
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',  // Backend API
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: '../../internal/server/web/dist',  // Output location
    emptyOutDir: true,
  },
})
```

### Dockerfile (Multi-stage)

```dockerfile
# Stage 1: Build frontend (Node 20)
FROM node:20-alpine AS frontend-builder
COPY web/kube-escalator-ui/ /frontend
RUN npm ci && npm run build-only

# Stage 2: Build backend (Go 1.21)
FROM golang:1.21-alpine AS backend-builder
COPY --from=frontend-builder /frontend/dist ./internal/server/web/dist
RUN go build -o kube-escalator ./cmd/server

# Stage 3: Runtime (Alpine)
FROM alpine:latest
COPY --from=backend-builder /build/kube-escalator .
ENTRYPOINT ["/app/kube-escalator"]
```

### Ingress Config

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: kube-escalator
spec:
  rules:
    - host: escalator.yourdomain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: kube-escalator
                port:
                  number: 8080
```

## Troubleshooting

### Issue: Frontend not loading (404 errors)

```bash
# Check if frontend is embedded
kubectl exec -it <pod> -- ls -la internal/server/web/dist

# Rebuild with frontend
make clean build-all
```

### Issue: API calls failing (CORS errors)

```bash
# Check backend is accessible
kubectl port-forward svc/kube-escalator 8080:8080
curl http://localhost:8080/api/v1/alerts

# Check CORS settings in server.go
```

### Issue: Build fails

```bash
# Check Node.js version
node --version  # Should be 20+

# Clean and rebuild
make clean
rm -rf web/kube-escalator-ui/node_modules
make build-all
```

### Issue: Pod CrashLoopBackOff

```bash
# Check logs
kubectl logs <pod> --previous

# Common causes:
# - Missing ConfigMap: kubectl get configmap kube-escalator-config
# - Missing Secret: kubectl get secret kube-escalator-secrets
# - Invalid config: kubectl describe configmap kube-escalator-config
```

## URLs and Endpoints

```
# Development
Frontend:  http://localhost:3000
Backend:   http://localhost:8080

# Production (Kubernetes)
Service:   http://kube-escalator:8080
Ingress:   https://escalator.yourdomain.com

# Health Checks
/healthz   - Liveness probe
/readyz    - Readiness probe
/metrics   - Prometheus metrics

# API
/api/v1/alerts     - Webhook receiver
/api/v1/config     - Configuration API (future)
```

## Next Steps

1. **Basic Setup**: Follow this quick start guide
2. **Production**: Read [docs/deployment-guide.md](deployment-guide.md)
3. **Nginx Standalone**: See [deploy/nginx-standalone/README.md](../deploy/nginx-standalone/README.md)
4. **Monitoring**: Set up Prometheus + Grafana
5. **Security**: Enable TLS, authentication, network policies
6. **Scaling**: Configure HPA based on traffic

## Resources

- **Architecture**: [docs/web-ui.md](web-ui.md)
- **Full Deployment Guide**: [docs/deployment-guide.md](deployment-guide.md)
- **Nginx Standalone**: [deploy/nginx-standalone/README.md](../deploy/nginx-standalone/README.md)
- **Kubernetes Manifests**: [deploy/kubernetes/](../deploy/kubernetes/)
- **Frontend Source**: [web/kube-escalator-ui/](../web/kube-escalator-ui/)

## Support

- GitHub Issues: https://github.com/yourusername/kube-escalator/issues
- Documentation: [docs/](.)
