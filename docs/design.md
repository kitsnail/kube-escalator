# 监控告警管理服务 - 项目设计方案

## 一、项目定位与核心目标

### 项目名称建议
**kube-escalator** (Kubernetes Alert Escalator)
- escalator 意为"升级、上报"，契合告警升级和分发的核心功能
- 或考虑：**alert-router**、**k8s-alert-gateway**

### 核心目标
构建一个云原生的全功能告警平台，专注于：
1. **告警接收**：兼容 Prometheus AlertManager Webhook、VictoriaMetrics 告警格式
2. **智能处理**：告警去重、分组、聚合、抑制、静默、升级
3. **多渠道分发**：支持飞书、企业微信、钉钉等 IM 平台
4. **历史管理**：告警事件存储、查询、统计分析
5. **值班管理**：值班表管理、轮值通知、升级策略
6. **灵活扩展**：模板引擎支持消息定制

---

## 二、整体架构设计

### 2.1 架构分层

```
┌─────────────────────────────────────────────────────────┐
│               告警源层 (Alert Sources)                    │
│  Prometheus AlertManager / VictoriaMetrics / Custom      │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/Webhook
┌────────────────────▼────────────────────────────────────┐
│            接入网关层 (Ingress Gateway)                   │
│  - HTTP API Server                                       │
│  - 认证鉴权 (Token/Basic Auth)                           │
│  - 协议适配器 (Prometheus/VM Format Parser)              │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│           核心处理层 (Processing Engine)                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │ 告警去重     │  │ 分组聚合     │  │ 抑制/静默    │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │ 路由引擎     │  │ 模板渲染     │  │ 升级策略     │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│            分发通道层 (Notification Channels)             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────┐ │
│  │  飞书    │  │ 企业微信 │  │  钉钉    │  │  Email  │ │
│  └──────────┘  └──────────┘  └──────────┘  └─────────┘ │
└────────────────────┬────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────────────┐
│            持久化层 (Persistence Layer)                   │
│  - 告警历史 (时序数据库/关系型数据库)                      │
│  - 配置存储 (K8s ConfigMap/Secret)                       │
│  - 状态存储 (内存/Redis - 可选)                          │
└─────────────────────────────────────────────────────────┘
```

### 2.2 核心模块划分

#### 1. **API Gateway Module** (接入层)
- RESTful API Server (告警接收、配置管理、查询接口)
- Webhook Handler (适配不同告警源格式)
- Authentication & Authorization
- Rate Limiting & Metrics

#### 2. **Alert Processing Module** (处理层)
- **Deduplicator**: 基于 fingerprint 的去重
- **Grouper**: 按标签分组、时间窗口聚合
- **Inhibitor**: 告警抑制规则引擎
- **Silencer**: 静默规则管理
- **Router**: 多维度路由匹配 (标签、severity、namespace 等)
- **Escalation**: 分级升级策略 (首次通知 -> N 分钟后升级)

#### 3. **Template Engine Module** (模板层)
- Go Template 引擎
- 预定义模板库 (Markdown/富文本卡片)
- 自定义模板管理

#### 4. **Notification Module** (通知层)
- Channel Abstraction (统一接口)
- 具体实现:
  - Lark/Feishu Sender
  - WeChat Work Sender
  - DingTalk Sender
  - Email/Webhook Sender
- 发送失败日志记录 (metrics + logging)

#### 5. **On-Call Module** (值班层)
- 值班表配置 (用户组、轮值规则)
- 动态路由解析 (根据时间查找当前值班人)
- 值班变更通知

#### 6. **Storage Module** (存储层)
- Alert History (PostgreSQL/MySQL/ClickHouse)
- Configuration (K8s ConfigMap)
- Secrets (K8s Secret - 存储 IM 平台 Token)
- Optional: Redis (状态缓存、分布式锁)

#### 7. **Management API Module** (管理层)
- Configuration CRUD API
- Alert Query API (历史查询、统计)
- Silence Management API
- On-Call Schedule API

---

## 三、技术选型建议

### 3.1 编程语言
**Go** - 云原生首选
- 高性能、并发模型优秀
- K8s 生态标准语言
- 丰富的第三方库

