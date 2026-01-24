# Kube-Escalator Deployment Architecture Diagrams

## Overview of Deployment Options

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     Kube-Escalator Deployment Options                    │
└─────────────────────────────────────────────────────────────────────────┘

   ┌────────────────┐      ┌────────────────┐      ┌────────────────┐
   │   EMBEDDED     │      │     NGINX      │      │   CDN + OSS    │
   │  (Recommended) │      │   STANDALONE   │      │   (Advanced)   │
   └────────────────┘      └────────────────┘      └────────────────┘
```

## Option 1: Embedded Deployment

```
┌─────────────────────────────────────────────────────────────────┐
│                        User Browser                             │
└────────────────────────────┬────────────────────────────────────┘
                             │ HTTPS
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Ingress Controller                           │
│                    (nginx/traefik)                              │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                   Service: kube-escalator                       │
│                      ClusterIP: 8080                            │
└────────────────────────────┬────────────────────────────────────┘
                             │
        ┌────────────────────┼────────────────────┐
        ▼                    ▼                    ▼
   ┌────────┐          ┌────────┐          ┌────────┐
   │  Pod 1 │          │  Pod 2 │          │  Pod 3 │
   │        │          │        │          │        │
   │ ┌────┐ │          │ ┌────┐ │          │ ┌────┐ │
   │ │ Go │ │          │ │ Go │ │          │ │ Go │ │
   │ │Bin │ │          │ │Bin │ │          │ │Bin │ │
   │ │    │ │          │ │    │ │          │ │    │ │
   │ │API │ │          │ │API │ │          │ │API │ │
   │ │+UI │ │          │ │+UI │ │          │ │+UI │ │
   │ └────┘ │          │ └────┘ │          │ └────┘ │
   │:8080   │          │:8080   │          │:8080   │
   └────────┘          └────────┘          └────────┘

Components:
- Single binary with embedded Vue.js frontend
- Gin HTTP server serves both API and static files
- Scale pods together (HPA based on CPU/memory)

Pros:
✓ Simple deployment (single artifact)
✓ No frontend/backend version mismatch
✓ Fast deployment
✓ Lower resource usage

