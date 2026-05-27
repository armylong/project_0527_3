# 投放预算节奏建议服务

广告投放 Pacing 建议 API 服务，根据广告计划预算、已消耗金额、剩余天数、目标 CPA、转化数量和素材可用状态，给出暂停、加速、维持或降速建议。

## 项目结构

```
pacing-service/
├── README.md
├── go.mod
├── go.sum
├── scripts/
│   ├── init.sh              # 初始化脚本
│   └── test_curl.sh         # CURL 测试示例
├── src/
│   ├── main.go              # 应用入口
│   ├── api/
│   │   └── routes.go        # 路由配置
│   ├── config/
│   │   └── config.go        # 配置管理
│   ├── controllers/
│   │   ├── campaign_controller.go
│   │   ├── budget_period_controller.go
│   │   ├── spend_record_controller.go
│   │   ├── conversion_record_controller.go
│   │   ├── creative_status_controller.go
│   │   ├── pacing_controller.go
│   │   └── daily_summary_controller.go
│   ├── services/
│   │   ├── campaign_service.go
│   │   ├── budget_period_service.go
│   │   ├── spend_record_service.go
│   │   ├── conversion_record_service.go
│   │   ├── creative_status_service.go
│   │   ├── pacing_service.go
│   │   └── daily_summary_service.go
│   ├── repositories/
│   │   ├── campaign_repository.go
│   │   ├── budget_period_repository.go
│   │   ├── spend_record_repository.go
│   │   ├── conversion_record_repository.go
│   │   ├── creative_status_repository.go
│   │   ├── pacing_rule_repository.go
│   │   ├── pacing_recommendation_repository.go
│   │   └── daily_summary_repository.go
│   ├── models/
│   │   └── models.go        # 数据模型
│   ├── dto/
│   │   └── dto.go           # 请求响应结构
│   ├── db/
│   │   └── db.go            # 数据库连接和迁移
│   ├── seed/
│   │   ├── main.go          # Seed 入口
│   │   └── seed.go          # 种子数据
│   └── utils/
│       └── utils.go         # 工具函数
├── tests/
│   ├── unit/
│   │   └── utils_test.go    # 工具函数单元测试
│   ├── integration/
│   │   └── api_test.go      # API 集成测试
│   └── http/
│       └── client_test.go   # HTTP 客户端测试
└── data/                     # SQLite 数据库目录
```

## 核心实体

| 实体 | 说明 |
|------|------|
| campaign | 广告计划 |
| budget_period | 预算周期 |
| spend_record | 消耗记录 |
| conversion_record | 转化记录 |
| creative_status | 素材状态 |
| pacing_rule | Pacing 规则 |
| pacing_recommendation | Pacing 建议 |
| daily_summary | 日报汇总 |

## 领域规则

1. **预算消耗进度高于时间进度时提示过快** - 当 `budget_progress > time_progress` 时，根据偏差程度建议 DECELERATE 或 MAINTAIN
2. **CPA 超标且转化不足时建议降速** - 当 `current_cpa > target_cpa` 且超标超过阈值时建议 DECELERATE
3. **素材不足时不建议加速** - 当活跃素材数少于阈值时，ACCELERATE 建议会被降级为 MAINTAIN
4. **接近周期末偏差权重上升** - 使用 `CalculateDeviationWeight` 函数动态调整建议置信度

## 安装依赖

```bash
go mod tidy
```

## 初始化数据

```bash
# 创建种子数据（40+条记录）
go run ./src/seed/main.go

# 重置并重新创建种子数据
go run ./src/seed/main.go reset
```

## 启动服务

```bash
# 默认端口 8080
go run ./src/main.go

# 自定义端口
SERVER_PORT=9000 go run ./src/main.go

# 自定义数据库路径
DB_PATH=./data/pacing.db go run ./src/main.go
```

## 运行测试

```bash
# 运行所有测试
go test ./tests/... -v

# 运行单元测试
go test ./tests/unit/... -v

# 运行集成测试
go test ./tests/integration/... -v

# 运行 HTTP 测试
go test ./tests/http/... -v
```

## 测试 API

```bash
# 使用 curl 测试
bash scripts/test_curl.sh

# 或手动测试
curl http://localhost:8080/health
```

## 核心 API

### Pacing 评估

```bash
# 评估单个计划的 Pacing
curl http://localhost:8080/pacing/evaluate/1
```

响应示例：
```json
{
  "campaign_id": 1,
  "recommendation": "建议维持当前节奏",
  "action": "MAINTAIN",
  "confidence": 0.5,
  "budget_progress": 45.5,
  "time_progress": 48.39,
  "current_cpa": 46.67,
  "target_cpa": 50,
  "total_spend": 45500,
  "total_budget": 100000,
  "total_conversions": 975,
  "remaining_days": 15,
  "creative_count": 5,
  "active_creatives": 4,
  "reasons": ["预算消耗进度(45.5%)略低于时间进度(48.39%)"]
}
```

