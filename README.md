# Webhook 失败重放调度 API

## 项目简介

Webhook 失败重放调度 API 是一个纯后端服务，用于开放平台记录 Webhook 投递失败事件，根据失败原因、目标地址、签名状态和重试次数生成可重放队列，并避免重复通知开发者。

## 技术栈

- **语言**: Go 1.21+
- **框架**: Fiber v2.52
- **数据库**: SQLite
- **ORM**: GORM

## 项目结构

```
B00014/
├── src/
│   ├── main.go              # 应用入口
│   ├── api/
│   │   └── routes.go        # 路由配置
│   ├── config/
│   │   └── config.go        # 配置管理
│   ├── controllers/
│   │   ├── developer_app_controller.go
│   │   ├── delivery_event_controller.go
│   │   └── retry_policy_controller.go
│   ├── db/
│   │   └── db.go            # 数据库初始化和迁移
│   ├── dto/
│   │   ├── dto.go           # 请求/响应结构
│   │   └── pagination.go    # 分页参数
│   ├── models/
│   │   └── models.go        # 数据模型
│   ├── repositories/
│   │   ├── developer_app_repo.go
│   │   ├── delivery_event_repo.go
│   │   ├── replay_job_repo.go
│   │   └── retry_policy_repo.go
│   ├── seed/
│   │   └── seed_data.go    # 初始化数据 (40+ 条)
│   ├── services/
│   │   ├── developer_app_service.go
│   │   ├── delivery_event_service.go
│   │   ├── replay_job_service.go
│   │   └── failure_report_service.go
│   ├── middleware/
│   │   └── middleware.go   # 中间件
│   └── utils/
│       ├── utils.go         # 工具函数
│       ├── logger.go        # 日志
│       ├── validation.go    # 验证
│       └── time_helper.go   # 时间处理
├── tests/
│   ├── unit/               # 单元测试
│   ├── integration/        # 集成测试
│   └── fixtures/          # 测试数据
├── scripts/
│   ├── http_examples.sh    # curl 示例
│   └── reset_db.go        # 数据库重置脚本
├── go.mod
├── go.sum
└── README.md
```

## 核心实体

- **developer_app**: 开发者应用
- **webhook_subscription**: Webhook 订阅
- **delivery_event**: 投递事件
- **failure_reason**: 失败原因
- **replay_job**: 重放任务
- **signature_check**: 签名校验
- **retry_policy**: 重试策略
- **delivery_report**: 投递报告

## 领域规则

1. **签名校验失败的事件不能自动重放** - 签名校验失败的事件会被标记，不可自动重放
2. **目标地址连续失败超过阈值应进入冷却期** - 连续 5 次失败后进入 1 小时冷却期
3. **同一事件成功后不能重复重放** - 已成功投递的事件不可再次重放
4. **重放优先级根据事件类型、失败时长和客户等级计算** - payment.success > payment.failed > order.created > 其他

## 核心 API

### 构建重放队列
```
POST /api/v1/replay/jobs/build
```

### 标记重放结果
```
POST /api/v1/replay/jobs/{job_id}/mark-result
```

### 查询失败报告
```
GET /api/v1/reports/failures?app_id=xxx
```

