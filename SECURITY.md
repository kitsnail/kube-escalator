# Security Policy

## Supported Versions

We release patches for security vulnerabilities. Currently supported versions:

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

If you discover a security vulnerability, please DO NOT open a public issue.

Instead, please report it via email to: **[INSERT SECURITY EMAIL]**

Please include the following information:

- Type of vulnerability
- Full paths of source file(s) related to the vulnerability
- Location of the affected source code (tag/branch/commit or direct URL)
- Step-by-step instructions to reproduce the issue
- Proof-of-concept or exploit code (if possible)
- Impact of the vulnerability, including how an attacker might exploit it

We will acknowledge your email within 48 hours and send a more detailed response within 96 hours indicating the next steps in handling your report.

## Security Best Practices

When deploying kube-escalator:

### 1. Protect Webhook URLs

- Store all IM webhook URLs in Kubernetes Secrets, never in ConfigMaps
- Use RBAC to restrict access to Secrets
- Rotate webhook URLs regularly

```yaml
# Good - Using Secret
env:
- name: FEISHU_WEBHOOK
  valueFrom:
    secretKeyRef:
      name: kube-escalator-secrets
      key: feishu-webhook

# Bad - Hardcoded in ConfigMap
webhook_url: "https://open.feishu.cn/open-apis/bot/v2/hook/YOUR_TOKEN"
```

### 2. Network Security

- Deploy kube-escalator in a dedicated namespace with NetworkPolicies
- Restrict ingress to only Prometheus/AlertManager pods
- Use mTLS for external webhook communication (if supported)

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: kube-escalator-policy
spec:
  podSelector:
    matchLabels:
      app: kube-escalator
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: prometheus
```

### 3. RBAC Configuration

- Use least privilege principle for ServiceAccount permissions
- Restrict access to ConfigMap and Secret resources

### 4. Input Validation

- kube-escalator validates all incoming webhook payloads
- Malformed requests are rejected with appropriate error messages
- Rate limiting is applied to prevent abuse (Phase 2+)

### 5. Logging and Monitoring

- Enable audit logging for security events
- Monitor metrics for unusual patterns:
  - High failure rates
  - Unexpected webhook destinations
  - Large payload sizes

### 6. Container Security

- Run containers as non-root user
- Use read-only root filesystem
- Drop unnecessary Linux capabilities
- Scan images for vulnerabilities regularly

```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 65534
  readOnlyRootFilesystem: true
  capabilities:
    drop:
    - ALL
```

## Known Security Considerations

### Phase 1 MVP Limitations

1. **No Authentication**: Phase 1 MVP does not include authentication for incoming webhooks
   - Mitigation: Deploy within cluster network, use NetworkPolicies
   - Roadmap: Authentication will be added in Phase 2

2. **No Encryption**: Secrets are stored in K8s Secrets (base64 encoded, not encrypted at rest by default)
   - Mitigation: Enable K8s encryption at rest for Secrets
   - Use external secret management (Vault, AWS Secrets Manager) for production

3. **No Rate Limiting**: Phase 1 does not include rate limiting
   - Mitigation: Use K8s Ingress rate limiting or service mesh
   - Roadmap: Built-in rate limiting in Phase 2

## Vulnerability Disclosure Timeline

When we receive a security report:

1. **Day 0**: Acknowledge receipt
2. **Day 1-7**: Validate and assess severity
3. **Day 7-14**: Develop fix
4. **Day 14-21**: Test and prepare release
5. **Day 21**: Public disclosure with patch release

We appreciate responsible disclosure and will credit reporters in security advisories (unless anonymity is requested).

## Security Updates

Security updates are released as:

- Patch versions (0.1.x) for minor vulnerabilities
- Minor versions (0.x.0) for moderate vulnerabilities
- Major versions (x.0.0) for critical vulnerabilities

Subscribe to our GitHub releases for security notifications.
