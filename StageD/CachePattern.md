# 缓存模式 (Cache Pattern)

## 设计要点

### 数据模型
- **Key**: 业务前缀 + 唯一标识，如 `cache:product:123`
- **Value**: 序列化后的数据（JSON/Proto）
- **TTL**: 热点键短 TTL (5-10min)，冷数据长 TTL (1h-1day)

### 核心策略

1. **Cache-Aside (旁路缓存)**
   - 读：先查缓存，未命中查数据库，写入缓存
   - 写：先写数据库，再删除缓存（而非更新）

2. **双写一致性**
   - 要求强一致性时使用
   - 成本较高，谨慎使用

3. **缓存穿透**
   - 布隆过滤器预过滤
   - 空值缓存（设置短 TTL）

4. **缓存击穿**
   - 互斥锁/分布式锁
   - 永不过期（逻辑过期）

5. **缓存雪崩**
   - 随机 TTL
   - 多级缓存
   - 熔断降级

## Go 实现骨架

```go
package stageD

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"
)

type Cache struct {
	Client *redis.Client
	TTL    time.Duration
}

type Fetcher func() (interface{}, error)

// GetWithCache 先尝试缓存，未命中则回源
func (c *Cache) GetWithCache(ctx context.Context, key string, fetcher Fetcher, dest interface{}) error {
	// 1. 尝试从缓存获取
	val, err := c.Client.Get(ctx, key).Result()
	if err == nil {
		// 命中缓存
		return json.Unmarshal([]byte(val), dest)
	}

	if err != redis.Nil {
		// Redis 出错，返回错误
		return err
	}

	// 2. 缓存未命中，回源获取
	data, err := fetcher()
	if err != nil {
		return err
	}

	// 3. 序列化并写回缓存
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if setErr := c.Client.Set(ctx, key, bytes, c.TTL).Err(); setErr != nil {
		// 写缓存失败，记录日志但不阻塞
		// log.Printf("写缓存失败: %v", setErr)
	}

	// 4. 返回数据
	bytes, _ = json.Marshal(data)
	return json.Unmarshal(bytes, dest)
}

// Delete 删除缓存
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.Client.Del(ctx, key).Err()
}
```

## 使用示例

```go
cache := &stageD.Cache{
    Client: rdb,
    TTL:    time.Minute * 10,
}

type Product struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Price int    `json:"price"`
}

var product Product
err := cache.GetWithCache(ctx, "cache:product:123", func() (interface{}, error) {
    // 这里模拟从数据库获取
    return &Product{ID: 123, Name: "iPhone", Price: 9999}, nil
}, &product)
```

## 面试回答模板

> **问题**: 如何设计一个缓存层？
> 
> **回答**: 
> 1. 使用 String 或 Hash 存储序列化后的数据
> 2. 键名用业务前缀+唯一ID，如 `cache:user:123`
> 3. TTL 设置为 10-30 分钟，热数据可以更短
> 4. 采用 Cache-Aside 模式：读先查缓存，未命中查数据库并写入缓存
> 5. 写操作先写数据库，再删除缓存（而非更新，避免并发问题）
> 6. 针对缓存穿透：布隆过滤器预过滤或空值缓存
> 7. 针对缓存击穿：使用互斥锁或逻辑过期
> 8. 缓存雪崩：TTL 随机化 + 多级缓存