### 3.2 核心框架
- **Web 框架**: Gin / Echo / Fiber (选一个轻量高性能的)
- **配置管理**: Viper (支持多种配置源)
- **日志**: Zap / Logrus
- **Metrics**: Prometheus Client (Grafana 可视化)
- **模板引擎**: Go template (标准库)

### 3.3 数据存储
- **告警历史**: PostgreSQL (初期) / ClickHouse (大规模场景)
- **配置**: K8s ConfigMap/Secret
- **可选缓存**: Redis (用于去重状态、分布式锁)

### 3.4 K8s 部署资源
- **Deployment**: 主服务部署 (支持水平扩展)
- **Service**: ClusterIP/NodePort/Ingress
- **ConfigMap**: 路由规则、模板、通用配置
- **Secret**: IM 平台 API Token、数据库密码
- **PVC**: 可选 (本地 SQLite 场景)

---

## 四、配置管理设计

### 4.1 配置文件结构 (YAML)

#### Phase 1 MVP 配置示例
```yaml
# config.yaml - Phase 1 最小化配置
server:
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

log:
  level: info          # debug, info, warn, error
  format: json         # json, console

# 路由规则 (简化版)
routes:
  - name: critical-prod-alerts
    matchers:
      - key: severity
        operator: "="
        value: critical
      - key: namespace
        operator: "=~"    # 正则匹配
        value: "prod-.*"
    receiver: feishu-ops-critical

  - name: warning-alerts
    matchers:
      - key: severity
        operator: "="
        value: warning
    receiver: feishu-ops-warning

  # 默认路由 (fallback)
  - name: default
    receiver: feishu-ops-default

# 接收器配置
receivers:
  - name: feishu-ops-critical
    type: feishu
    webhook_url: ${FEISHU_WEBHOOK_CRITICAL}    # 从环境变量或 Secret 读取
    template: feishu-critical
    at_all: false
    at_users:
      - "user_id_1"
      - "user_id_2"

  - name: feishu-ops-warning
    type: feishu
    webhook_url: ${FEISHU_WEBHOOK_WARNING}
    template: feishu-default
    at_all: false

  - name: feishu-ops-default
    type: feishu
    webhook_url: ${FEISHU_WEBHOOK_DEFAULT}
    template: feishu-default
    at_all: false

# 消息模板 (Go template)
templates:
  - name: feishu-critical
    content: |
      **🚨 严重告警**

      **告警名称**: {{ .Labels.alertname }}
      **严重级别**: {{ .Labels.severity }}
      **集群**: {{ .Labels.cluster | default "unknown" }}
      **命名空间**: {{ .Labels.namespace }}
      **实例**: {{ .Labels.instance }}

      **描述**: {{ .Annotations.summary }}

      **详情**: {{ .Annotations.description }}

      **开始时间**: {{ .StartsAt.Format "2006-01-02 15:04:05" }}
      **状态**: {{ .Status }}

      [查看 Grafana]({{ .GeneratorURL }})

  - name: feishu-default
    content: |
      **📢 告警通知**

      **告警**: {{ .Labels.alertname }}
      **级别**: {{ .Labels.severity }}
      **描述**: {{ .Annotations.summary }}
      **时间**: {{ .StartsAt.Format "2006-01-02 15:04:05" }}
```

