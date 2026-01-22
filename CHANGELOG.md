# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Phase 1 MVP - In Development

#### Added
- HTTP API Server with Prometheus AlertManager webhook support
- Basic routing engine with label matching (exact and regex)
- Feishu (Lark) notification channel
- Go template engine for message formatting
- ConfigMap-based configuration management
- Kubernetes Secret integration for webhook URLs
- Prometheus metrics exposure (/metrics)
- Health check endpoints (/healthz, /readyz)
- Structured logging with Zap
- Kubernetes deployment manifests
- Comprehensive documentation

#### Planned
- Unit tests and integration tests
- CI/CD pipeline with GitHub Actions
- Docker image publishing
- Example configurations

## [0.1.0] - TBD

Initial MVP release.

### Added
- Core alert routing and forwarding functionality
- Feishu notification support
- Basic template engine
- Kubernetes-native configuration
- Observability (metrics and logging)

[Unreleased]: https://github.com/kitsnail/kube-escalator/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/kitsnail/kube-escalator/releases/tag/v0.1.0
