# StageA 运行与测试指引

## 运行步骤

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 确保 Redis 运行

```bash
# 使用 Docker 启动
docker run --name redis-study -p 6379:6379 redis:7-alpine

# 或本地安装后直接运行
redis-server
```

### 3. 运行 StageA 演示

```bash
go run ./StageA/Main.go
```

预期输出：
```
=== StageA: 核心数据类型演示 ===
String OK
Hash OK
List OK
Set OK
ZSet OK
HyperLogLog OK
Geo OK
Pipeline OK
```

## 测试

### 单元测试

```bash
go test ./StageA/... -v
```

### 运行单个示例

```bash
# 只运行 String 示例
go run -tags=string ./StageA/Main.go
```

## 常见问题

### Redis 连接失败
- 检查 Redis 是否启动：`redis-cli ping` 应返回 PONG
- 检查端口：默认 6379

### go-redis 版本问题
- 推荐使用 v8.x：`go get github.com/go-redis/redis/v8`
- 如使用 v9：导入路径改为 `github.com/redis/go-redis/v9`

### Go 版本过低
- 确保 Go 版本 >= 1.20：`go version`
