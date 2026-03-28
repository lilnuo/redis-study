# UV 统计模式 (UV Pattern)

## 设计要点

### 数据结构
- **HyperLogLog (HLL)**: 用于基数估计，内存占用极低 (12KB)
- **适用场景**: 大量数据的去重计数，如日活 (DAU)、UV、访问量

### 核心操作
- **PFADD**: 添加元素
- **PFCOUNT**: 获取基数估计
- **PFMERGE**: 合并多个 HLL

### 特点
- 优点：内存占用极低（每个 key 12KB），可统计 2^64 个元素
- 缺点：有误差（标准误差约为 0.81%）
- 适用：对精度要求不高的去重场景

## Go 实现骨架

```go
package stageD

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type UVStore struct {
	Client *redis.Client
}

// Add 添加访问记录
func (u *UVStore) Add(ctx context.Context, key string, members ...interface{}) error {
	return u.Client.PFAdd(ctx, key, members...).Err()
}

// Count 获取 UV（去重后的访问人数）
func (u *UVStore) Count(ctx context.Context, keys ...string) (int64, error) {
	return u.Client.PFCount(ctx, keys...).Result()
}

// Merge 合并多个 HLL
func (u *UVStore) Merge(ctx context.Context, dest string, keys ...string) error {
	return u.Client.PFMerge(ctx, dest, keys...).Err()
}
```

## 实际使用场景

### 1. 简单日活统计

```go
uv := &stageD.UVStore{Client: rdb}

// 用户访问时添加
uv.Add(ctx, "hll:uv:daily:2024-01-01", "user_123")

// 获取当天 UV
count, _ := uv.Count(ctx, "hll:uv:daily:2024-01-01")
fmt.Printf("今日 UV: %d\n", count)
```

### 2. 按时段汇总

```go
// 每小时创建一个 HLL key
hour := time.Now().Format("2006-01-02-15")
uv.Add(ctx, "hll:uv:hourly:"+hour, "user_123", "user_456")

// 合并多小时数据得到全天 UV
uv.Merge(ctx, "hll:uv:daily:2024-01-01", 
    "hll:uv:hourly:2024-01-01-00",
    "hll:uv:hourly:2024-01-01-01",
    // ... 更多小时
)

total, _ := uv.Count(ctx, "hll:uv:daily:2024-01-01")
fmt.Printf("今日 UV: %d\n", total)
```

### 3. 多维度 UV 统计

```go
// 按渠道统计 UV
uv.Add(ctx, "hll:uv:channel:ios", "user_123")
uv.Add(ctx, "hll:uv:channel:android", "user_123")

// 各渠道 UV
iosUV, _ := uv.Count(ctx, "hll:uv:channel:ios")
androidUV, _ := uv.Count(ctx, "hll:uv:channel:android")

// 合并所有渠道得到总 UV
uv.Merge(ctx, "hll:uv:total", 
    "hll:uv:channel:ios", 
    "hll:uv:channel:android")
totalUV, _ := uv.Count(ctx, "hll:uv:total")
```

## 面试回答模板

> **问题**: 如何统计系统的日活 (DAUV/UV)？
> 
> **回答**:
> 1. 使用 Redis HyperLogLog，内存占用仅 12KB，可处理 2^64 个用户
> 2. 键设计：`hll:uv:daily:{日期}` 或 `hll:uv:hourly:{日期-小时}`
> 3. 用户访问时 PFADD 用户 ID
> 4. 定时任务合并小时 HLL 得到日活：PFMERGE + PFCOUNT
> 5. 误差约 0.81%，对业务影响可接受
> 
> **对比方案**:
> - Set：准确但内存占用大
> - 数据库 COUNT(DISTINCT)：性能差
> - HyperLogLog：内存低、性能好、有误差

---

## 注意事项

1. **误差接受度**：HLL 有约 0.81% 误差，适合大数据量场景
2. **内存**：每个 HLL key 仅占用 12KB
3. **不宜用于精确去重**：需要精确值的场景用 Set
4. **及时清理**：按日期/业务周期清理过期 HLL keys