## 完整 API 列表

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | / | 健康检查 |
| GET | /health | 健康检查 |
| POST | /api/v1/apps | 创建开发者应用 |
| GET | /api/v1/apps | 列表开发者应用 |
| GET | /api/v1/apps/:id | 获取开发者应用 |
| PUT | /api/v1/apps/:id | 更新开发者应用 |
| DELETE | /api/v1/apps/:id | 删除开发者应用 |
| POST | /api/v1/subscriptions | 创建 Webhook 订阅 |
| GET | /api/v1/subscriptions | 列表订阅 |
| GET | /api/v1/subscriptions/:id | 获取订阅 |
| GET | /api/v1/subscriptions/app/:app_id | 按应用获取订阅 |
| PUT | /api/v1/subscriptions/:id | 更新订阅 |
| DELETE | /api/v1/subscriptions/:id | 删除订阅 |
| POST | /api/v1/events | 创建投递事件 |
| GET | /api/v1/events | 列表投递事件 |
| GET | /api/v1/events/:id | 获取投递事件 |
| GET | /api/v1/events/app/:app_id | 按应用获取事件 |
| GET | /api/v1/events/failed/:app_id | 获取失败事件 |
| POST | /api/v1/replay/jobs/build | **构建重放队列** |
| POST | /api/v1/replay/jobs/:job_id/mark-result | **标记重放结果** |
| GET | /api/v1/replay/jobs | 列表重放任务 |
| GET | /api/v1/replay/jobs/:id | 获取重放任务 |
| GET | /api/v1/replay/jobs/app/:app_id | 按应用获取任务 |
| GET | /api/v1/reports/failures | **查询失败报告** |
| GET | /api/v1/reports/daily | 生成日报 |
| GET | /api/v1/reports | 列表报告 |
| GET | /api/v1/reports/:id | 获取报告 |
| POST | /api/v1/retry-policies | 创建重试策略 |
| GET | /api/v1/retry-policies | 列表重试策略 |
| GET | /api/v1/retry-policies/:id | 获取重试策略 |
| PUT | /api/v1/retry-policies/:id | 更新重试策略 |
| DELETE | /api/v1/retry-policies/:id | 删除重试策略 |
| GET | /api/v1/signature-checks | 列表签名校验 |
| GET | /api/v1/signature-checks/event/:event_id | 按事件获取签名校验 |

## 安装依赖

```bash
go mod tidy
```

## 初始化数据库

首次运行时会自动创建 SQLite 数据库文件并执行迁移：

```bash
mkdir -p data
```

## 启动服务

```bash
cd src
go run main.go
```

服务将在 `http://localhost:8080` 启动。

## 测试命令

```bash
# 运行所有测试
go test ./tests/...

# 运行单元测试
go test ./tests/unit/...

# 运行集成测试
go test ./tests/integration/...
```

## curl 测试示例

```bash
# 1. 健康检查
curl http://localhost:8080/health

# 2. 列表开发者应用
curl http://localhost:8080/api/v1/apps

# 3. 列表 Webhook 订阅
curl http://localhost:8080/api/v1/subscriptions

# 4. 列表投递事件
curl http://localhost:8080/api/v1/events

# 5. 获取失败事件
curl http://localhost:8080/api/v1/events/failed/app_a1b2c3d4

# 6. 构建重放队列 (核心 API)
curl -X POST http://localhost:8080/api/v1/replay/jobs/build \
  -H "Content-Type: application/json" \
  -d '{"event_ids":[],"priority":10}'

# 7. 标记重放结果 (核心 API)
curl -X POST http://localhost:8080/api/v1/replay/jobs/job_xxx/mark-result \
  -H "Content-Type: application/json" \
  -d '{"result":"success","error_message":""}'

# 8. 查询失败报告 (核心 API)
curl http://localhost:8080/api/v1/reports/failures?app_id=app_a1b2c3d4

# 9. 列表重放任务
curl http://localhost:8080/api/v1/replay/jobs

# 10. 列表重试策略
curl http://localhost:8080/api/v1/retry-policies

# 11. 列表签名校验
curl http://localhost:8080/api/v1/signature-checks
```

详细示例请参考 [scripts/http_examples.sh](scripts/http_examples.sh)

## Seed 数据说明

项目启动时会自动初始化以下数据：

- **3** 个重试策略 (default, aggressive, conservative)
- **10** 个失败原因 (NETWORK_ERROR, TIMEOUT, SERVER_ERROR 等)
- **8** 个开发者应用 (E-Commerce Platform, Payment Gateway 等)
- **8** 个 Webhook 订阅
- **20** 个投递事件 (包含已投递、失败、待处理状态)
- **5** 个重放任务
- **5** 个投递报告

共计 **50+** 条初始化数据。

## 重置数据库

```bash
go run scripts/reset_db.go
```

## 配置说明

可通过环境变量配置：

| 变量 | 默认值 | 描述 |
|------|--------|------|
| SERVER_PORT | 8080 | 服务端口 |
| DATABASE_PATH | ./data/webhook.db | 数据库路径 |
| MAX_RETRIES | 5 | 最大重试次数 |
| COOLDOWN_PERIOD | 3600 | 冷却期(秒) |
| BATCH_SIZE | 100 | 批处理大小 |

## 注意事项

- 本项目为纯后端项目，无认证鉴权
- 不依赖外部 API
- 不使用 Redis、Kafka 等中间件
- 使用 SQLite 作为数据库