#### Phase 2+ 完整配置示例 (未来扩展)
```yaml
# 全局配置
global:
  resolve_timeout: 5m      # 告警自动解决超时时间

routes:
  - name: critical-alerts
    matchers:
      - severity="critical"
      - namespace=~"prod-.*"
    receivers:
      - feishu-ops-critical
    # Phase 2 增强功能
    group_by: ["alertname", "namespace"]
    group_wait: 30s          # 分组等待时间
    group_interval: 5m       # 分组发送间隔
    repeat_interval: 1h      # 重复发送间隔
    # Phase 3 升级策略
    escalations:
      - level: 1
        after: 5m
        receiver: feishu-manager
      - level: 2
        after: 15m
        receiver: oncall-phone

receivers:
  - name: feishu-ops-critical
    type: feishu
    webhook_url_secret: feishu-webhook-secret    # 从 K8s Secret 读取
    template: feishu-critical-template
    at_users: ["oncall"]  # 特殊关键字，动态解析当前值班人

  - name: wecom-dev
    type: wecom
    webhook_url_secret: wecom-dev-secret
    template: wecom-default

  - name: dingtalk-ops
    type: dingtalk
    access_token_secret: dingtalk-token-secret
    secret_secret: dingtalk-sign-secret    # 钉钉签名密钥
    template: dingtalk-default

# Phase 3: 静默规则
silences:
  - name: maintenance-window
    matchers:
      - alertname="HighCPU"
    start_time: "2024-01-20T00:00:00Z"
    end_time: "2024-01-20T06:00:00Z"
    comment: "Scheduled maintenance"

# Phase 3: 抑制规则
inhibit_rules:
  - source_matchers:
      - alertname="NodeDown"
    target_matchers:
      - alertname=~"PodCrash.*"
    equal: ["node"]    # 当节点宕机时，抑制该节点上的 Pod 告警

# Phase 4: 值班管理
oncall:
  schedules:
    - name: oncall
      timezone: Asia/Shanghai
      shifts:
        - users: ["user1", "user2"]
          start_time: "09:00"
          duration: 12h
          rotation: daily
```

### 4.2 配置热加载
- 监听 ConfigMap 变更事件 (K8s Watch API)
- 配置校验后动态重载 (无需重启)
- 配置错误时保留旧配置 + 记录错误日志

---

## 五、API 接口设计

### 5.1 Phase 1 MVP API 端点

#### 1. 告警接收接口 (Webhook)
```
POST /api/v1/alerts
Content-Type: application/json

# Prometheus AlertManager Webhook 格式
{
  "receiver": "webhook",
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "HighCPU",
        "severity": "critical",
        "instance": "node-1",
        "namespace": "prod-app"
      },
      "annotations": {
        "summary": "CPU usage above 90%",
        "description": "Node node-1 CPU usage is 95%"
      },
      "startsAt": "2024-01-20T10:00:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph?..."
    }
  ],
  "groupLabels": {"alertname": "HighCPU"},
  "commonLabels": {"severity": "critical"},
  "commonAnnotations": {},
  "externalURL": "http://alertmanager:9093"
}

# Response
HTTP 200 OK
{
  "status": "success",
  "message": "Alerts received and processed",
  "processed": 1
}
```

#### 2. 健康检查接口
```
GET /healthz
Response: HTTP 200 OK
{
  "status": "healthy",
  "timestamp": "2024-01-20T10:00:00Z"
}

GET /readyz
Response: HTTP 200 OK (服务就绪)
Response: HTTP 503 Service Unavailable (服务未就绪)
```

#### 3. Metrics 接口
```
GET /metrics
Response: Prometheus Metrics 格式

# 核心指标
kube_escalator_alerts_received_total{} 100
kube_escalator_alerts_sent_total{channel="feishu",status="success"} 95
kube_escalator_alerts_sent_total{channel="feishu",status="failed"} 5
kube_escalator_alert_processing_duration_seconds{quantile="0.5"} 0.05
kube_escalator_alert_processing_duration_seconds{quantile="0.99"} 0.2
```

### 5.2 Phase 2+ 管理 API (未来扩展)

#### 1. 配置管理 API
```
# 获取当前配置
GET /api/v1/config

# 验证配置 (不应用)
POST /api/v1/config/validate

# 重载配置 (Phase 2)
POST /api/v1/config/reload
```

#### 2. 告警历史查询 API (Phase 3)
```
# 查询告警历史
GET /api/v1/alerts/history?start=2024-01-20T00:00:00Z&end=2024-01-21T00:00:00Z&severity=critical

# 获取告警详情
GET /api/v1/alerts/{fingerprint}

# 告警统计
GET /api/v1/alerts/stats?group_by=severity
```

#### 3. 静默管理 API (Phase 3)
```
# 创建静默规则
POST /api/v1/silences

# 查询静默规则
GET /api/v1/silences

# 删除静默规则
DELETE /api/v1/silences/{id}
```

#### 4. 值班管理 API (Phase 4)
```
# 获取当前值班人
GET /api/v1/oncall/current

# 获取值班表
GET /api/v1/oncall/schedule
```

