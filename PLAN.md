# 心理测评小程序开发计划

## 1. 项目定位

本项目是一个面向企业员工的心理健康管理与测评小程序。

根据 `ui.png`，当前设计重点是员工端，核心能力包括：

- 首页展示当前测评任务、个人心理状态、快捷入口和隐私说明。
- 测评中心展示全部、未开始、进行中、已完成的测评任务。
- 答题页支持进度展示、单选作答、上一题/下一题切换。
- 完成页提示测评已提交，并引导查看报告。
- 个人报告页展示综合指数、维度分析、趋势变化。
- 心理资源页提供呼吸练习、压力管理、睡眠改善、EAP 咨询预约等内容和服务。

技术栈：

- 前端：uni-app，用于发布微信小程序。
- 后端：Golang + Gin。
- 数据库：MySQL。
- 缓存与临时状态：Redis。

## 2. 用户角色

### 员工端

员工端是当前 UI 的主要范围。

功能包括：

- 微信登录。
- 查看当前测评任务。
- 参与心理测评。
- 查看个人报告。
- 浏览心理资源。
- 记录心理/情绪状态。
- 预约咨询服务。

### 企业管理端

当前 UI 暂未展示管理端，但后端需要预留企业管理能力。

建议后续支持：

- 企业员工管理。
- 测评任务发布。
- 测评问卷配置。
- 企业整体数据统计。
- 高风险人群预警。
- 报告导出。
- 心理资源管理。

## 3. 核心页面规划

### 3.1 首页

对应 UI：`01 首页`

页面内容：

- 用户问候语。
- 当前测评任务卡片。
- 测评进度。
- 继续测评按钮。
- 我的状态卡片，展示综合指数和趋势小图。
- 快捷入口：我的报告、心理测评、情绪记录、咨询预约。
- 隐私保护说明。
- 底部 TabBar。

前端模块：

- `pages/home/index.vue`
- `components/assessment-task-card.vue`
- `components/status-summary-card.vue`
- `components/quick-actions.vue`

后端接口：

- `GET /api/v1/home/overview`
- `GET /api/v1/users/me`

### 3.2 测评中心

对应 UI：`02 测评中心`

页面内容：

- 测评任务列表。
- 状态筛选：全部、未开始、进行中、已完成。
- 测评标题、说明、预计时间、题目数量、截止时间。
- 根据状态展示开始测评或继续测评。

前端模块：

- `pages/assessment/index.vue`
- `components/assessment-list-card.vue`
- `components/status-tabs.vue`

后端接口：

- `GET /api/v1/assessments`
- `GET /api/v1/assessments/:id`

### 3.3 答题页

对应 UI：`03 答题页`

页面内容：

- 当前题号和总题数。
- 顶部答题进度条。
- 题干。
- 单选答案。
- 上一题、下一题按钮。
- 底部提示：真实作答、无标准答案。

前端模块：

- `pages/assessment/question.vue`
- `components/question-options.vue`
- `components/progress-header.vue`

后端接口：

- `POST /api/v1/assessment-sessions`
- `GET /api/v1/assessment-sessions/:sessionId`
- `PUT /api/v1/assessment-sessions/:sessionId/answers`
- `POST /api/v1/assessment-sessions/:sessionId/submit`

关键逻辑：

- 答案需要本地暂存，避免用户切后台导致丢失。
- 每次切题可异步保存答案。
- 提交前校验是否有漏答题目。
- 服务端需要校验员工是否有该测评任务权限。

### 3.4 完成页

对应 UI：`04 完成页`

页面内容：

- 完成提示。
- 报告生成中提示。
- 查看我的报告按钮。
- 返回首页按钮。
- 隐私说明。

前端模块：

- `pages/assessment/complete.vue`

后端接口：

- `GET /api/v1/reports/latest`
- `GET /api/v1/reports/:id/status`

关键逻辑：

- 简单量表可同步生成报告。
- 如后续报告计算复杂，可改成异步任务，前端轮询报告状态。

### 3.5 个人报告页

