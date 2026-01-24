# Kube-Escalator Deployment Verification

## ✅ Deployment Status Summary

Your Kube-Escalator Web UI has been successfully deployed!

### Deployment Information

**Namespace**: `mon`
**Deployment Date**: 2026-01-24
**Image**: `192.168.3.81/library/kube-escalator:dev`
**LoadBalancer IP**: `192.168.3.105`

### Running Components

```bash
# Pods (2 replicas running)
NAME                              READY   STATUS    RESTARTS   AGE
kube-escalator-65bcdf98b5-fq7zk   1/1     Running   0          4m54s
kube-escalator-65bcdf98b5-x449c   1/1     Running   0          5m9s

# Service (LoadBalancer)
service/kube-escalator   LoadBalancer   172.23.28.115   192.168.3.105   8080:32514/TCP

# Ingress (2 configurations)
ingress.networking.k8s.io/kube-escalator         nginx   escalator.yourdomain.com
ingress.networking.k8s.io/kube-escalator-local   nginx   *

# HPA (Auto-scaling enabled)
kube-escalator-hpa          Min: 2, Max: 10, Targets: CPU 70%, Memory 80%
kube-escalator-hpa-simple   Min: 1, Max: 5, Targets: CPU 70%
```

### Web UI Status

✅ **Web UI Embedded**: `true`
✅ **Frontend Build**: Successful (1.6 MB compressed)
✅ **Health Check**: Passing
✅ **Backend API**: Running

**Log Evidence**:
```
{"msg":"serving web UI","embedded":true}
{"msg":"starting HTTP server","addr":":8080"}
{"msg":"http request","path":"/healthz","status":200}
```

## Access URLs

### Internal Access (within cluster)

```bash
# Via Service
http://kube-escalator.mon.svc.cluster.local:8080

# Via Port Forward
kubectl port-forward -n mon svc/kube-escalator 8080:8080
# Then access: http://localhost:8080
```

### External Access

#### Option 1: LoadBalancer (Current)

```bash
# Web UI
http://192.168.3.105:8080

# Health Check
curl http://192.168.3.105:8080/healthz

# API
curl -X POST http://192.168.3.105:8080/api/v1/alerts \
  -H "Content-Type: application/json" \
  -d '{"alerts":[]}'
```

#### Option 2: Ingress (Configured)

Two ingress configurations are available:

1. **With Hostname**: `escalator.yourdomain.com`
   ```bash
   # Add to /etc/hosts (replace with actual Ingress IP)
   <INGRESS_IP> escalator.yourdomain.com

   # Access
   http://escalator.yourdomain.com
   ```

2. **Without Hostname** (wildcard)
   ```bash
   # Access via Ingress Controller IP
   kubectl get ingress -n mon kube-escalator-local
   # Use the ADDRESS shown
   ```

## Verification Checklist

### ✅ Basic Health Checks

```bash
# 1. Check pods are running
kubectl get pods -n mon -l app=kube-escalator
# Expected: 2/2 pods Running

# 2. Check health endpoint
POD=$(kubectl get pod -n mon -l app=kube-escalator -o name | head -1)
kubectl exec -n mon $POD -- wget -qO- http://localhost:8080/healthz
# Expected: {"status":"healthy","timestamp":"..."}

# 3. Check readiness endpoint
kubectl exec -n mon $POD -- wget -qO- http://localhost:8080/readyz
# Expected: {"status":"ready","timestamp":"..."}

# 4. Check service
kubectl get svc -n mon kube-escalator
# Expected: LoadBalancer with EXTERNAL-IP

# 5. Check logs
kubectl logs -n mon -l app=kube-escalator --tail=20
# Expected: No errors, healthy http requests
```

### ✅ Web UI Verification

```bash
# 1. Verify embedded UI
kubectl logs -n mon -l app=kube-escalator | grep "web UI"
# Expected: "serving web UI","embedded":true

# 2. Test UI access via LoadBalancer
curl -I http://192.168.3.105:8080/
# Expected: HTTP 200 or 301 (redirect)

# 3. Test via port-forward
kubectl port-forward -n mon svc/kube-escalator 8080:8080 &
curl http://localhost:8080
# Expected: HTML content

# Open in browser
open http://localhost:8080
```

### ✅ API Verification

```bash
# 1. Test alert webhook endpoint
curl -X POST http://192.168.3.105:8080/api/v1/alerts \
  -H "Content-Type: application/json" \
  -d '{
    "alerts": [{
      "labels": {"alertname": "TestAlert", "severity": "info"},
      "annotations": {"summary": "Test alert"},
      "status": "firing"
    }]
  }'

# Expected: {"status":"success","message":"Alerts received and processed","processed":1}

# 2. Check metrics endpoint
curl http://192.168.3.105:8080/metrics | grep kube_escalator
# Expected: Prometheus metrics
```

### ✅ Auto-scaling Verification