Cons:
✗ Frontend and backend scale together
✗ Limited caching control
✗ Larger binary size (~20MB vs ~15MB)
```

## Option 2: Nginx Standalone Deployment

```
┌─────────────────────────────────────────────────────────────────┐
│                        User Browser                             │
└────────────────────────────┬────────────────────────────────────┘
                             │ HTTPS
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Ingress Controller                           │
└────────────────────────────┬────────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────────┐
│           Service: kube-escalator-frontend                      │
│                    ClusterIP: 80                                │
└────────────────────────────┬────────────────────────────────────┘
                             │
        ┌────────────────────┼────────────────────┐
        ▼                    ▼                    ▼
   ┌────────┐          ┌────────┐          ┌────────┐
   │Nginx 1 │          │Nginx 2 │          │Nginx 3 │
   │        │          │        │          │        │
   │ Static │          │ Static │          │ Static │
   │ Files  │          │ Files  │          │ Files  │
   │  +     │          │  +     │          │  +     │
   │ Proxy  │          │ Proxy  │          │ Proxy  │
   │  :80   │          │  :80   │          │  :80   │
   └───┬────┘          └───┬────┘          └───┬────┘
       │                   │                   │
       └───────────────────┼───────────────────┘
                           │ /api/* proxy
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│              Service: kube-escalator-backend                    │
│                    ClusterIP: 8080                              │
└────────────────────────────┬────────────────────────────────────┘
                             │
        ┌────────────────────┼────────────────────┐
        ▼                    ▼                    ▼
   ┌────────┐          ┌────────┐          ┌────────┐
   │Backend │          │Backend │          │Backend │
   │  Pod   │          │  Pod   │          │  Pod   │
   │  Go    │          │  Go    │          │  Go    │
   │  API   │          │  API   │          │  API   │
   │ :8080  │          │ :8080  │          │ :8080  │
   └────────┘          └────────┘          └────────┘

Components:
- Frontend: Nginx serves static files + proxies API calls
- Backend: Go API server (no UI embedded)
- Scale frontend and backend independently

Pros:
✓ Independent scaling (frontend vs backend)
✓ Better caching control (Nginx)
✓ CDN-friendly architecture
✓ More flexible load balancing

Cons:
✗ More complex deployment
✗ Two images to manage
✗ Higher resource usage (2 containers per request)
✗ Additional network hop
```

## Option 3: CDN + Object Storage

```
┌─────────────────────────────────────────────────────────────────┐
│                        User Browser                             │
└────────────────┬─────────────────────────────┬──────────────────┘
                 │                             │
                 │ Static Assets               │ API Calls
                 │ (HTML/JS/CSS/Images)        │ (JSON)
                 ▼                             ▼
┌──────────────────────────┐    ┌──────────────────────────────┐
│     CDN (CloudFront/     │    │    Ingress Controller        │
│     Cloudflare/Aliyun)   │    │                              │
└────────────┬─────────────┘    └──────────────┬───────────────┘
             │                                  │
             │ Origin                           │
             ▼                                  ▼
┌──────────────────────────┐    ┌──────────────────────────────┐
│  Object Storage (S3/OSS) │    │  Service: kube-escalator     │
│  - index.html            │    └──────────────┬───────────────┘
│  - /assets/*.js          │                   │
│  - /assets/*.css         │         ┌─────────┼─────────┐
└──────────────────────────┘         ▼         ▼         ▼
                               ┌────────┐ ┌────────┐ ┌────────┐
                               │Backend │ │Backend │ │Backend │
                               │  Pod   │ │  Pod   │ │  Pod   │
                               └────────┘ └────────┘ └────────┘

Components:
- Frontend: Served from CDN (global edge locations)
- Static assets: Stored in S3/OSS/GCS
- Backend: K8s deployment (API only)

Pros:
✓ Global edge caching
✓ Best performance (lowest latency)
✓ Unlimited frontend scaling
✓ Offload static traffic from backend
✓ DDoS protection via CDN

Cons:
✗ Most complex setup
✗ Additional cost (CDN, storage)
✗ CORS configuration required
✗ Cache invalidation complexity
```

## Build Process Comparison

### Embedded Deployment

```
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│   Stage 1   │      │   Stage 2   │      │   Stage 3   │
│   Node.js   │─────▶│     Go      │─────▶│   Alpine    │
└─────────────┘      └─────────────┘      └─────────────┘
│                    │                    │
│ npm install        │ go mod download    │ Copy binary
│ npm build          │ Copy frontend      │ Create user
│                    │ go build           │
│                    │ (embed UI)         │
│                    │                    │
└──▶ dist/           └──▶ kube-escalator  └──▶ Final: ~20MB
```

### Nginx Standalone

```
Frontend:
┌─────────────┐      ┌─────────────┐
│   Node.js   │─────▶│    Nginx    │
└─────────────┘      └─────────────┘
│                    │
│ npm install        │ Copy dist/
│ npm build          │ Copy nginx.conf
│                    │
└──▶ dist/           └──▶ Final: ~15MB

Backend:
┌─────────────┐      ┌─────────────┐
│     Go      │─────▶│   Alpine    │
└─────────────┘      └─────────────┘
│                    │
│ go build           │ Copy binary
│ (no UI embed)      │
│                    │
└──▶ kube-escalator  └──▶ Final: ~15MB
```

## Network Flow Diagrams

### Embedded - Request Flow

```
User ──▶ Ingress ──▶ Service ──▶ Pod (Go Server)
                                  │
                                  ├─▶ /api/* ──▶ API Handler
                                  │
                                  ├─▶ /assets/* ──▶ Embedded Files
                                  │
                                  └─▶ /* ──▶ index.html (SPA)
```

### Nginx Standalone - Request Flow

```
Static Files:
User ──▶ Ingress ──▶ Frontend Service ──▶ Nginx Pod
                                           │
                                           └─▶ Serve from /usr/share/nginx/html

API Calls:
User ──▶ Ingress ──▶ Frontend Service ──▶ Nginx Pod
                                           │
                                           └─▶ Proxy to Backend Service
                                               │
                                               └─▶ Backend Pod (Go)
```

### CDN - Request Flow

```
Static Files:
User ──▶ CDN Edge ──▶ Origin (S3/OSS)
         │
         └─▶ Cache (1 year)

API Calls:
User ──▶ CDN Edge ──▶ Origin (Ingress) ──▶ Service ──▶ Backend Pod
         │                                               │
         └─▶ No cache                                   └─▶ API Handler
```

## Scaling Patterns

### Embedded - Scaling Together

```
Load: Low                  Load: High
┌────┐                    ┌────┐┌────┐┌────┐┌────┐┌────┐
│Pod │                    │Pod ││Pod ││Pod ││Pod ││Pod │
│ 1  │     HPA Scale     │ 1  ││ 2  ││ 3  ││ 4  ││ 5  │
│    │        ───▶       │    ││    ││    ││    ││    │
│API │                    │API ││API ││API ││API ││API │
│+UI │                    │+UI ││+UI ││+UI ││+UI ││+UI │
└────┘                    └────┘└────┘└────┘└────┘└────┘
```

### Nginx Standalone - Independent Scaling

```
┌─────────────────────────────────────┐
│         Frontend (Nginx)            │
│  ┌────┐┌────┐┌────┐┌────┐┌────┐   │  Scale based on:
│  │Nx 1││Nx 2││Nx 3││Nx 4││Nx 5│   │  - Static file requests
│  └────┘└────┘└────┘└────┘└────┘   │  - Connection count
└─────────────────────────────────────┘

┌─────────────────────────────────────┐
│         Backend (Go API)            │
│     ┌────┐┌────┐┌────┐             │  Scale based on:
│     │Go 1││Go 2││Go 3│             │  - API request rate
│     └────┘└────┘└────┘             │  - CPU/Memory
└─────────────────────────────────────┘
```

## Resource Usage Comparison

```
┌──────────────────────────────────────────────────────────┐
│                    Resource Usage                        │
├──────────────────────────────────────────────────────────┤
│                                                          │
│  Embedded (1 Pod):                                       │
│  ┌────────────────────────────────────┐                 │
│  │ CPU:    200m ████████               │                │
│  │ Memory: 256Mi ████████               │                │
│  └────────────────────────────────────┘                 │
│                                                          │
│  Nginx Standalone (2 Pods):                             │
│  Frontend:                                               │
│  ┌────────────────────────────────────┐                 │
│  │ CPU:     50m ██                     │                │
│  │ Memory:  64Mi ███                    │                │
│  └────────────────────────────────────┘                 │
│  Backend:                                                │
│  ┌────────────────────────────────────┐                 │
│  │ CPU:    150m ██████                 │                │
│  │ Memory: 200Mi ███████                │                │
│  └────────────────────────────────────┘                 │
│  Total:                                                  │
│  ┌────────────────────────────────────┐                 │
│  │ CPU:    200m ████████               │                │
│  │ Memory: 264Mi ████████               │                │
│  └────────────────────────────────────┘                 │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

## Decision Tree

```
                    Start Here
                        │
                        ▼
        ┌───────────────────────────┐
        │  Need global low-latency  │
        │     distribution?         │
        └───────────┬───────────────┘
                    │
         ┌──────────┴──────────┐
         │                     │
        Yes                   No
         │                     │
         ▼                     ▼
    ┌────────┐    ┌────────────────────────┐
    │  CDN   │    │  Need independent      │
    │        │    │  frontend/backend      │
    └────────┘    │  scaling?              │
                  └──────┬─────────────────┘
                         │
              ┌──────────┴──────────┐
              │                     │
             Yes                   No
              │                     │
              ▼                     ▼
      ┌───────────┐         ┌─────────────┐
      │   Nginx   │         │   Embedded  │
      │ Standalone│         │ (Recommended)│
      └───────────┘         └─────────────┘
```

## Summary Table

| Metric | Embedded | Nginx Standalone | CDN |
|--------|----------|------------------|-----|
| **Setup Time** | 10 min | 20 min | 60 min |
| **Images** | 1 | 2 | 1 + static hosting |
| **Pods (min)** | 1 | 2 | 1 |
| **Memory** | ~256MB | ~264MB | ~200MB |
| **Latency** | Low | Low | Very Low |
| **Scalability** | Medium | High | Very High |
| **Global Performance** | No | No | Yes |
| **Cost** | Low | Medium | High |
| **Maintenance** | Low | Medium | High |

Choose:
- **Embedded**: Small-medium scale, simplicity priority
- **Nginx Standalone**: Need independent scaling, better caching
- **CDN**: Global users, very high traffic, best performance