对应 UI：`05 个人报告页`

页面内容：

- 报告日期和历史报告入口。
- 综合指数。
- 总体评价。
- 维度雷达图。
- 趋势变化折线图。

前端模块：

- `pages/report/index.vue`
- `pages/report/history.vue`
- `components/score-summary.vue`
- `components/radar-chart.vue`
- `components/trend-chart.vue`

后端接口：

- `GET /api/v1/reports/latest`
- `GET /api/v1/reports`
- `GET /api/v1/reports/:id`
- `GET /api/v1/reports/trend`

报告维度建议：

- 压力水平。
- 情绪稳定性。
- 睡眠恢复。
- 工作倦怠。
- 社会支持。

### 3.6 心理资源页

对应 UI：`06 心理资源页`

页面内容：

- 关爱自己主题卡片。
- 推荐内容列表。
- 推荐服务列表。
- EAP 咨询预约入口。

前端模块：

- `pages/resources/index.vue`
- `pages/resources/detail.vue`
- `pages/consultation/index.vue`
- `components/resource-card.vue`
- `components/service-card.vue`

后端接口：

- `GET /api/v1/resources`
- `GET /api/v1/resources/:id`
- `GET /api/v1/consultation/services`
- `POST /api/v1/consultation/appointments`

## 4. 前端开发计划

### 4.1 技术选型

- uni-app
- Vue 3
- TypeScript
- Pinia
- SCSS
- uCharts 或 ECharts 小程序版，用于雷达图和趋势图

### 4.2 目录结构

```text
frontend/
  api/
    auth.ts
    home.ts
    assessment.ts
    report.ts
    resource.ts
    consultation.ts
  components/
    assessment-task-card.vue
    status-summary-card.vue
    assessment-list-card.vue
    progress-header.vue
    question-options.vue
    score-summary.vue
    radar-chart.vue
    trend-chart.vue
    resource-card.vue
  pages/
    home/
      index.vue
    assessment/
      index.vue
      question.vue
      complete.vue
    report/
      index.vue
      history.vue
    resources/
      index.vue
      detail.vue
    consultation/
      index.vue
    mine/
      index.vue
  store/
    auth.ts
    user.ts
    assessment.ts
  types/
    assessment.ts
    report.ts
    user.ts
  utils/
    request.ts
    storage.ts
    format.ts
  static/
  pages.json
  manifest.json
  uni.scss
```

### 4.3 前端基础能力

- 统一请求封装。
- token 自动注入。
- 登录过期自动跳转。
- API 错误统一提示。
- loading 状态统一处理。
- 空状态、错误状态、加载状态组件。
- 适配微信小程序安全区。
- TabBar：首页、测评、报告、资源、我的。

## 5. 后端开发计划

### 5.1 技术选型

- Golang
- Gin
- GORM
- MySQL
- Redis
- JWT
- Zap 或 Zerolog
- Viper

### 5.2 目录结构

```text
backend/
  cmd/
    server/
      main.go
  internal/
    config/
    router/
    middleware/
    handler/
      auth_handler.go
      home_handler.go
      assessment_handler.go
      report_handler.go
      resource_handler.go
      consultation_handler.go
    service/
      auth_service.go
      assessment_service.go
      report_service.go
      resource_service.go
      consultation_service.go
    repository/
      user_repository.go
      assessment_repository.go
      report_repository.go
      resource_repository.go
    model/
      user.go
      company.go
      assessment.go
      question.go
      report.go
      resource.go
      consultation.go
    dto/
    cache/
    pkg/
      response/
      errors/
      wx/
      validator/
  migrations/
  configs/
    config.example.yaml
```

### 5.3 后端基础能力

- 配置加载。
- 数据库连接。
- Redis 连接。
- 统一响应结构。
- 统一错误码。
- 请求日志。
- JWT 鉴权中间件。
- 企业数据隔离中间件。
- 参数校验。
- 健康检查接口。

基础接口：

- `GET /health`
- `GET /ready`
- `POST /api/v1/auth/wechat-login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/users/me`