---

## 六、数据模型设计 (概要)

### 6.1 告警数据结构 (Phase 1)
```go
// pkg/types/alert.go

// Alert 单个告警
type Alert struct {
    Status       string            `json:"status"`       // firing/resolved
    Labels       map[string]string `json:"labels"`
    Annotations  map[string]string `json:"annotations"`
    StartsAt     time.Time         `json:"startsAt"`
    EndsAt       time.Time         `json:"endsAt"`
    GeneratorURL string            `json:"generatorURL"`
    Fingerprint  string            `json:"fingerprint"`  // 用于去重 (Phase 2)
}

// AlertMessage Prometheus AlertManager Webhook 消息格式
type AlertMessage struct {
    Receiver          string            `json:"receiver"`
    Status            string            `json:"status"`
    Alerts            []Alert           `json:"alerts"`
    GroupLabels       map[string]string `json:"groupLabels"`
    CommonLabels      map[string]string `json:"commonLabels"`
    CommonAnnotations map[string]string `json:"commonAnnotations"`
    ExternalURL       string            `json:"externalURL"`
}
```

### 6.2 配置数据结构 (Phase 1)
```go
// pkg/types/config.go

// Config 全局配置
type Config struct {
    Server    ServerConfig    `yaml:"server"`
    Log       LogConfig       `yaml:"log"`
    Routes    []Route         `yaml:"routes"`
    Receivers []Receiver      `yaml:"receivers"`
    Templates []Template      `yaml:"templates"`
}

// Route 路由规则
type Route struct {
    Name     string    `yaml:"name"`
    Matchers []Matcher `yaml:"matchers"`
    Receiver string    `yaml:"receiver"`
}

// Matcher 标签匹配器
type Matcher struct {
    Key      string `yaml:"key"`
    Operator string `yaml:"operator"`  // =, !=, =~, !~
    Value    string `yaml:"value"`
}

// Receiver 接收器
type Receiver struct {
    Name       string   `yaml:"name"`
    Type       string   `yaml:"type"`        // feishu, wecom, dingtalk
    WebhookURL string   `yaml:"webhook_url"`
    Template   string   `yaml:"template"`
    AtAll      bool     `yaml:"at_all"`
    AtUsers    []string `yaml:"at_users"`
}

// Template 消息模板
type Template struct {
    Name    string `yaml:"name"`
    Content string `yaml:"content"`
}
```

### 6.3 Phase 2+ 扩展数据结构
```go
// 告警历史存储 (PostgreSQL)
type AlertHistory struct {
    ID           int64
    Fingerprint  string
    Labels       JSONB
    Annotations  JSONB
    Status       string
    StartsAt     time.Time
    EndsAt       time.Time
    ResolvedAt   time.Time
    Receivers    []string
    CreatedAt    time.Time
}

// 分组配置
type Route struct {
    // ... Phase 1 字段
    GroupBy        []string      `yaml:"group_by"`
    GroupWait      time.Duration `yaml:"group_wait"`
    GroupInterval  time.Duration `yaml:"group_interval"`
    RepeatInterval time.Duration `yaml:"repeat_interval"`
    Escalations    []Escalation  `yaml:"escalations"`
}

// 升级策略
type Escalation struct {
    Level    int           `yaml:"level"`
    After    time.Duration `yaml:"after"`
    Receiver string        `yaml:"receiver"`
}
```

---

## 七、K8s 部署配置示例

