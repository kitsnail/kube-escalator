# 贡献指南

感谢你对 kube-escalator 项目的关注！我们欢迎所有形式的贡献。

## 贡献方式

### 报告 Bug

如果你发现了 Bug，请通过 [GitHub Issues](https://github.com/kitsnail/kube-escalator/issues) 提交问题，并包含：

- 详细的问题描述
- 复现步骤
- 期望行为和实际行为
- 环境信息（Go 版本、K8s 版本等）
- 相关日志和配置

### 功能建议

如果你有新功能的想法，请先创建一个 Issue 讨论：

- 描述功能的使用场景
- 说明为什么需要这个功能
- 提供可能的实现思路

### 提交代码

1. **Fork 项目**

```bash
git clone https://github.com/kitsnail/kube-escalator.git
cd kube-escalator
```

2. **创建分支**

```bash
git checkout -b feature/your-feature-name
# 或
git checkout -b fix/your-bug-fix
```

3. **编写代码**

- 遵循 Go 代码规范
- 添加必要的单元测试
- 更新相关文档

4. **提交代码**

```bash
git add .
git commit -m "feat: add your feature description"
# 或
git commit -m "fix: fix your bug description"
```

提交信息格式：
- `feat:` 新功能
- `fix:` Bug 修复
- `docs:` 文档更新
- `style:` 代码格式调整
- `refactor:` 代码重构
- `test:` 测试相关
- `chore:` 构建/工具链相关

5. **推送并创建 Pull Request**

```bash
git push origin feature/your-feature-name
```

然后在 GitHub 上创建 Pull Request。

## 开发环境

### 环境要求

- Go 1.21+
- Docker
- Kubernetes 1.19+ (可选，用于本地测试)
- make

### 本地开发

```bash
# 安装依赖
go mod download

# 运行测试
make test

# 构建二进制
make build

# 运行本地服务
./bin/kube-escalator --config examples/config.yaml

# 构建 Docker 镜像
make docker-build
```

### 代码规范

```bash
# 格式化代码
go fmt ./...

# 运行 linter
golangci-lint run

# 运行测试
go test -v ./...

# 测试覆盖率
go test -cover ./...
```

## 代码审查

所有代码提交都需要经过审查：

- 保持代码简洁易读
- 添加必要的注释
- 确保测试通过
- 更新相关文档
- 遵循项目的架构设计

## 文档

文档更新同样重要：

- API 变更需更新 `docs/api.md`
- 配置变更需更新 `examples/` 和 README
- 重大变更需更新 `CHANGELOG.md`

## 行为准则

请阅读并遵守我们的 [行为准则](CODE_OF_CONDUCT.md)。

## 问题和帮助

如有任何问题，欢迎通过以下方式联系：

- 创建 [GitHub Issue](https://github.com/kitsnail/kube-escalator/issues)
- 加入社区讨论（待建立）

## 许可证

通过提交代码，你同意你的贡献将在 [Apache 2.0](LICENSE) 许可证下发布。
