# Nginx Standalone Deployment for Kube-Escalator

This directory contains configuration for deploying the Kube-Escalator frontend separately using Nginx.

## Architecture

```
┌─────────────┐       ┌──────────────┐       ┌──────────────────┐
│   Ingress   │──────>│    Nginx     │──────>│  Backend (Go)    │
│             │       │  (Frontend)  │       │   Port: 8080     │
└─────────────┘       └──────────────┘       └──────────────────┘
                       Port: 80
                       Serves: Static files
                       Proxies: /api/* -> backend
```

## Files

- `nginx.conf` - Nginx configuration file
- `Dockerfile.frontend` - Dockerfile for building frontend image
- `deployment.yaml` - Kubernetes deployment manifests

## Building the Frontend Image

```bash
# From project root
cd /path/to/kube-escalator

# Build the frontend Docker image
docker build -f deploy/nginx-standalone/Dockerfile.frontend \
  -t kube-escalator-frontend:latest .

# Or use a custom tag
docker build -f deploy/nginx-standalone/Dockerfile.frontend \
  -t your-registry/kube-escalator-frontend:v0.1.0 .

# Push to registry
docker push your-registry/kube-escalator-frontend:v0.1.0
```

## Deployment

### Option 1: Deploy with kubectl

```bash
# Apply the ConfigMap and Deployment
kubectl apply -f deploy/nginx-standalone/deployment.yaml

# Verify the deployment
kubectl get pods -l app=kube-escalator-frontend
kubectl get svc kube-escalator-frontend

# Check logs
kubectl logs -l app=kube-escalator-frontend -f
```

### Option 2: Deploy with Ingress

```bash
# Deploy frontend + backend + ingress
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/nginx-standalone/deployment.yaml
kubectl apply -f deploy/kubernetes/ingress-nginx.yaml
```

Create `deploy/kubernetes/ingress-nginx.yaml`:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: kube-escalator-nginx
spec:
  ingressClassName: nginx
  rules:
    - host: escalator.yourdomain.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: kube-escalator-frontend
                port:
                  number: 80
```

## Local Development with Nginx

### Using Docker Compose

Create `docker-compose.nginx.yml`:

```yaml
version: '3.8'

services:
  backend:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    volumes:
      - ./examples/config.yaml:/etc/kube-escalator/config.yaml

  frontend:
    build:
      context: .
      dockerfile: deploy/nginx-standalone/Dockerfile.frontend
    ports:
      - "3000:80"
    depends_on:
      - backend
```

Run:

```bash
docker-compose -f docker-compose.nginx.yml up
```

Access at: http://localhost:3000

### Using local Nginx

```bash
# Build frontend
cd web/kube-escalator-ui
npm install
npm run build

# Copy nginx config
sudo cp deploy/nginx-standalone/nginx.conf /etc/nginx/nginx.conf

# Copy built files
sudo cp -r web/kube-escalator-ui/dist/* /usr/share/nginx/html/

# Edit nginx.conf to point to local backend
# Change: server kube-escalator:8080
# To: server localhost:8080

# Reload nginx
sudo nginx -s reload

# Start backend
./bin/kube-escalator --config examples/config.yaml
```

## Configuration

### Backend URL

Update backend URL in `nginx.conf`:

```nginx
upstream kube_escalator_backend {
    # For Kubernetes service
    server kube-escalator:8080;

    # For external backend
    # server backend.example.com:8080;

    # For load balancing multiple backends
    # server kube-escalator-1:8080;
    # server kube-escalator-2:8080;
}
```

### Enable HTTPS

Add SSL configuration to `nginx.conf`:

```nginx
server {
    listen 443 ssl http2;
    server_name escalator.yourdomain.com;

    ssl_certificate /etc/nginx/certs/tls.crt;
    ssl_certificate_key /etc/nginx/certs/tls.key;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # ... rest of configuration
}

# Redirect HTTP to HTTPS
server {
    listen 80;
    server_name escalator.yourdomain.com;
    return 301 https://$server_name$request_uri;
}
```

Update Kubernetes deployment to mount TLS secret:

```yaml
volumes:
  - name: tls-certs
    secret:
      secretName: kube-escalator-tls
volumeMounts:
  - name: tls-certs
    mountPath: /etc/nginx/certs
    readOnly: true
```

## Scaling

### Horizontal Scaling

```bash
# Scale frontend replicas
kubectl scale deployment kube-escalator-frontend --replicas=5

# Or use HPA
kubectl autoscale deployment kube-escalator-frontend \
  --cpu-percent=70 --min=2 --max=10
```

### CDN Integration

For production, consider using CDN:

1. Build frontend: `npm run build`
2. Upload `dist/` to CDN (S3, CloudFront, etc.)
3. Configure Nginx to proxy only `/api/*` requests
4. Serve static assets from CDN

## Troubleshooting

### Check Nginx logs

```bash
kubectl logs -l app=kube-escalator-frontend --tail=100
```

### Test backend connectivity

```bash
# From nginx pod
kubectl exec -it <nginx-pod> -- sh
wget -O- http://kube-escalator:8080/healthz
```

### Verify configuration

```bash
# Test nginx config
kubectl exec -it <nginx-pod> -- nginx -t

# Reload nginx
kubectl exec -it <nginx-pod> -- nginx -s reload
```

### Common issues

1. **502 Bad Gateway**: Backend service not reachable
   - Check backend service name and port
   - Verify backend pods are running

2. **404 on refresh**: SPA routing not configured
   - Ensure `try_files $uri $uri/ /index.html;` is present

3. **CORS errors**: Missing CORS headers
   - Add CORS headers to API responses or nginx config

## Performance Tuning

### Enable caching

```nginx
# Cache static assets
location ~* \.(jpg|jpeg|png|gif|ico|css|js|woff|woff2)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

### Enable HTTP/2

```nginx
listen 443 ssl http2;
```

### Increase worker connections

```nginx
events {
    worker_connections 2048;
}
```

## Comparison with Embedded Deployment

| Feature | Nginx Standalone | Embedded |
|---------|------------------|----------|
| Setup complexity | Higher | Lower |
| Resource usage | More (2 containers) | Less (1 container) |
| Scalability | Better (independent scaling) | Limited |
| Deployment speed | Slower | Faster |
| Cache control | Better | Limited |
| CDN integration | Easier | Harder |

Use Nginx standalone when:
- Need independent frontend scaling
- Want better caching control
- Planning to use CDN
- Have dedicated frontend team

Use embedded when:
- Simplicity is priority
- Single deployment unit preferred
- Small to medium scale