## 6. 数据库设计初稿

### 6.1 企业与用户

```text
companies
  id
  name
  status
  created_at
  updated_at

users
  id
  company_id
  openid
  unionid
  nickname
  avatar_url
  phone
  gender
  status
  last_login_at
  created_at
  updated_at

employee_profiles
  id
  user_id
  employee_no
  department
  position
  joined_at
  created_at
  updated_at
```

### 6.2 测评

```text
assessments
  id
  company_id
  title
  description
  estimated_minutes
  question_count
  status
  start_at
  end_at
  created_at
  updated_at

assessment_dimensions
  id
  assessment_id
  name
  code
  description
  sort_order
  created_at
  updated_at

assessment_questions
  id
  assessment_id
  dimension_id
  content
  question_type
  sort_order
  created_at
  updated_at

assessment_options
  id
  question_id
  label
  content
  score
  sort_order
  created_at
  updated_at
```

### 6.3 员工测评任务与作答

```text
user_assessment_tasks
  id
  company_id
  user_id
  assessment_id
  status
  progress
  assigned_at
  started_at
  submitted_at
  deadline_at
  created_at
  updated_at

assessment_sessions
  id
  task_id
  user_id
  assessment_id
  status
  current_question_id
  started_at
  submitted_at
  created_at
  updated_at

assessment_answers
  id
  session_id
  user_id
  question_id
  option_id
  score
  answered_at
  created_at
  updated_at
```

### 6.4 报告

```text
reports
  id
  company_id
  user_id
  assessment_id
  session_id
  total_score
  normalized_score
  level
  summary
  generated_at
  created_at
  updated_at

report_dimensions
  id
  report_id
  dimension_code
  dimension_name
  score
  normalized_score
  level
  suggestion
  created_at
  updated_at
```

### 6.5 心理资源与咨询

```text
resources
  id
  title
  summary
  cover_url
  content
  resource_type
  duration_text
  view_count
  status
  created_at
  updated_at

consultation_services
  id
  title
  description
  service_type
  status
  created_at
  updated_at

consultation_appointments
  id
  company_id
  user_id
  service_id
  appointment_time
  status
  remark
  created_at
  updated_at
```

## 7. Redis 规划

```text
auth:token:{user_id}                       登录 token 或 refresh token
auth:wechat_session:{openid}               微信 session 缓存
assessment:session:{session_id}            答题进度缓存
assessment:answers:{session_id}            答案临时缓存
report:latest:{user_id}                    最新报告缓存
home:overview:{user_id}                    首页概览缓存
rate_limit:{scene}:{identifier}            接口限流
lock:report_generate:{session_id}          报告生成锁
```

Redis 使用原则：

- 答题过程先写 MySQL，Redis 只做加速和临时恢复。
- 报告、首页概览可以短时间缓存。
- 关键数据以 MySQL 为准。
- 报告生成使用 Redis 锁避免重复计算。

## 8. API 设计初稿

### 8.1 认证

```http
POST /api/v1/auth/wechat-login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
```

### 8.2 用户与首页

```http
GET /api/v1/users/me
PUT /api/v1/users/me/profile
GET /api/v1/home/overview
```

### 8.3 测评

```http
GET /api/v1/assessments
GET /api/v1/assessments/:id
POST /api/v1/assessment-sessions
GET /api/v1/assessment-sessions/:sessionId
PUT /api/v1/assessment-sessions/:sessionId/answers
POST /api/v1/assessment-sessions/:sessionId/submit
```

### 8.4 报告

```http
GET /api/v1/reports/latest
GET /api/v1/reports
GET /api/v1/reports/:id
GET /api/v1/reports/trend
```

### 8.5 资源与咨询

```http
GET /api/v1/resources
GET /api/v1/resources/:id
GET /api/v1/consultation/services
POST /api/v1/consultation/appointments
GET /api/v1/consultation/appointments
```

## 9. 关键业务流程

### 9.1 微信登录流程

