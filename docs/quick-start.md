# 快速开始指南

本指南将帮助你在 5 分钟内快速部署和测试 kube-escalator。

## 前置要求

- Kubernetes 集群 (1.19+)
- kubectl 已配置
- 一个飞书群聊机器人 Webhook URL

## 步骤 1: 获取飞书 Webhook URL

1. 在飞书中创建一个群聊
2. 群设置 → 群机器人 → 添加机器人 → 自定义机器人
3. 设置机器人名称和描述
4. 复制生成的 Webhook URL，格式类似：
   ```
   https://open.feishu.cn/open-apis/bot/v2/hook/xxxxxxxxxx
   ```

## 步骤 2: 部署 kube-escalator

```bash
# 1. 克隆项目
git clone https://github.com/kitsnail/kube-escalator.git
cd kube-escalator

# 2. 创建命名空间
kubectl create namespace monitoring

# 3. 创建 Secret（替换为你的 Webhook URL）
kubectl create secret generic kube-escalator-secrets \
  --from-literal=feishu-webhook-critical='https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_TOKEN' \
  --from-literal=feishu-webhook-warning='https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_TOKEN' \
  --from-literal=feishu-webhook-default='https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_TOKEN' \
  -n monitoring

# 4. 部署服务
kubectl apply -f deploy/kubernetes/configmap.yaml
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl apply -f deploy/kubernetes/service.yaml

# 5. 验证部署
kubectl get pods -n monitoring -l app=kube-escalator
kubectl logs -n monitoring -l app=kube-escalator -f
```

## 步骤 3: 测试告警发送

### 方法 1: 使用 curl 直接测试

```bash
# 进入 Pod 内部或使用 port-forward
kubectl port-forward -n monitoring svc/kube-escalator 8080:8080

# 发送测试告警
curl -X POST http://localhost:8080/api/v1/alerts \
  -H "Content-Type: application/json" \
  -d '{
  "receiver": "webhook",
  "status": "firing",
  "alerts": [
    {
      "status": "firing",
      "labels": {
        "alertname": "TestAlert",
        "severity": "critical",
        "instance": "test-node",
        "namespace": "default"
      },
      "annotations": {
        "summary": "这是一个测试告警",
        "description": "测试 kube-escalator 是否正常工作"
      },
      "startsAt": "2024-01-22T10:00:00Z",
      "endsAt": "0001-01-01T00:00:00Z",
      "generatorURL": "http://prometheus:9090/graph"
    }
  ],
  "groupLabels": {"alertname": "TestAlert"},
  "commonLabels": {"severity": "critical"},
  "commonAnnotations": {},
  "externalURL": "http://alertmanager:9093"
}'
```

如果配置正确，你应该在飞书群里收到告警消息！

### 方法 2: 配置 Prometheus AlertManager

编辑 AlertManager 配置：

```yaml
# alertmanager.yml
global:
  resolve_timeout: 5m

route:
  receiver: 'kube-escalator'

receivers:
- name: 'kube-escalator'
  webhook_configs:
  - url: 'http://kube-escalator.monitoring.svc.cluster.local:8080/api/v1/alerts'
    send_resolved: true
```

重新加载 AlertManager 配置后，所有告警将自动转发到 kube-escalator。

## 步骤 4: 查看 Metrics

```bash
# 查看 Prometheus metrics
kubectl port-forward -n monitoring svc/kube-escalator 8080:8080
curl http://localhost:8080/metrics

# 主要指标：
# - kube_escalator_alerts_received_total: 接收的告警总数
# - kube_escalator_alerts_sent_total: 发送的告警总数
# - kube_escalator_alert_processing_duration_seconds: 处理延迟
```

## 步骤 5: 自定义配置

编辑 ConfigMap 来自定义路由规则和消息模板：

```bash
kubectl edit configmap kube-escalator-config -n monitoring
```

配置会自动热加载（Phase 2 支持），当前需要重启 Pod：

```bash
kubectl rollout restart deployment kube-escalator -n monitoring
```

## 常见问题

### 1. Pod 启动失败

```bash
# 查看日志
kubectl logs -n monitoring -l app=kube-escalator

# 常见原因：
# - ConfigMap 格式错误
# - Secret 不存在或格式错误
# - 端口冲突
```

### 2. 告警未发送到飞书

```bash
# 检查日志中的错误信息
kubectl logs -n monitoring -l app=kube-escalator | grep -i error

# 常见原因：
# - Webhook URL 错误
# - 网络连接问题（检查出口网络策略）
# - 飞书机器人 IP 白名单限制
```

### 3. 路由规则不生效

- 检查标签匹配器的 key/value 是否正确
- 确认 operator 类型（`=`, `!=`, `=~`, `!~`）
- 查看日志中的路由评估信息

## 下一步

- 阅读 [架构设计文档](design.md) 了解更多细节
- 查看 [examples/](../examples/) 目录获取更多配置示例
- 配置多个路由规则和接收器
- 自定义消息模板
- 配置 Prometheus ServiceMonitor 监控 kube-escalator 自身

## 获取帮助

- 查看 [GitHub Issues](https://github.com/kitsnail/kube-escalator/issues)
- 阅读 [FAQ](faq.md)（待完善）
- 提交问题反馈
