# StageA：Go 示例代码

> 本文件包含各数据类型的 Go 实现示例，基于 go-redis/v8

## 前置条件

```go
import (
    "context"
    "fmt"
    "time"
    
    "github.com/go-redis/redis/v8"
)

ctx := context.Background()
rdb := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})
defer rdb.Close()
```

## String 示例

```go
// SET
err := rdb.Set(ctx, "stagea:string:hello", "world", 0).Err()
if err != nil {
    panic(err)
}

// GET
val, err := rdb.Get(ctx, "stagea:string:hello").Result()
if err != nil {
    panic(err)
}
fmt.Println("String value:", val)

// INCR 计数器
err = rdb.Set(ctx, "stagea:counter", "0", 0).Err()
n, err := rdb.Incr(ctx, "stagea:counter").Result()
fmt.Println("Counter:", n)

// 带 TTL 的 SET
err = rdb.Set(ctx, "stagea:string:ttl", "ok", time.Minute*30).Err()
```

## Hash 示例

```go
// HSET 多个字段
err := rdb.HSet(ctx, "stagea:hash:user1", map[string]interface{}{
    "name": "alice",
    "age":  "30",
}).Err()

// HGET 单个字段
name, err := rdb.HGet(ctx, "stagea:hash:user1", "name").Result()

// HGETALL 获取所有字段
user, err := rdb.HGetAll(ctx, "stagea:hash:user1").Result()
fmt.Println("User:", user)

// HINCRBY 原子递增
rdb.HIncrBy(ctx, "stagea:hash:user1", "age", 1)
```

## List 示例

```go
// RPUSH 添加元素
err := rdb.RPush(ctx, "stagea:list:tasks", "task1", "task2", "task3").Err()

// LRANGE 获取范围
tasks, err := rdb.LRange(ctx, "stagea:list:tasks", 0, -1).Result()
fmt.Println("Tasks:", tasks)

// LPOP 弹出元素
task, err := rdb.LPop(ctx, "stagea:list:tasks").Result()
```

## Set 示例

```go
// SADD 添加成员
err := rdb.SAdd(ctx, "stagea:set:tags", "go", "redis", "golang", "redis").Err()

// SMEMBERS 获取所有成员
tags, err := rdb.SMembers(ctx, "stagea:set:tags").Result()
fmt.Println("Tags:", tags)

// SISMEMBER 检查成员
exists, err := rdb.SIsMember(ctx, "stagea:set:tags", "go").Result()
```

## ZSet 示例

```go
// ZADD 添加成员及分数
err := rdb.ZAdd(ctx, "stagea:leaderboard", &redis.Z{
    Score:  100,
    Member: "user1",
}).Err()

// ZINCRBY 增加分数
newScore, err := rdb.ZIncrBy(ctx, "stagea:leaderboard", 50, "user1").Result()

// ZREVRANGE 获取排名前几
top, err := rdb.ZRevRangeWithScores(ctx, "stagea:leaderboard", 0, 9).Result()
for _, z := range top {
    fmt.Println(z.Member, z.Score)
}
```

## HyperLogLog 示例

```go
// PFADD 添加访问者
err := rdb.PFAdd(ctx, "stagea:hll:uv", "user1", "user2", "user3").Err()

// PFCOUNT 获取基数估计
count, err := rdb.PFCount(ctx, "stagea:hll:uv").Result()
fmt.Println("UV:", count)
```

## Geo 示例

```go
// GEOADD 添加位置
err := rdb.GeoAdd(ctx, "stagea:geo:places", &redis.GeoLocation{
    Name:      "office",
    Longitude: 116.397428,
    Latitude:  39.90923,
}).Err()

// GEOPOS 获取位置坐标
pos, err := rdb.GeoPos(ctx, "stagea:geo:places", "office").Result()

// GEORADIUS 附近查询
locations, err := rdb.GeoRadius(ctx, "stagea:geo:places", 116.397428, 39.90923, &redis.GeoRadiusQuery{
    Radius:      10,
    Unit:        "km",
    WithCoord:   true,
    WithDist:    true,
}).Result()
for _, loc := range locations {
    fmt.Println(loc.Name, loc.Dist, loc.Coordinate)
}
```

## Pipeline 示例

```go
pipe := rdb.Pipeline()

incr := pipe.Incr(ctx, "stagea:pipe:counter")
set := pipe.Set(ctx, "stagea:pipe:key", "value", 0)
expire := pipe.Expire(ctx, "stagea:pipe:key", time.Hour)

_, err := pipe.Exec(ctx)
if err != nil {
    panic(err)
}

fmt.Println("Incr result:", incr.Val())
fmt.Println("Set result:", set.Val())
```

## 事务示例

```go
pipe := rdb.TxPipeline()
incr := pipe.Incr(ctx, "stagea:tx:counter")
set := pipe.Set(ctx, "stagea:tx:key", "tx_value", 0)

_, err := pipe.Exec(ctx)
if err != nil {
    panic(err)
}

fmt.Println("Tx Incr:", incr.Val())
```

---

## 注意事项

1. **Context 使用**：所有操作都需要传入 context.Context
2. **错误处理**：Redis 命令返回 error，需检查处理
3. **连接池**：NewClient 的 PoolSize 配置适合高并发场景
4. **Pipeline**：适合批量操作，减少网络往返
