# Kube-Escalator Web UI Deployment Guide

Complete deployment guide for the Kube-Escalator Web UI with multiple deployment options.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Deployment Options](#deployment-options)
- [Option 1: Embedded Deployment (Recommended)](#option-1-embedded-deployment-recommended)
- [Option 2: Nginx Standalone Deployment](#option-2-nginx-standalone-deployment)
- [Option 3: CDN + Object Storage](#option-3-cdn--object-storage)
- [Production Considerations](#production-considerations)
- [Monitoring and Troubleshooting](#monitoring-and-troubleshooting)

## Architecture Overview

### Embedded Architecture (Single Binary)

```
┌──────────────────────────────────┐
│     Kube-Escalator Pod           │
│  ┌────────────────────────────┐  │
│  │    Go Binary (Port 8080)   │  │
│  │  ┌──────────┐  ┌─────────┐ │  │
│  │  │   API    │  │ Web UI  │ │  │
│  │  │ Handler  │  │ (embed) │ │  │
│  │  └──────────┘  └─────────┘ │  │
│  └────────────────────────────┘  │
└──────────────────────────────────┘
```

### Nginx Standalone Architecture

```
┌─────────────┐    ┌──────────────┐    ┌────────────────┐
│   Ingress   │───>│    Nginx     │───>│  Backend Pod   │
│             │    │  (Frontend)  │    │   (Go API)     │
└─────────────┘    │  Port 80     │    │   Port 8080    │
                   │  - Static    │    └────────────────┘
                   │  - Proxy API │
                   └──────────────┘
```

## Deployment Options

| Option | Complexity | Performance | Scalability | Use Case |
|--------|-----------|-------------|-------------|----------|
| Embedded | ⭐ Low | ⭐⭐⭐ Good | ⭐⭐ Limited | Small-Medium, Simplicity |
| Nginx | ⭐⭐ Medium | ⭐⭐⭐⭐ Better | ⭐⭐⭐⭐ Good | Medium-Large, Independent scaling |
| CDN | ⭐⭐⭐ High | ⭐⭐⭐⭐⭐ Best | ⭐⭐⭐⭐⭐ Excellent | Global, High traffic |

## Option 1: Embedded Deployment (Recommended)

### Overview

The Web UI is built and embedded into the Go binary using `go:embed`. This creates a single deployment artifact.

### Prerequisites

- Go 1.21+
- Node.js 20+
- Docker (for containerized deployment)
- Kubernetes cluster (for K8s deployment)

### Step 1: Build the Application

```bash
# Clone the repository
git clone https://github.com/yourusername/kube-escalator.git
cd kube-escalator

# Build everything (Web UI + Backend)
make build-all

# This will:
# 1. Install npm dependencies
# 2. Build the Vue.js frontend -> internal/server/web/dist/
# 3. Build the Go binary with embedded frontend -> bin/kube-escalator
```

### Step 2: Build Docker Image

```bash
# Build production image (multi-stage build)
make docker-build

# Or manually
docker build -t kube-escalator:v0.1.0 -f Dockerfile .

# Tag and push to your registry
docker tag kube-escalator:v0.1.0 your-registry/kube-escalator:v0.1.0
docker push your-registry/kube-escalator:v0.1.0
```

The production Dockerfile:
- Stage 1: Builds frontend with Node.js
- Stage 2: Builds backend with Go and embeds frontend
- Stage 3: Creates minimal runtime image (~20MB)

### Step 3: Deploy to Kubernetes

#### Basic Deployment

```bash
# Update the image in deployment.yaml
# image: your-registry/kube-escalator:v0.1.0

# Create namespace (optional)
kubectl create namespace kube-escalator

# Deploy
kubectl apply -f deploy/kubernetes/secret.yaml
kubectl apply -f deploy/kubernetes/configmap.yaml
kubectl apply -f deploy/kubernetes/rbac.yaml
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml

# Verify
kubectl get pods -n default -l app=kube-escalator
kubectl logs -n default -l app=kube-escalator -f
```

#### With Ingress

```bash
# Deploy with Ingress for external access
kubectl apply -f deploy/kubernetes/ingress.yaml

# Update your DNS to point to the Ingress IP
# Get Ingress IP
kubectl get ingress kube-escalator

# Access the UI
# https://escalator.yourdomain.com
```

#### With Kustomize

```bash
# Use kustomize for environment-specific configs
kubectl apply -k deploy/kubernetes/

# Or with custom overlays
# Create overlays/production/kustomization.yaml
kubectl apply -k deploy/kubernetes/overlays/production/
```

### Step 4: Verify Deployment

```bash
# Check pod status
kubectl get pods -l app=kube-escalator

# Check logs
kubectl logs -l app=kube-escalator --tail=50

# Port forward for local access
kubectl port-forward svc/kube-escalator 8080:8080

# Access the UI
open http://localhost:8080
```

### Step 5: Configure Autoscaling (Optional)

```bash
# Deploy HPA
kubectl apply -f deploy/kubernetes/hpa.yaml

# Verify HPA
kubectl get hpa kube-escalator-hpa

# Watch autoscaling
kubectl get hpa kube-escalator-hpa -w
```

## Option 2: Nginx Standalone Deployment

### Overview

Deploy frontend and backend as separate services for better scalability and caching.

### Step 1: Build Frontend Image

```bash
# Build frontend Docker image
docker build -f deploy/nginx-standalone/Dockerfile.frontend \
  -t kube-escalator-frontend:v0.1.0 .

# Push to registry
docker tag kube-escalator-frontend:v0.1.0 your-registry/kube-escalator-frontend:v0.1.0
docker push your-registry/kube-escalator-frontend:v0.1.0
```

### Step 2: Build Backend Image

```bash
# Build backend only (no frontend embedding needed)
docker build -t kube-escalator-backend:v0.1.0 -f Dockerfile .
docker push your-registry/kube-escalator-backend:v0.1.0
```

### Step 3: Deploy to Kubernetes

```bash
# Deploy backend
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml

# Deploy frontend with Nginx
kubectl apply -f deploy/nginx-standalone/deployment.yaml

# Create Ingress pointing to frontend service
kubectl apply -f deploy/kubernetes/ingress.yaml
# Update to use service: kube-escalator-frontend instead of kube-escalator
```

### Step 4: Update Nginx Configuration

Edit `deploy/nginx-standalone/deployment.yaml` ConfigMap to adjust:

```yaml
upstream backend {
    # Point to your backend service
    server kube-escalator.default.svc.cluster.local:8080;

    # Or multiple backends for load balancing
    # server kube-escalator-1:8080;
    # server kube-escalator-2:8080;
}
```

### Scaling

```bash
# Scale frontend independently
kubectl scale deployment kube-escalator-frontend --replicas=5

# Scale backend independently
kubectl scale deployment kube-escalator --replicas=3
```

See [Nginx Standalone README](deploy/nginx-standalone/README.md) for detailed configuration.

## Option 3: CDN + Object Storage

### Overview

For global, high-traffic deployments, serve static assets from CDN.

### Step 1: Build Frontend

```bash
cd web/kube-escalator-ui
npm install
npm run build
# Output: dist/
```

### Step 2: Upload to Object Storage

#### AWS S3 + CloudFront

```bash
# Install AWS CLI
aws configure

# Create S3 bucket
aws s3 mb s3://kube-escalator-ui

# Enable static website hosting
aws s3 website s3://kube-escalator-ui \
  --index-document index.html \
  --error-document index.html

# Upload files
cd dist/
aws s3 sync . s3://kube-escalator-ui/ --delete

# Set cache headers
aws s3 cp s3://kube-escalator-ui/ s3://kube-escalator-ui/ \
  --recursive \
  --metadata-directive REPLACE \
  --cache-control "public, max-age=31536000" \
  --exclude "index.html"

aws s3 cp s3://kube-escalator-ui/index.html s3://kube-escalator-ui/index.html \
  --metadata-directive REPLACE \
  --cache-control "no-cache"

# Create CloudFront distribution
# Point to S3 bucket as origin
```

#### Aliyun OSS + CDN

```bash
# Install ossutil
wget http://gosspublic.alicdn.com/ossutil/1.7.15/ossutil64
chmod +x ossutil64

# Configure
./ossutil64 config

# Upload
cd dist/
./ossutil64 cp -r . oss://your-bucket/kube-escalator/ --update

# Configure CDN in Aliyun console
```

### Step 3: Update Frontend API Base URL

Update `web/kube-escalator-ui/src/api/client.ts`:

```typescript
const baseURL = import.meta.env.VITE_API_BASE_URL || 'https://api.escalator.yourdomain.com'

export const apiClient = axios.create({
  baseURL,
  timeout: 30000,
})
```

Build with environment variable:

```bash
VITE_API_BASE_URL=https://api.escalator.yourdomain.com npm run build
```

### Step 4: Deploy Backend with CORS

Update backend to allow CDN origin:

```go
// Add CORS middleware
router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"https://cdn.yourdomain.com"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: true,
}))
```

## Production Considerations

### Security

#### 1. HTTPS/TLS

```yaml
# Use cert-manager for automatic certificates
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: kube-escalator-tls
spec:
  secretName: kube-escalator-tls
  issuerRef:
    name: letsencrypt-prod
    kind: ClusterIssuer
  dnsNames:
    - escalator.yourdomain.com
```

#### 2. Network Policies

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
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              name: ingress-nginx
      ports:
        - protocol: TCP
          port: 8080
```

#### 3. Authentication (Future)

Add authentication to protect the UI:

```yaml
# Use OAuth2 Proxy
apiVersion: apps/v1
kind: Deployment
metadata:
  name: oauth2-proxy
spec:
  template:
    spec:
      containers:
        - name: oauth2-proxy
          image: quay.io/oauth2-proxy/oauth2-proxy:latest
          args:
            - --provider=github
            - --email-domain=*
            - --upstream=http://kube-escalator:8080
            - --http-address=0.0.0.0:4180
```

### High Availability

#### 1. Multiple Replicas

```yaml
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
```

#### 2. Pod Disruption Budget

```yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: kube-escalator-pdb
spec:
  minAvailable: 2
  selector:
    matchLabels:
      app: kube-escalator
```

#### 3. Affinity Rules

```yaml
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
      - weight: 100
        podAffinityTerm:
          labelSelector:
            matchLabels:
              app: kube-escalator
          topologyKey: kubernetes.io/hostname
```

### Resource Limits

```yaml
resources:
  requests:
    cpu: 200m
    memory: 256Mi
  limits:
    cpu: 1000m
    memory: 1Gi
```

### Monitoring

#### 1. Prometheus Metrics

```yaml
apiVersion: v1
kind: Service
metadata:
  name: kube-escalator-metrics
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8080"
    prometheus.io/path: "/metrics"
spec:
  ports:
    - name: metrics
      port: 8080
  selector:
    app: kube-escalator
```

#### 2. Grafana Dashboard

Import dashboard for visualizing metrics:
- Alert processing rate
- HTTP request latency
- Active alerts count
- Notification success rate

### Backup and Disaster Recovery

```bash
# Backup configuration
kubectl get configmap kube-escalator-config -o yaml > backup/config.yaml
kubectl get secret kube-escalator-secrets -o yaml > backup/secrets.yaml

# Backup with Velero
velero backup create kube-escalator-backup \
  --include-namespaces default \
  --selector app=kube-escalator
```

## Monitoring and Troubleshooting

### Health Checks

```bash
# Check health endpoints
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz

# In Kubernetes
kubectl exec -it <pod> -- wget -qO- http://localhost:8080/healthz
```

### Logs

```bash
# View logs
kubectl logs -l app=kube-escalator --tail=100 -f

# View previous logs (after crash)
kubectl logs -l app=kube-escalator --previous

# Logs with timestamps
kubectl logs -l app=kube-escalator --timestamps=true
```

### Common Issues

#### 1. Frontend not loading

**Symptom**: 404 on static assets

**Solution**:
```bash
# Check if dist files are embedded
kubectl exec -it <pod> -- ls -la /app

# Verify build included frontend
docker run --rm kube-escalator:latest ls -la internal/server/web/dist
```

#### 2. API calls failing

**Symptom**: Network errors in browser console

**Solution**:
```bash
# Check backend is accessible
kubectl port-forward svc/kube-escalator 8080:8080
curl http://localhost:8080/healthz

# Check CORS headers
curl -H "Origin: http://localhost:3000" -v http://localhost:8080/api/v1/alerts
```

#### 3. Pod CrashLoopBackOff

**Solution**:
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

#### 4. Performance issues

**Solution**:
```bash
# Check resource usage
kubectl top pod -l app=kube-escalator

# Check metrics
curl http://localhost:8080/metrics

# Enable profiling
go tool pprof http://localhost:8080/debug/pprof/heap
```

### Debugging

```bash
# Shell into pod
kubectl exec -it <pod> -- sh

# Check running processes
ps aux

# Check network connectivity
wget http://kube-escalator:8080/healthz

# Check file permissions
ls -la /app
ls -la /etc/kube-escalator
```

## Performance Optimization

### Frontend Optimization

1. **Code splitting**: Already enabled in Vite
2. **Lazy loading**: Use route-level code splitting
3. **Image optimization**: Compress assets before build
4. **CDN**: Use CDN for static assets in production

### Backend Optimization

1. **HTTP/2**: Enable in Ingress controller
2. **Compression**: Enable gzip in nginx/ingress
3. **Caching**: Add cache headers for static assets
4. **Keep-alive**: Enable HTTP keep-alive

## Next Steps

1. ✅ Deploy basic embedded version
2. ⬜ Configure monitoring and alerting
3. ⬜ Set up authentication
4. ⬜ Implement backup strategy
5. ⬜ Load testing
6. ⬜ Disaster recovery plan
7. ⬜ Documentation for operations team

## Support

For issues and questions:
- GitHub Issues: https://github.com/yourusername/kube-escalator/issues
- Documentation: [docs/](../docs/)
- Web UI Design: [docs/web-ui.md](../docs/web-ui.md)