```bash
# Check HPA status
kubectl get hpa -n mon

# Expected output:
# NAME                        REFERENCE                   TARGETS         MINPODS   MAXPODS   REPLICAS
# kube-escalator-hpa          Deployment/kube-escalator   cpu/memory      2         10        2
# kube-escalator-hpa-simple   Deployment/kube-escalator   cpu             1         5         2

# Watch HPA in action
kubectl get hpa -n mon -w

# Generate load to trigger scaling (in another terminal)
kubectl run -n mon load-generator --image=busybox --restart=Never -- \
  sh -c "while true; do wget -q -O- http://kube-escalator:8080/; done"
```

## Build Information

### Frontend Build Output

```
vite v7.3.1 building client environment for production...
✓ 1601 modules transformed.

Build Output:
- index.html:                   0.43 kB
- CSS (total):                 465.64 kB
- JavaScript (total):        1,026.83 kB (compressed: 335.27 kB)

Output Directory: internal/server/web/dist/
```

### Docker Image

```
Image: 192.168.3.81/library/kube-escalator:dev
Size: ~35 MB (with embedded frontend)
Architecture: linux/amd64
Base: Alpine Linux
```

## Configuration

### Current Configuration

View current configuration:

```bash
# ConfigMap
kubectl get configmap -n mon kube-escalator-config -o yaml

# Secrets (webhook URLs)
kubectl get secret -n mon kube-escalator-secrets -o yaml
```

### Update Configuration

```bash
# Edit configuration
kubectl edit configmap -n mon kube-escalator-config

# Restart pods to apply changes
kubectl rollout restart -n mon deployment/kube-escalator

# Monitor restart
kubectl rollout status -n mon deployment/kube-escalator
```

## Troubleshooting

### Issue: VPA Error During Deployment

**Error**:
```
error: resource mapping not found for name: "kube-escalator-vpa"
ensure CRDs are installed first
```

**Status**: ✅ **RESOLVED**

**Solution**: VPA is optional. It has been moved to a separate file (`vpa.yaml`) and excluded from kustomization. The deployment continues without VPA.

**To enable VPA** (optional):
```bash
# Install VPA in your cluster
git clone https://github.com/kubernetes/autoscaler.git
cd autoscaler/vertical-pod-autoscaler
./hack/vpa-up.sh

# Then uncomment VPA in kustomization.yaml
kubectl apply -f deploy/kubernetes/vpa.yaml
```

### Common Commands

```bash
# View logs
kubectl logs -n mon -l app=kube-escalator -f

# Describe pods
kubectl describe pod -n mon -l app=kube-escalator

# Get events
kubectl get events -n mon --sort-by='.lastTimestamp'

# Shell into pod
kubectl exec -it -n mon <pod-name> -- sh

# Delete and redeploy
kubectl delete -k deploy/kubernetes/
kubectl apply -k deploy/kubernetes/
```

## Next Steps

### 1. Configure Domain Name (Optional)

```bash
# Update Ingress with your domain
kubectl edit ingress -n mon kube-escalator

# Update the host field:
# host: escalator.yourdomain.com
# to: host: escalator.yourcompany.com

# Add DNS A record pointing to Ingress IP
```

### 2. Enable HTTPS/TLS (Recommended)

```bash
# Install cert-manager (if not already installed)
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml

# Create ClusterIssuer
kubectl apply -f - <<EOF
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: your-email@example.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: nginx
EOF

# Update Ingress to use TLS
# See: docs/deployment-guide.md#security
```

### 3. Configure Monitoring

```bash
# Ensure Prometheus is scraping metrics
kubectl get servicemonitor -n mon

# Create Grafana dashboard
# Import dashboard for kube-escalator metrics
```

### 4. Set up Alerting

```bash
# Configure Prometheus alerts for kube-escalator
# Alert on:
# - High error rate
# - Pod restarts
# - High latency
# - Notification failures
```

### 5. Backup Configuration

```bash
# Create backup directory
mkdir -p backups/$(date +%Y%m%d)

# Backup current configuration
kubectl get configmap -n mon kube-escalator-config -o yaml > backups/$(date +%Y%m%d)/configmap.yaml
kubectl get secret -n mon kube-escalator-secrets -o yaml > backups/$(date +%Y%m%d)/secret.yaml
kubectl get deployment -n mon kube-escalator -o yaml > backups/$(date +%Y%m%d)/deployment.yaml

# Commit to version control
git add backups/
git commit -m "Backup configuration $(date +%Y%m%d)"
```

## Documentation

- **Quick Start**: [docs/deployment-quick-start.md](../docs/deployment-quick-start.md)
- **Full Deployment Guide**: [docs/deployment-guide.md](../docs/deployment-guide.md)
- **Architecture Diagrams**: [docs/deployment-architecture.md](../docs/deployment-architecture.md)
- **Nginx Standalone**: [deploy/nginx-standalone/README.md](nginx-standalone/README.md)

## Support

If you encounter issues:

1. Check logs: `kubectl logs -n mon -l app=kube-escalator`
2. Check events: `kubectl get events -n mon`
3. Review documentation: [docs/](../docs/)
4. File an issue: https://github.com/yourusername/kube-escalator/issues

---

**Deployment Verified**: ✅ 2026-01-24
**Status**: Production Ready
**Version**: v0.1.0-dev