### 7.1 Deployment
```yaml
# deploy/kubernetes/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: kube-escalator
  namespace: monitoring
  labels:
    app: kube-escalator
spec:
  replicas: 2    # Phase 1 支持多副本 (无状态)
  selector:
    matchLabels:
      app: kube-escalator
  template:
    metadata:
      labels:
        app: kube-escalator
    spec:
      containers:
      - name: kube-escalator
        image: your-registry/kube-escalator:v0.1.0
        ports:
        - name: http
          containerPort: 8080
        - name: metrics
          containerPort: 8080
        env:
        - name: CONFIG_PATH
          value: /etc/kube-escalator/config.yaml
        # 从 Secret 注入飞书 Webhook URL
        - name: FEISHU_WEBHOOK_CRITICAL
          valueFrom:
            secretKeyRef:
              name: kube-escalator-secrets
              key: feishu-webhook-critical
        - name: FEISHU_WEBHOOK_WARNING
          valueFrom:
            secretKeyRef:
              name: kube-escalator-secrets
              key: feishu-webhook-warning
        volumeMounts:
        - name: config
          mountPath: /etc/kube-escalator
          readOnly: true
        livenessProbe:
          httpGet:
            path: /healthz
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /readyz
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            cpu: 100m
            memory: 128Mi
          limits:
            cpu: 500m
            memory: 512Mi
      volumes:
      - name: config
        configMap:
          name: kube-escalator-config
```

### 7.2 Service
```yaml
# deploy/kubernetes/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: kube-escalator
  namespace: monitoring
  labels:
    app: kube-escalator
spec:
  type: ClusterIP
  ports:
  - name: http
    port: 8080
    targetPort: 8080
    protocol: TCP
  selector:
    app: kube-escalator
```

### 7.3 ConfigMap
```yaml
# deploy/kubernetes/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: kube-escalator-config
  namespace: monitoring
data:
  config.yaml: |
    server:
      port: 8080
      read_timeout: 30s
      write_timeout: 30s

    log:
      level: info
      format: json

    routes:
      - name: critical-alerts
        matchers:
          - key: severity
            operator: "="
            value: critical
        receiver: feishu-ops-critical

      - name: default
        receiver: feishu-ops-default

    receivers:
      - name: feishu-ops-critical
        type: feishu
        webhook_url: ${FEISHU_WEBHOOK_CRITICAL}
        template: feishu-critical
        at_all: false

      - name: feishu-ops-default
        type: feishu
        webhook_url: ${FEISHU_WEBHOOK_WARNING}
        template: feishu-default
        at_all: false

    templates:
      - name: feishu-critical
        content: |
          **🚨 严重告警**

          **告警**: {{ .Labels.alertname }}
          **级别**: {{ .Labels.severity }}
          **描述**: {{ .Annotations.summary }}
          **时间**: {{ .StartsAt.Format "2006-01-02 15:04:05" }}

      - name: feishu-default
        content: |
          **📢 告警通知**

          **告警**: {{ .Labels.alertname }}
          **描述**: {{ .Annotations.summary }}
```

### 7.4 Secret
```yaml
# deploy/kubernetes/secret.yaml.example
apiVersion: v1
kind: Secret
metadata:
  name: kube-escalator-secrets
  namespace: monitoring
type: Opaque
stringData:
  feishu-webhook-critical: "https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_WEBHOOK_TOKEN_1"
  feishu-webhook-warning: "https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_WEBHOOK_TOKEN_2"
  feishu-webhook-default: "https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_WEBHOOK_TOKEN_3"
```

### 7.5 ServiceMonitor (可选 - Prometheus Operator)
```yaml
# deploy/kubernetes/servicemonitor.yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: kube-escalator
  namespace: monitoring
spec:
  selector:
    matchLabels:
      app: kube-escalator
  endpoints:
  - port: http
    path: /metrics
    interval: 30s
```

### 7.6 Prometheus AlertManager 配置
```yaml
# examples/prometheus-alertmanager.yaml
# AlertManager 配置示例 - 添加 kube-escalator 作为 receiver
global:
  resolve_timeout: 5m

route:
  group_by: ['alertname', 'cluster', 'service']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 12h
  receiver: 'kube-escalator'

receivers:
- name: 'kube-escalator'
  webhook_configs:
  - url: 'http://kube-escalator.monitoring.svc.cluster.local:8080/api/v1/alerts'
    send_resolved: true
```

---

## 八、实施路线图 (分阶段)

### Phase 1: MVP (最小可行产品) 🎯 **当前阶段**
**目标**: 实现基础告警接收和单通道推送，快速验证核心流程

#### 核心功能
- [ ] **HTTP API Server**
  - Prometheus AlertManager Webhook 接收端点 (`POST /api/v1/alerts`)
  - 健康检查端点 (`/healthz`, `/readyz`)
  - Metrics 端点 (`/metrics`)