### Pacing 建议列表

```bash
# 获取建议历史
curl http://localhost:8080/pacing/recommendations/1?limit=10
```

### 日报汇总

```bash
# 生成日报
curl -X POST "http://localhost:8080/summaries/daily/1?date=2026-05-15"

# 查询日报列表
curl "http://localhost:8080/summaries/daily/campaign/1?limit=30"

# 获取报告
curl "http://localhost:8080/summaries/daily/campaign/1/report"
```

## 完整 API 列表

### 计划 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /campaigns | 创建计划 |
| GET | /campaigns | 获取所有计划 |
| GET | /campaigns/:id | 获取单个计划 |
| PUT | /campaigns/:id | 更新计划 |
| DELETE | /campaigns/:id | 删除计划 |
| GET | /campaigns/:id/status | 获取计划状态 |

### 预算周期 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /budget-periods | 创建周期 |
| GET | /budget-periods/:id | 获取周期 |
| PUT | /budget-periods/:id | 更新周期 |
| DELETE | /budget-periods/:id | 删除周期 |
| GET | /budget-periods/campaign/:campaign_id | 获取计划的周期列表 |
| GET | /budget-periods/campaign/:campaign_id/current | 获取当前周期 |

### 消耗记录 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /spend-records | 导入消耗记录 |
| POST | /spend-records/batch | 批量导入消耗记录 |
| GET | /spend-records/:id | 获取消耗记录 |
| DELETE | /spend-records/:id | 删除消耗记录 |
| GET | /spend-records/campaign/:campaign_id | 获取计划的消耗记录 |
| GET | /spend-records/campaign/:campaign_id/total | 获取计划总消耗 |

### 转化记录 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /conversion-records | 导入转化记录 |
| POST | /conversion-records/batch | 批量导入转化记录 |
| GET | /conversion-records/:id | 获取转化记录 |
| DELETE | /conversion-records/:id | 删除转化记录 |
| GET | /conversion-records/campaign/:campaign_id | 获取计划的转化记录 |
| GET | /conversion-records/campaign/:campaign_id/total | 获取计划总转化数 |

### 素材状态 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /creative-statuses | 创建素材状态 |
| GET | /creative-statuses/:id | 获取素材状态 |
| PUT | /creative-statuses/:id | 更新素材状态 |
| DELETE | /creative-statuses/:id | 删除素材状态 |
| GET | /creative-statuses/campaign/:campaign_id | 获取计划的所有素材 |
| GET | /creative-statuses/campaign/:campaign_id/active | 获取计划的活跃素材 |
| GET | /creative-statuses/campaign/:campaign_id/count | 获取素材数量统计 |

### Pacing API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /pacing/evaluate/:campaign_id | **评估 Pacing（核心 API）** |
| GET | /pacing/recommendations/:campaign_id | **获取 Pacing 建议列表** |
| GET | /pacing/recommendations/:campaign_id/latest | 获取最新建议 |
| GET | /pacing/rules | 获取所有规则 |
| POST | /pacing/rules | 创建规则 |

### 日报汇总 API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /summaries/daily/:campaign_id | **生成日报（核心 API）** |
| POST | /summaries/daily | 批量生成所有计划日报 |
| GET | /summaries/daily/:id | 获取日报详情 |
| GET | /summaries/daily/campaign/:campaign_id | **获取日报列表** |
| GET | /summaries/daily/campaign/:campaign_id/latest | 获取最新日报 |
| GET | /summaries/daily/campaign/:campaign_id/report | **获取日报报告** |
| GET | /summaries/daily/query | 按日期范围查询日报 |

## 示例数据

Seed 数据包含以下测试数据：

- **10 个广告计划**: 618大促活动、618预热推广、新品首发、品牌曝光计划、618冲刺投放、日常销售促进、会员日活动、母亲节专题、父亲节预热、夏季清凉季
- **10 个预算周期**: 对应各计划
- **40+ 消耗记录**: 覆盖多个计划和多天
- **40+ 转化记录**: 覆盖多个计划和多天
- **30+ 素材状态**: 多种状态（active/inactive）
- **10 个 Pacing 规则**: 涵盖各种场景
- **27 条日报汇总**: 覆盖主要计划

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin Web Framework
- **数据库**: SQLite3
- **依赖管理**: Go Modules

## 禁止使用的技术

- 登录注册鉴权 token
- 外部 API
- Java
- Redis
- Kafka

## 数据重置

如果需要重置数据库（清除所有数据），运行：

```bash
go run ./src/seed/main.go reset
```

这将删除所有表数据并重新创建空表结构。
