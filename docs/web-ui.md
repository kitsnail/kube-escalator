
  一、核心定位与用户角色分析

  1.1 目标用户

  - 运维工程师: 配置路由规则、管理静默、查看告警历史
  - SRE/值班人员: 监控告警状态、处理告警、创建临时静默
  - 团队负责人: 查看告警统计、分析趋势
  - 系统管理员: 管理接收器配置、模板、用户权限

  1.2 核心场景

  1. 实时监控: 查看当前活跃告警、告警状态变化
  2. 配置管理: CRUD 路由规则、接收器、模板、静默、抑制规则
  3. 历史查询: 按时间/标签/严重级别查询历史告警
  4. 统计分析: 告警趋势、Top N 告警、通道发送成功率
  5. 应急响应: 快速创建静默规则、临时调整路由

  ---
  二、技术架构设计

  2.1 技术栈选型

  推荐技术栈: React + Next.js + TypeScript

  完整技术栈

  前端框架: Next.js 16+ (React 19)
  类型系统: TypeScript 5.0+
  构建工具: Next.js (Turbopack)
  UI 组件库: Radix UI primitives (无障碍访问)
  样式方案: Tailwind CSS 4.0
  状态管理: Zustand (轻量级) + SWR (数据获取)
  路由: Next.js App Router
  HTTP 客户端: SWR (数据获取与缓存)
  图表库: Recharts 3+ (告警趋势)
  表单处理: React Hook Form + Zod 验证
  图标库: Lucide React
  日期处理: date-fns
  代码规范: ESLint

  2.2 架构分层

  ┌─────────────────────────────────────────────────────┐
  │                    Presentation Layer                │
  │  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
  │  │   Pages      │  │  Components  │  │  Layouts  │ │
  │  │  (Next.js)   │  │   (React)    │  │           │ │
  │  └──────────────┘  └──────────────┘  └───────────┘ │
  └───────────────────────┬─────────────────────────────┘
                          │
  ┌───────────────────────▼─────────────────────────────┐
  │                   Business Logic Layer               │
  │  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
  │  │    Hooks     │  │   Zustand    │  │  Services │ │
  │  │  (useXXX)    │  │   (Stores)   │  │    (API)  │ │
  │  └──────────────┘  └──────────────┘  └───────────┘ │
  └───────────────────────┬─────────────────────────────┘
                          │
  ┌───────────────────────▼─────────────────────────────┐
  │                   Data Access Layer                  │
  │  ┌──────────────┐  ┌──────────────┐  ┌───────────┐ │
  │  │   SWR Fetch  │  │  WebSocket   │  │   Models  │ │
  │  │  (useSWR)    │  │   (Real-time)│  │   (Types) │ │
  │  └──────────────┘  └──────────────┘  └───────────┘ │
  └─────────────────────────────────────────────────────┘

  ---
  三、功能模块设计

  3.1 页面结构

  /
  ├── /login                    # 登录页 (如果需要认证)
  ├── /dashboard                # 仪表盘
  │   ├── 实时告警统计卡片
  │   ├── 告警趋势图表
  │   ├── Top 10 告警
  │   └── 通道健康状态
  │
  ├── /alerts                   # 告警管理
  │   ├── /list                 # 告警列表 (实时 + 历史)
  │   │   ├── 筛选器 (时间/状态/标签/严重级别)
  │   │   ├── 告警表格 (分页/排序)
  │   │   └── 告警详情抽屉
  │   └── /history              # 历史告警查询
  │       ├── 高级筛选
  │       └── 时间线视图
  │
  ├── /config                   # 配置管理
  │   ├── /routes               # 路由规则
  │   │   ├── 路由列表
  │   │   ├── 创建/编辑路由 (表单 + 匹配器配置)
  │   │   ├── 测试路由 (模拟告警匹配)
  │   │   └── 升级策略配置
  │   │
  │   ├── /receivers            # 接收器管理
  │   │   ├── 接收器列表 (Feishu/WeChat/DingTalk)
  │   │   ├── 创建/编辑接收器
  │   │   ├── Webhook URL 配置
  │   │   └── 测试发送
  │   │
  │   ├── /templates            # 模板管理
  │   │   ├── 模板列表
  │   │   ├── Monaco Editor 编辑器
  │   │   ├── 模板预览 (实时渲染)
  │   │   └── 模板变量参考
  │   │
  │   ├── /silences             # 静默规则
  │   │   ├── 活跃静默列表
  │   │   ├── 历史静默
  │   │   ├── 创建快速静默 (时间选择器)
  │   │   └── 静默规则详情
  │   │
  │   └── /inhibit-rules        # 抑制规则
  │       ├── 规则列表
  │       ├── 创建/编辑规则
  │       └── 规则效果模拟
  │
  ├── /statistics               # 统计分析
  │   ├── 告警趋势图 (时间序列)
  │   ├── 告警分布图 (饼图/柱状图)
  │   ├── 通道发送统计
  │   └── 自定义报表
  │
  ├── /oncall                   # 值班管理 (Phase 4)
  │   ├── 值班表
  │   ├── 当前值班人
  │   └── 值班历史
  │
  └── /settings                 # 系统设置
      ├── 全局配置
      ├── 用户管理 (如果需要)
      └── 系统日志

  3.2 核心组件设计

  1. AlertList 组件

  // 功能点:
  - 实时更新 (WebSocket/轮询)
  - 高级筛选 (多条件组合)
  - 批量操作 (批量静默/确认)
  - 告警详情展示
  - 状态徽章 (firing/resolved/silenced/inhibited)

  // 状态管理 (SWR + Zustand):
  - useSWR('/api/v1/alerts') 获取告警列表
  - alertStore 管理筛选条件和选中状态
  - loading/error states

  2. RouteEditor 组件

  // 功能点:
  - 可视化匹配器配置 (动态表单)
  - 支持四种操作符 (=, !=, =~, !~)
  - 实时路由测试 (模拟告警)
  - 升级策略配置 (级联表单)
  - 拖拽排序 (路由优先级)

  // 难点:
  - 正则表达式校验
  - 匹配器逻辑可视化
  - 路由冲突检测

  3. TemplateEditor 组件

  // 功能点:
  - Monaco Editor 集成
  - Go Template 语法高亮
  - 实时预览 (分屏)
  - 模板变量提示 (IntelliSense)
  - 模板校验 (语法错误提示)

  // 技术挑战:
  - Go Template 语法高亮定义
  - 实时渲染引擎 (可能需要后端 API)

  4. SilenceCreator 组件

  // 功能点:
  - 快速静默 (预设时长: 15m/1h/4h/1d)
  - 自定义时间范围 (DateTimePicker)
  - 匹配器配置 (复用 Matcher 组件)
  - 影响告警预览
  - 批量静默 (从告警列表快速创建)

  5. MetricsChart 组件

  // 功能点:
  - Recharts 图表封装
  - 时间范围选择器
  - 图表类型切换 (折线/柱状/饼图)
  - 数据下载 (CSV/JSON)
  - 响应式布局

  ---
  四、数据流设计

  4.1 状态管理 (Zustand + SWR)

  // lib/stores/alert.ts (Zustand)
  interface AlertStore {
    // State
    filters: AlertFilters
    selectedAlerts: Set<string>

    // Actions
    setFilters(filters: AlertFilters): void
    toggleAlert(id: string): void
    clearSelection(): void
  }

  // lib/stores/config.ts (Zustand)
  interface ConfigStore {
    routes: Route[]
    receivers: Receiver[]
    templates: Template[]
    silences: SilenceRule[]
    inhibitRules: InhibitRule[]

    // CRUD actions
    createRoute(route: Route): Promise<void>
    updateRoute(id: string, route: Route): Promise<void>
    deleteRoute(id: string): Promise<void>
    // ... 其他实体 CRUD
  }

  // lib/stores/ui.ts (Zustand)
  interface UIStore {
    sidebarOpen: boolean
    theme: 'light' | 'dark'
    notifications: Notification[]

    toggleSidebar(): void
    setTheme(theme: 'light' | 'dark'): void
  }

  // SWR 数据获取示例
  function useAlerts() {
    return useSWR<Alert[]>('/api/v1/alerts', fetcher, {
      refreshInterval: 30000, // 30秒轮询
      revalidateOnFocus: true,
    })
  }

  4.2 API 接口设计

  基于当前后端,需要扩展以下管理 API:

  // API 路径规划
  /api/v1/
  ├── alerts                    # 现有: 接收告警
  │   ├── POST /                # 接收 webhook
  │   ├── GET /                 # 新增: 查询告警列表
  │   ├── GET /:id              # 新增: 获取告警详情
  │   └── GET /history          # 新增: 历史查询
  │
  ├── config                    # 新增: 配置管理
  │   ├── GET /                 # 获取完整配置
  │   ├── PUT /                 # 更新配置 (需要权限)
  │   ├── POST /validate        # 配置校验
  │   └── POST /reload          # 热重载
  │
  ├── routes                    # 新增: 路由规则 CRUD
  │   ├── GET /
  │   ├── POST /
  │   ├── PUT /:id
  │   ├── DELETE /:id
  │   └── POST /test            # 测试路由匹配
  │
  ├── receivers                 # 新增: 接收器 CRUD
  │   ├── GET /
  │   ├── POST /
  │   ├── PUT /:id
  │   ├── DELETE /:id
  │   └── POST /:id/test        # 测试发送
  │
  ├── templates                 # 新增: 模板 CRUD
  │   ├── GET /
  │   ├── POST /
  │   ├── PUT /:id
  │   ├── DELETE /:id
  │   └── POST /:id/render      # 渲染预览
  │
  ├── silences                  # 新增: 静默管理
  │   ├── GET /                 # 所有静默
  │   ├── GET /active           # 活跃静默
  │   ├── POST /
  │   ├── PUT /:id
  │   └── DELETE /:id
  │
  ├── inhibit-rules             # 新增: 抑制规则
  │   ├── GET /
  │   ├── POST /
  │   ├── PUT /:id
  │   └── DELETE /:id
  │
  ├── metrics                   # 新增: 指标查询 (代理 Prometheus)
  │   ├── GET /summary          # 汇总统计
  │   └── GET /query            # 自定义查询
  │
  └── system                    # 新增: 系统管理
      ├── GET /health           # 现有: 健康检查
      ├── GET /stats            # 新增: 系统状态
      └── POST /reload-config   # 新增: 重载配置

  4.3 实时通信设计

  两种方案:

  方案 A: WebSocket (推荐)
  // 优势: 双向通信、低延迟、推送友好
  // 场景: 实时告警推送、配置变更通知

  // 消息格式
  {
    type: 'alert.new' | 'alert.resolved' | 'config.changed',
    payload: { ... }
  }

  // 连接管理
  - 自动重连
  - 心跳检测
  - 断线缓存

  方案 B: Server-Sent Events (备选)
  // 优势: 简单、单向推送、HTTP 友好
  // 场景: 仅需服务端推送,不需要客户端主动发送

  GET /api/v1/stream/alerts

  ---
  五、关键技术挑战与解决方案

  5.1 配置热重载与一致性

  挑战: Web UI 修改配置后,如何通知 Go 后端重新加载?

  方案:
  1. 文件监听 + ConfigMap 更新:
    - Web UI 通过 API 修改配置
    - 后端更新 K8s ConfigMap
    - 后端监听 ConfigMap 变更事件
    - 触发配置热重载
  2. 配置版本管理:
  type ConfigVersion struct {
      Version   int64
      Content   *Config
      UpdatedAt time.Time
      UpdatedBy string
  }
  3. 配置校验流程:
  UI 提交 -> 后端校验 -> 临时生效 (内存)
  -> 测试 OK -> 持久化 (ConfigMap) -> 通知其他副本

  5.2 告警历史存储与查询

  挑战: 目前后端没有持久化,历史告警查询需要存储层。

  方案:
  // Phase 3.5: 轻量级存储
  // 使用 SQLite (单机) 或 PostgreSQL (生产)

  type AlertHistory struct {
      ID          int64
      Fingerprint string
      Status      string
      Labels      JSON
      Annotations JSON
      StartsAt    time.Time
      EndsAt      time.Time
      ResolvedAt  *time.Time
      Receiver    string
      CreatedAt   time.Time
  }

  // 查询 API
  GET /api/v1/alerts/history?
    start=2024-01-20T00:00:00Z&
    end=2024-01-21T00:00:00Z&
    severity=critical&
    namespace=prod-*&
    limit=100&
    offset=0

  5.3 模板实时预览

  挑战: Go Template 在浏览器无法直接渲染,需要后端支持。

  方案:
  // 前端
  const previewTemplate = async (template: string, sampleAlert: Alert) => {
    const response = await api.post('/api/v1/templates/preview', {
      template,
      alert: sampleAlert
    })
    return response.data.rendered
  }

  // 后端新增 API
  POST /api/v1/templates/preview
  {
    "template": "{{ .Labels.alertname }}",
    "alert": { ... }
  }

  Response:
  {
    "rendered": "HighCPU",
    "error": null
  }

  5.4 权限控制

  挑战: 多用户环境下的权限管理。

  方案 (分阶段):
  Phase 3: 无认证 (内网部署,信任网络)
  Phase 4: Token 认证 (静态 Token)
  Phase 5: RBAC (K8s ServiceAccount 集成)

  权限级别:
  - Viewer: 只读
  - Operator: 创建静默、查询历史
  - Admin: 修改配置、管理用户

  ---
  六、UI/UX 设计原则

  6.1 设计语言

  - 风格: 简洁、专业、B 端工具感
  - 色彩:
    - 主色: #409EFF (蓝色,专业)
    - 成功: #67C23A (绿色)
    - 警告: #E6A23C (橙色)
    - 危险: #F56C6C (红色)
    - 信息: #909399 (灰色)

  6.2 告警视觉规范

  // 状态徽章颜色
  firing: red (危险)
  resolved: green (成功)
  silenced: gray (信息)
  inhibited: orange (警告)

  // 严重级别颜色
  critical: red
  warning: orange
  info: blue

  6.3 响应式设计

  - 桌面优先 (1920x1080 基准)
  - 支持平板 (1024x768)
  - 移动端降级 (只读模式)

  6.4 性能优化

  - 虚拟滚动 (大列表场景)
  - 分页加载
  - 图表懒加载
  - 代码分割 (路由级别)

  ---
  七、项目结构规划

  web/kube-escalator-react/
  ├── app/
  │   ├── layout.tsx                 # 根布局
  │   ├── page.tsx                   # 首页
  │   ├── globals.css                # 全局样式
  │   │
  │   ├── (dashboard)/               # 路由组 - 认证后的页面
  │   │   ├── layout.tsx             # Dashboard 布局 (Sidebar + Header)
  │   │   │
  │   │   ├── dashboard/
  │   │   │   └── page.tsx          # 仪表盘
  │   │   │
  │   │   ├── alerts/
  │   │   │   └── page.tsx          # 告警列表
  │   │   │
  │   │   ├── statistics/
  │   │   │   └── page.tsx          # 统计分析
  │   │   │
  │   │   ├── config/
  │   │   │   ├── routes/
  │   │   │   │   └── page.tsx      # 路由规则管理
  │   │   │   ├── receivers/
  │   │   │   │   └── page.tsx      # 接收器管理
  │   │   │   └── templates/
  │   │   │       └── page.tsx      # 模板管理
  │   │   │
  │   │   ├── silences/
  │   │   │   └── page.tsx          # 静默规则管理
  │   │   │
  │   │   └── inhibit-rules/
  │   │       └── page.tsx          # 抑制规则管理
  │   │
  │   └── api/                       # API Routes (可选)
  │
  ├── components/
  │   ├── layout/                    # 布局组件
  │   │   ├── Sidebar.tsx
  │   │   ├── Header.tsx
  │   │   └── SidebarFooter.tsx
  │   │
  │   ├── dashboard/                 # Dashboard 组件
  │   │   ├── StatCard.tsx
  │   │   ├── RecentAlerts.tsx
  │   │   ├── SystemHealth.tsx
  │   │   └── QuickActions.tsx
  │   │
  │   ├── statistics/                # 统计组件
  │   │   ├── AlertTrendsChart.tsx
  │   │   └── MetricsChart.tsx
  │   │
  │   └── ui/                       # Radix UI 原始组件
  │       ├── button.tsx
  │       ├── card.tsx
  │       ├── dialog.tsx
  │       ├── dropdown-menu.tsx
  │       ├── form.tsx
  │       ├── input.tsx
  │       ├── table.tsx
  │       ├── badge.tsx
  │       └── ...
  │
  ├── lib/
  │   ├── stores/                   # Zustand 状态管理
  │   │   ├── config-store.ts
  │   │   ├── alert-store.ts
  │   │   └── ui-store.ts
  │   │
  │   ├── api/                      # API 模块
  │   │   ├── client.ts             # SWR fetcher
  │   │   ├── config.ts
  │   │   ├── routes.ts
  │   │   ├── receivers.ts
  │   │   ├── templates.ts
  │   │   ├── silences.ts
  │   │   └── inhibit-rules.ts
  │   │
  │   ├── schemas/                  # Zod 验证模式
  │   │   └── config.ts
  │   │
  │   ├── utils.ts                  # 工具函数
  │   └── constants.ts              # 常量定义
  │
  ├── types/
  │   └── index.ts                  # TypeScript 类型定义
  │
  ├── public/                       # 静态资源
  │   └── favicon.ico
  │
  ├── next.config.ts                # Next.js 配置
  ├── tailwind.config.ts            # Tailwind 配置
  ├── tsconfig.json                 # TypeScript 配置
  ├── components.json               # shadcn/ui 配置
  └── package.json

  ---
  八、开发与部署策略

  8.1 开发环境

  # 前端开发服务器
  cd web/kube-escalator-react
  npm run dev  # http://localhost:3000

  # 后端 API 服务器
  cd ../..
  go run cmd/server/main.go  # http://localhost:8080

  # Next.js 配置代理
  // next.config.ts
  export default {
    async rewrites() {
      return [
        {
          source: '/api/:path*',
          destination: 'http://localhost:8080/api/:path*',
        },
      ]
    },
  }

  8.2 生产部署

  方案 A: 嵌入式 (推荐)
  // 使用 Go embed 将前端打包进二进制
  //go:embed web/dist/*
  var webUI embed.FS

  // 注册静态文件路由
  r.StaticFS("/", http.FS(webUI))

  方案 B: 独立部署
  # k8s-escalator-web Deployment
  - 独立的 Nginx/Caddy 容器
  - 反向代理到后端 API

  8.3 构建流程

  # Makefile 集成
  build-web:
      cd web/kube-escalator-react && npm install && npm run build

  build-server:
      go build -o bin/kube-escalator ./cmd/server

  build-all: build-web build-server

  docker-build:
      docker build -t kube-escalator:latest .

  ---
  九、实施路线图

  Phase 3.1: Web UI 基础 (1-2 周)

  - 项目初始化 (Next.js + React + TypeScript)
  - 基础布局 (Sidebar + Header)
  - 路由配置 (App Router)
  - SWR 客户端封装
  - Dashboard 页面 (简单统计)

  Phase 3.2: 配置管理 (2-3 周)

  - 后端扩展管理 API (CRUD)
  - 路由规则管理页面
  - 接收器管理页面
  - 模板编辑器 (Monaco)
  - 配置校验与测试

  Phase 3.3: 告警查询 (1-2 周)

  - 后端告警历史存储 (SQLite/PostgreSQL)
  - 告警列表页面
  - 高级筛选器
  - 告警详情抽屉
  - 实时更新 (WebSocket)

  Phase 3.4: 静默与抑制 (1 周)

  - 静默规则管理页面
  - 快速静默创建
  - 抑制规则管理页面

  Phase 3.5: 统计分析 (1 周)

  - 指标查询 API
  - Recharts 图表集成
  - 告警趋势分析
  - 通道健康监控

  ---
  十、风险与挑战

  技术风险

  1. Go Template 浏览器渲染: 需要后端 API 支持预览
  2. 实时性要求: WebSocket 连接管理复杂度
  3. 配置一致性: 多副本环境下的配置同步
  4. 性能优化: 大量告警历史的前端渲染

  解决方案

  - 充分的原型验证
  - 分阶段交付,持续迭代
  - 性能监控与优化 (Lighthouse/WebPageTest)
  - 充分的单元测试与 E2E 测试

  ---
  总结

  这套 Web UI 架构设计:

  技术特点:
  - ✅ 现代化技术栈 (Next.js + React 19 + TypeScript)
  - ✅ 清晰的分层架构
  - ✅ 完整的状态管理 (Zustand + SWR)
  - ✅ 可扩展的组件设计 (Radix UI + shadcn/ui)

  功能完整性:
  - ✅ 覆盖核心场景 (实时监控/配置管理/历史查询)
  - ✅ 友好的用户体验 (实时更新/可视化编辑)
  - ✅ 灵活的扩展性 (模块化设计)

  实施可行性:
  - ✅ 分阶段交付,降低风险
  - ✅ 与现有后端良好集成
  - ✅ 清晰的开发路线

  这个设计已经考虑了从 MVP 到完整产品的演进路径,可以根据实际需求灵活调整优先级。