- [ ] **基础路由引擎**
  - 标签匹配器 (精确匹配、正则匹配)
  - 单一路由规则评估
  - 默认路由 (fallback)

- [ ] **飞书通知通道** (首选实现)
  - Webhook 机器人发送
  - Markdown 格式消息
  - 基础模板渲染 (Go template)
  - @ 用户功能

- [ ] **配置管理**
  - YAML 配置文件加载
  - K8s ConfigMap 挂载
  - Secret 管理 (飞书 Webhook URL)
  - 配置校验逻辑

- [ ] **可观测性**
  - 结构化日志 (Zap)
  - Prometheus Metrics (接收量、发送成功率、延迟)
  - 发送失败日志记录

#### 技术实现要点
```go
// 核心数据流
Prometheus AlertManager
  -> POST /api/v1/alerts
  -> Parse Alert JSON
  -> Route Matching
  -> Template Rendering
  -> Feishu Webhook Send
  -> Log Result + Metrics
```

#### 项目初始化
- Go Module 初始化 (`go mod init`)
- 标准项目结构搭建
- Dockerfile 编写
- K8s Deployment/Service/ConfigMap YAML
- 基础 Makefile (build, test, docker-build)
- README 快速开始文档

#### 验收标准
1. 能够接收 Prometheus AlertManager 发送的告警
2. 根据标签路由规则匹配到飞书通道
3. 成功发送 Markdown 格式的告警消息到飞书群
4. Metrics 可被 Prometheus 抓取
5. K8s 环境一键部署成功

#### 不包含的功能 (留到后续 Phase)
- ❌ 告警去重/分组
- ❌ 告警抑制/静默
- ❌ 告警历史存储
- ❌ 企业微信/钉钉通道
- ❌ Web UI
- ❌ 高级模板管理

### Phase 2: 多通道与模板
**目标**: 支持多 IM 平台和消息定制
- [ ] 企业微信、钉钉通道
- [ ] 模板引擎集成
- [ ] 告警分组聚合
- [ ] 告警去重逻辑

### Phase 3: 高级特性
**目标**: 智能降噪和管理能力
- [ ] 告警抑制/静默
- [ ] 分级升级策略
- [ ] 告警历史存储 + 查询 API
- [ ] Management UI (Web Dashboard)

### Phase 4: 企业级能力
**目标**: 生产环境全面可用
- [ ] 值班管理系统
- [ ] 告警统计分析
- [ ] 高可用部署 (多副本 + Redis)
- [ ] 完整的单元测试和 E2E 测试
- [ ] Helm Chart 封装

---

## 七、CNCF 项目规范遵循

### 7.1 项目结构 (Standard Go Project Layout)

#### Phase 1 MVP 初始结构
```
kube-escalator/
├── cmd/
│   └── server/
│       └── main.go                 # 程序入口
│
├── internal/                       # 私有代码 (不可导出)
│   ├── config/
│   │   ├── config.go              # 配置结构定义
│   │   └── loader.go              # 配置加载逻辑
│   │
│   ├── server/
│   │   ├── server.go              # HTTP Server
│   │   ├── handler.go             # 请求处理器
│   │   └── middleware.go          # 中间件 (logging, metrics)
│   │
│   ├── router/
│   │   ├── matcher.go             # 标签匹配器
│   │   ├── route.go               # 路由引擎
│   │   └── evaluator.go           # 规则评估
│   │
│   ├── notifier/
│   │   ├── notifier.go            # 通知接口定义
│   │   ├── feishu.go              # 飞书实现
│   │   └── template.go            # 模板渲染
│   │
│   └── metrics/
│       └── metrics.go             # Prometheus Metrics 定义
│
├── pkg/                            # 可导出的库 (Phase 1 暂时较少)
│   └── types/
│       ├── alert.go               # 告警数据结构
│       └── config.go              # 配置数据结构
│
├── deploy/
│   └── kubernetes/
│       ├── deployment.yaml        # K8s Deployment
│       ├── service.yaml           # K8s Service
│       ├── configmap.yaml         # 配置示例
│       └── secret.yaml.example    # Secret 模板
│
├── examples/
│   ├── config.yaml                # 完整配置示例
│   ├── prometheus-alertmanager.yaml  # AlertManager 配置示例
│   └── feishu-template.tmpl       # 飞书消息模板示例
│
├── docs/
│   ├── design.md                  # 设计文档
│   ├── api.md                     # API 文档
│   └── quick-start.md             # 快速开始
│
├── test/
│   └── e2e/                       # E2E 测试 (Phase 2)
│
├── .github/
│   └── workflows/
│       └── ci.yaml                # GitHub Actions CI
│
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
├── README.md
├── LICENSE                         # Apache 2.0
├── CONTRIBUTING.md
└── .gitignore
```

