# 限流模式 (Limiter Pattern)

## 设计要点

### 常见限流算法

1. **固定窗口**
   - 简单，但边界有突刺问题

2. **滑动窗口**
   - 更平滑，但实现稍复杂

3. **令牌桶**
   - 支持突发流量

4. **漏桶**
   - 流量更平滑

### Redis 实现方式

- **String + EXPIRE**: 简单固定窗口
- **Lua 脚本**: 保证原子性，实现滑动窗口
- **有序集合 (ZSet)**: 滑动窗口精确控制

## Lua 脚本实现 (固定窗口)

```go
package stageD

import (
	"context"

	"github.com/go-redis/redis/v8"
)

// 固定窗口限流 Lua 脚本
const fixedWindowLua = `
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])

local current = tonumber(redis.call('INCR', key))
if current == 1 then
    redis.call('EXPIRE', key, window)
end

if current > limit then
    return 0
end
return 1
`

type FixedWindowLimiter struct {
	Client *redis.Client
	Limit  int64   // 窗口内最大请求数
	Window int64   // 窗口大小（秒）
	Key    string  // 限流键前缀
}

// Allow 检查是否允许通过
func (l *FixedWindowLimiter) Allow(ctx context.Context, identifier string) (bool, error) {
	key := l.Key + ":" + identifier
	res, err := l.Client.Eval(ctx, fixedWindowLua, []string{key}, l.Limit, l.Window).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}
```

## Lua 脚本实现 (滑动窗口)

```go
// 滑动窗口限流 Lua 脚本
const slidingWindowLua = `
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local earliest = now - window

-- 移除窗口外的请求记录
redis.call('ZREMRANGEBYSCORE', key, '-inf', earliest)

-- 获取当前请求数
local current = redis.call('ZCARD', key)

if current < limit then
    -- 添加新请求记录
    redis.call('ZADD', key, now, now .. math.random())
    return 1
end

return 0
`

type SlidingWindowLimiter struct {
	Client *redis.Client
	Limit  int64
	Window int64
	Key    string
}

func (l *SlidingWindowLimiter) Allow(ctx context.Context) (bool, error) {
	key := l.Key
	now := time.Now().Unix()
	res, err := l.Client.Eval(ctx, slidingWindowLua, []string{key}, l.Limit, l.Window, now).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}
```

## 简化实现 (计数器)

```go
package stageD

import (
	"context"
	"errors"
	"time"

	"github.com/go-redis/redis/v8"
)

type Limiter struct {
	Client *redis.Client
}

const (
	// 简单限流键前缀
	limiterKeyPrefix = "limiter:"
)

// 简单限流：每秒/每分钟允许 N 次请求
func (l *Limiter) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	fullKey := limiterKeyPrefix + key

	// 原子递增
	count, err := l.Client.Incr(ctx, fullKey).Result()
	if err != nil {
		return false, err
	}

	// 第一次设置过期时间
	if count == 1 {
		l.Client.Expire(ctx, fullKey, window)
	}

	// 判断是否超限
	if count > limit {
		return false, nil
	}

	return true, nil
}

// 获取剩余可用次数
func (l *Limiter) Remaining(ctx context.Context, key string, limit int64) (int64, error) {
	fullKey := limiterKeyPrefix + key
	count, err := l.Client.Get(ctx, fullKey).Int64()
	if err == redis.Nil {
		return limit, nil
	}
	if err != nil {
		return 0, err
	}
	remaining := limit - count
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}
```

## 使用示例

```go
limiter := &stageD.Limiter{Client: rdb}

// 每秒最多 10 次请求
allowed, err := limiter.Allow(ctx, "api:login", 10, time.Second)
if err != nil {
    log.Fatal(err)
}
if !allowed {
    http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
    return
}

// 获取剩余次数
remaining, _ := limiter.Remaining(ctx, "api:login", 10)
fmt.Printf("剩余可用次数: %d\n", remaining)
```

## 面试回答模板

> **问题**: 如何实现接口限流？
> 
> **回答**:
> 1. 常用算法：固定窗口、滑动窗口、令牌桶、漏桶
> 2. Redis 实现：String 计数器 + TTL，或 Lua 脚本保证原子性
> 3. 键设计：`limiter:{接口名}:{用户ID}`，方便按接口或用户限流
> 4. 窗口选择：根据业务场景（秒级/分钟级/小时级）
> 5. 分布式场景：Redis 作为中心存储，保证多实例一致性
> 6. 进阶：滑动窗口更平滑，Lua 脚本保证原子性避免超卖
> 
> **注意事项**:
> - 边界问题：固定窗口有突刺，滑动窗口更平滑但实现复杂
> - 性能：Lua 脚本减少网络往返
> - 监控：记录被限流次数，便于容量规划
