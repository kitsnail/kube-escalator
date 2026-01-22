# kube-escalator

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/kitsnail/kube-escalator)](https://goreportcard.com/report/github.com/kitsnail/kube-escalator)

**kube-escalator** 是一个云原生的告警聚合与分发网关，专注于接收来自 Prometheus/VictoriaMetrics 的告警，经过智能处理后路由到多种 IM 平台（飞书、企业微信、钉钉等）。

## 核心特性

- 🎯 **多源接入**: 兼容 Prometheus AlertManager、VictoriaMetrics Webhook 格式
- 🔀 **智能路由**: 基于标签的灵活路由规则，支持正则匹配
- 📢 **多渠道通知**: 支持飞书、企业微信、钉钉等主流 IM 平台
- 🎨 **模板引擎**: Go template 支持灵活的消息格式定制
- 📊 **可观测性**: 内置 Prometheus Metrics，完整的日志记录
- ☸️ **云原生**: 基于 K8s ConfigMap/Secret 的配置管理，支持水平扩展
- 🚀 **高性能**: Go 语言开发，低延迟、高并发

## 快速开始

### 前置要求

- Kubernetes 1.19+
- Prometheus AlertManager (可选)
- 飞书/企业微信/钉钉机器人 Webhook URL

### 安装

```bash
# 1. 创建命名空间
kubectl create namespace monitoring

# 2. 创建 Secret (配置你的 Webhook URL)
kubectl create secret generic kube-escalator-secrets \
  --from-literal=feishu-webhook-critical='https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_TOKEN' \
  -n monitoring

# 3. 应用配置和部署
kubectl apply -f deploy/kubernetes/configmap.yaml
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml

# 4. 验证部署
kubectl get pods -n monitoring -l app=kube-escalator
kubectl logs -n monitoring -l app=kube-escalator
```

### 配置 Prometheus AlertManager

在 AlertManager 配置中添加 webhook receiver：

```yaml
receivers:
- name: 'kube-escalator'
  webhook_configs:
  - url: 'http://kube-escalator.monitoring.svc.cluster.local:8080/api/v1/alerts'
    send_resolved: true
```

## 配置示例

```yaml
# 路由规则
routes:
  - name: critical-alerts
    matchers:
      - key: severity
        operator: "="
        value: critical
    receiver: feishu-ops-critical

# 接收器
receivers:
  - name: feishu-ops-critical
    type: feishu
    webhook_url: ${FEISHU_WEBHOOK_CRITICAL}
    template: feishu-critical
    at_all: false

# 消息模板
templates:
  - name: feishu-critical
    content: |
      **🚨 严重告警**

      **告警名称**: {{ .Labels.alertname }}
      **严重级别**: {{ .Labels.severity }}
      **描述**: {{ .Annotations.summary }}
      **时间**: {{ .StartsAt.Format "2006-01-02 15:04:05" }}
```

更多配置示例请参考 [examples/](examples/) 目录。

## 架构设计

详细的架构设计和技术文档请参考：[docs/design.md](docs/design.md)

```
告警源 → 接入网关 → 核心处理 → 通知分发 → 持久化
         (适配)    (路由/模板)   (多渠道)   (可选)
```

## 开发路线图

- [x] **Phase 1 MVP** (当前)
  - [x] 基础 HTTP Server
  - [x] 标签路由引擎
  - [x] 飞书通知通道
  - [x] 配置管理
  - [x] Metrics 暴露

- [ ] **Phase 2**: 多通道与模板
  - [ ] 企业微信、钉钉通道
  - [ ] 高级模板管理
  - [ ] 告警去重/分组
  - [ ] Web 管理界面

- [ ] **Phase 3**: 智能降噪
  - [ ] 告警抑制/静默
  - [ ] 分级升级策略
  - [ ] 告警历史存储

- [ ] **Phase 4**: 企业级能力
  - [ ] 值班管理系统
  - [ ] 统计分析
  - [ ] Helm Chart

## 贡献

欢迎提交 Issue 和 Pull Request！请先阅读 [贡献指南](CONTRIBUTING.md)。

## 许可证

本项目采用 [Apache 2.0](LICENSE) 许可证。

## 致谢

本项目受以下项目启发：
- [Prometheus AlertManager](https://github.com/prometheus/alertmanager)
- [n9e (夜莺监控)](https://github.com/ccfos/nightingale)