#### Phase 2+ 扩展结构 (未来规划)
```
├── pkg/
│   ├── storage/                   # 存储抽象
│   │   ├── interface.go
│   │   └── postgres/
│   └── oncall/                    # 值班管理
│
├── internal/
│   ├── notifier/
│   │   ├── wecom.go              # 企业微信
│   │   └── dingtalk.go           # 钉钉
│   │
│   ├── processor/                 # 告警处理
│   │   ├── deduplicator.go       # 去重
│   │   ├── grouper.go            # 分组
│   │   └── silencer.go           # 静默
│   │
│   └── api/                       # 管理 API
│       ├── alert_query.go
│       └── silence_mgmt.go
│
├── web/                           # Web UI (Phase 2)
│   ├── src/
│   ├── public/
│   └── package.json
│
└── deploy/
    └── helm/                      # Helm Chart (Phase 4)
        └── kube-escalator/
```

### 7.2 必备文件
- **README.md**: 项目介绍、快速开始
- **CONTRIBUTING.md**: 贡献指南
- **CODE_OF_CONDUCT.md**: 行为准则
- **LICENSE**: Apache 2.0 / MIT
- **SECURITY.md**: 安全政策
- **CHANGELOG.md**: 版本变更记录

### 7.3 CI/CD
- GitHub Actions: 自动化测试、构建、发布
- 容器镜像扫描 (Trivy)
- 代码质量检查 (golangci-lint)
- 自动化发布 (GoReleaser)

### 7.4 可观测性
- 暴露 Prometheus Metrics (请求量、延迟、错误率)
- 结构化日志 (JSON 格式)
- 健康检查端点 (/healthz, /readyz)
- OpenTelemetry 集成 (可选)

---

## 八、关键设计决策记录

### 8.1 为什么不用 Operator？
- **复杂度**: Operator 需要 CRD + Controller，增加学习成本和维护负担
- **需求匹配**: ConfigMap 已足够满足配置管理需求
- **灵活性**: 传统应用模式更易于非 K8s 环境部署

### 8.2 为什么选择尽力而为的推送策略？
- **简化架构**: 避免引入消息队列中间件
- **Alertmanager 重试**: Prometheus Alertmanager 本身会重试失败的 Webhook
- **可观测性**: 通过 Metrics 和日志记录失败情况，运维可介入

### 8.3 数据库选择考虑
- **初期**: PostgreSQL (通用、成熟、K8s 内易部署)
- **大规模**: ClickHouse (列式存储、适合时序数据查询分析)
- **可选**: 完全无状态模式 (不持久化历史，仅内存去重)

---

## 九、关键决策确认 ✅

1. **项目名称**: **kube-escalator** ✅
2. **管理界面**: API + Web UI (Phase 2 引入简单的管理界面) ✅
3. **多租户支持**: 不需要 namespace 隔离，统一配置管理 ✅
4. **实施策略**: 从 Phase 1 MVP 开始，逐步迭代 ✅

### 待讨论细节
1. **认证方式**: Token / Basic Auth / K8s ServiceAccount Token？
2. **国际化**: 告警消息是否需要多语言支持？
3. **Web UI 技术栈**: Vue3 / React / 纯静态页面？

---

## 十、参考项目

- **Prometheus Alertmanager**: 告警分组、抑制、路由设计
- **Karma**: Alertmanager UI
- **alertmanager-webhook-receiver**: 第三方通知集成
- **n9e (夜莺监控)**: 国内成熟的告警系统
- **FlashDuty**: 商业化告警聚合平台
