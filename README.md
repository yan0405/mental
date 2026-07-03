# 心理测评小程序

企业员工心理健康测评小程序 MVP。

## 技术栈

- 前端：uni-app + Vue 3 + TypeScript + Pinia
- 后端：Golang + Gin
- 数据库：MySQL
- 缓存：Redis

## 目录

```text
frontend/        uni-app 小程序前端
backend/         Gin API 后端
backend/migrations/
                 MySQL 初始化 SQL
docker-compose.yml
                 本地 MySQL 和 Redis
PLAN.md          开发计划
```

## 前端运行

```bash
cd frontend
npm install
npm run dev:h5
```

浏览器打开终端输出的 H5 地址。

微信小程序预览：

```bash
cd frontend
npm run dev:mp-weixin
```

然后用微信开发者工具打开 `frontend/dist/dev/mp-weixin` 或 uni-app 输出目录。

## 后端运行

当前后端默认使用 mock 数据，不强制连接 MySQL/Redis。

```bash
cd backend
go mod download
go run ./cmd/server
```

健康检查：

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

## 启动 MySQL 和 Redis

```bash
docker compose up -d mysql redis
```

如需启用后端数据库连接，复制配置文件：

```bash
cp backend/configs/config.example.yaml backend/configs/config.yaml
```

然后把 `mysql.enabled` 和 `redis.enabled` 改为 `true`。

## 当前实现范围

- 首页
- 测评中心
- 答题页
- 完成页
- 个人报告页
- 历史报告页
- 心理资源页
- 资源详情页
- 咨询预约页
- 我的页
- Gin API mock 接口
- MySQL migration 初稿
# mental