1. 小程序调用 `uni.login` 获取 `code`。
2. 前端提交 `code` 到后端。
3. 后端调用微信接口换取 `openid` 和 `session_key`。
4. 后端创建或更新用户。
5. 后端签发 access token 和 refresh token。
6. 前端保存 token，并请求首页数据。

### 9.2 测评流程

1. 员工进入首页或测评中心。
2. 后端返回员工可参与的测评任务。
3. 员工开始或继续测评。
4. 后端创建或恢复测评 session。
5. 员工逐题作答。
6. 前端保存本地答题状态，并同步到后端。
7. 员工提交测评。
8. 后端计算报告。
9. 前端跳转完成页。
10. 员工查看个人报告。

### 9.3 报告生成流程

1. 查询本次测评所有答案。
2. 按维度汇总分数。
3. 计算标准化得分。
4. 生成综合指数。
5. 根据分数区间生成等级和建议。
6. 保存 `reports` 和 `report_dimensions`。
7. 清理相关缓存。

## 10. 隐私与安全要求

心理测评数据属于敏感数据，需要从第一版开始控制风险。

必须实现：

- HTTPS。
- JWT 鉴权。
- 企业数据隔离。
- 员工只能查看自己的报告。
- 管理端只能查看企业授权范围内的聚合数据。
- 个人报告默认不对企业管理员展示明细。
- 敏感接口记录审计日志。
- 数据库定期备份。

建议实现：

- 高风险报告只做预警，不直接暴露完整个人隐私。
- 报告访问记录审计。
- 后台管理端增加角色权限。
- 对手机号等敏感字段加密或脱敏展示。

## 11. 开发里程碑

### M1：项目骨架

目标：

- 初始化 `frontend` 和 `backend`。
- 后端完成 Gin 基础服务。
- 接入 MySQL 和 Redis。
- 完成健康检查。
- 建立基础配置和日志。

交付：

- 可启动的后端服务。
- 可运行的 uni-app 小程序骨架。
- Docker Compose 开发环境。

### M2：登录与首页

目标：

- 完成微信登录。
- 完成用户表。
- 完成首页接口。
- 前端实现首页 UI。

交付：

- 员工可登录。
- 首页能展示当前任务和个人状态摘要。

### M3：测评中心与答题

目标：

- 完成测评任务列表。
- 完成测评详情。
- 完成答题 session。
- 完成答案保存。
- 前端实现测评中心和答题页。

交付：

- 员工可以开始、继续并提交测评。

### M4：报告生成与报告页

目标：

- 完成报告计算。
- 完成报告数据表。
- 完成最新报告、历史报告、趋势接口。
- 前端实现个人报告页。

交付：

- 员工提交测评后可查看个人报告。

### M5：心理资源与咨询预约

目标：

- 完成心理资源列表和详情。
- 完成咨询服务列表。
- 完成预约接口。
- 前端实现资源页和咨询预约。

交付：

- 员工可以浏览资源并预约咨询服务。

### M6：安全、测试与部署

目标：

- 完成接口权限校验。
- 完成企业数据隔离。
- 完成关键单元测试和接口测试。
- 完成生产部署配置。

交付：

- 可部署上线的 MVP 版本。

## 12. 第一版 MVP 范围

第一版建议只做员工端闭环：

- 微信登录。
- 首页。
- 测评中心。
- 答题页。
- 完成页。
- 个人报告页。
- 心理资源页。

暂不做或简化：

- 完整企业后台。
- 复杂问卷配置器。
- 高级统计分析。
- 多租户计费。
- 即时聊天咨询。

## 13. 下一步执行顺序

1. 初始化前后端项目目录。
2. 编写 Docker Compose，启动 MySQL 和 Redis。
3. 创建后端 Gin 基础框架。
4. 创建 MySQL migration。
5. 实现微信登录和 JWT。
6. 实现首页接口和 mock 数据。
7. 搭建 uni-app 页面骨架和 TabBar。
8. 按 UI 逐页还原员工端页面。
9. 接入真实接口。
10. 完成测评提交和报告生成闭环。
