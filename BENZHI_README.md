# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0006`
- 项目名称：种子萌发试验记录服务
- 项目说明：种子萌发试验记录服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0006:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0006:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0006:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 种子萌发试验记录服务

本项目是一个基于 Go 标准库的种子萌发试验记录服务，提供 HTTP JSON API，用于登记种子批次、创建重复试验组、按观察日记录已萌发数量、结束试验并计算萌发率。

## 功能特性

- 登记种子批次
- 创建重复试验组（指定投放种子数）
- 按观察日记录已萌发数量（累计值）
- 结束试验组
- 计算单个试验组的萌发率
- 计算批次的汇总萌发率（仅统计已结束的试验组）
- 约束校验：同一天同一组只能有一条记录、累计萌发数不能下降、不能超过投放种子数、结束后不能追加观察
- 内存存储，无外部依赖
- 可注入时钟，便于测试
- 完整的单元测试覆盖

## 项目结构

```
.
├── cmd/
│   └── seedlab/
│       └── main.go          # 服务入口
├── internal/
│   ├── clock/
│   │   └── clock.go         # 可注入时钟接口
│   ├── domain/
│   │   └── model.go         # 领域模型
│   ├── httpapi/
│   │   ├── handler.go       # HTTP 处理函数
│   │   └── handler_test.go  # HTTP 层测试
│   ├── service/
│   │   ├── service.go       # 业务逻辑
│   │   └── service_test.go  # 业务层测试
│   └── storage/
│       └── memory/
│           ├── store.go     # 内存存储实现
│           └── store_test.go # 存储层测试
├── go.mod
└── README.md
```

## API 接口

所有接口均返回 JSON。

### 创建批次

**POST** `/api/batches`

请求体：
```json
{
  "name": "小麦-2025-春",
  "seed_type": "小麦"
}
```

响应：
```json
{
  "id": "批次ID",
  "name": "小麦-2025-春",
  "seed_type": "小麦",
  "created_at": "2025-01-01T00:00:00Z"
}
```

### 列出所有批次

**GET** `/api/batches`

响应为批次数组，每个批次包含汇总信息（仅统计已结束试验组）。

### 创建重复试验组

**POST** `/api/batches/{batchID}/replicates`

请求体：
```json
{
  "seeds_planted": 100
}
```

响应包含试验组 ID、批次 ID、投放种子数、创建时间、是否已结束。

### 列出某批次的所有试验组

**GET** `/api/batches/{batchID}/replicates`

### 添加观察记录

**POST** `/api/replicates/{repID}/observations`

请求体：
```json
{
  "date": "2025-05-01",
  "germinated_count": 80
}
```

校验规则：
- 同一天不能重复记录
- 累计萌发数不能小于上一条记录
- 累计萌发数不能超过投放种子数
- 已结束的试验组不能添加观察

### 结束试验组

**POST** `/api/replicates/{repID}/finish`

结束后不再允许添加观察记录。

### 获取试验组详情

**GET** `/api/replicates/{repID}`

返回试验组信息、所有观察记录、萌发率。

### 获取批次汇总

**GET** `/api/batches/{batchID}/summary`

返回批次信息、已结束试验组数量、总投放种子数、总已萌发数、汇总萌发率。

## 运行与测试

### 运行服务

```bash
go run ./cmd/seedlab
```

默认监听 `:8080`。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 设计说明

- 使用标准库 `net/http` 和 `encoding/json`
- 存储使用内存 map，通过互斥锁保证并发安全
- 时钟注入通过 `internal/clock` 包实现，默认使用真实时钟，测试中可替换为固定时钟
- 业务逻辑集中在 `internal/service`，HTTP 层只负责请求解析和响应序列化
- 领域模型定义在 `internal/domain`，存储接口和实现在 `internal/storage/memory`

## 许可证

本项目仅用于演示目的。
