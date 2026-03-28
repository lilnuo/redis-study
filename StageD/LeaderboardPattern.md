# 排行榜模式 (Leaderboard Pattern)

## 设计要点

### 数据模型
- **数据结构**: ZSet (有序集合)
- **Key**: `leaderboard:game:{gameId}` 或 `leaderboard:global`
- **Member**: 用户 ID
- **Score**: 积分/分数

### 核心操作

1. **写入分数**: ZADD - 支持原子递增 ZINCRBY
2. **获取排名**: ZRANK (正序) / ZREVRANK (倒序)
3. **获取 Top N**: ZRANGE / ZREVRANGE
4. **分页查询**: ZRANGEBYSCORE / ZREVRANGEBYSCORE

### 考虑点

- **同分处理**: 按加入时间或用户 ID 排序
- **实时性**: 每次更新立即生效
- **历史排行**: 需要额外存储快照

## Go 实现骨架

```go
package stageD

import (
	"context"
	"errors"

	"github.com/go-redis/redis/v8"
)

type Leaderboard struct {
	Client *redis.Client
	Key    string
}

// AddScore 添加或更新用户分数
func (lb *Leaderboard) AddScore(ctx context.Context, userID string, score float64) error {
	return lb.Client.ZAdd(ctx, lb.Key, &redis.Z{
		Score:  score,
		Member: userID,
	}).Err()
}

// IncrScore 增加用户分数
func (lb *Leaderboard) IncrScore(ctx context.Context, userID string, delta float64) (float64, error) {
	return lb.Client.ZIncrBy(ctx, lb.Key, delta, userID).Result()
}

// GetRank 获取用户排名 (0-based, 分数从高到低)
func (lb *Leaderboard) GetRank(ctx context.Context, userID string) (int64, error) {
	rank, err := lb.Client.ZRevRank(ctx, lb.Key, userID).Result()
	if err == redis.Nil {
		return -1, errors.New("用户不存在")
	}
	return rank, err
}

// GetScore 获取用户分数
func (lb *Leaderboard) GetScore(ctx context.Context, userID string) (float64, error) {
	return lb.Client.ZScore(ctx, lb.Key, userID).Result()
}

// GetTop 获取 Top N 用户
func (lb *Leaderboard) GetTop(ctx context.Context, n int64) ([]redis.Z, error) {
	return lb.Client.ZRevRangeWithScores(ctx, lb.Key, 0, n-1).Result()
}

// GetPage 分页获取排行榜
func (lb *Leaderboard) GetPage(ctx context.Context, page, pageSize int) ([]redis.Z, error) {
	start := int64((page - 1) * pageSize)
	end := start + int64(pageSize) - 1
	return lb.Client.ZRevRangeWithScores(ctx, lb.Key, start, end).Result()
}

// GetRankWithScore 获取排名及分数
func (lb *Leaderboard) GetRankWithScore(ctx context.Context, userID string) (rank int64, score float64, err error) {
	rank, err = lb.Client.ZRevRank(ctx, lb.Key, userID).Result()
	if err != nil {
		return -1, 0, err
	}
	score, err = lb.Client.ZScore(ctx, lb.Key, userID).Result()
	return rank, score, err
}

// RemoveUser 移除用户
func (lb *Leaderboard) RemoveUser(ctx context.Context, userID string) error {
	return lb.Client.ZRem(ctx, lb.Key, userID).Err()
}

// GetRankRange 获取指定分数范围的排名
func (lb *Leaderboard) GetRankRange(ctx context.Context, minScore, maxScore float64) ([]redis.Z, error) {
	return lb.Client.ZRevRangeByScoreWithScores(ctx, lb.Key, &redis.ZRangeBy{
		Min:    "",
		Max:    "",
		Min:    float64ToString(minScore),
		Max:    float64ToString(maxScore),
	}).Result()
}

func float64ToString(f float64) string {
	return ""
}
```

简化版（去除错误处理细节）:

```go
package stageD

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type SimpleLeaderboard struct {
	Client *redis.Client
	Key    string
}

// AddScore 添加分数
func (l *SimpleLeaderboard) AddScore(ctx context.Context, user string, score float64) error {
	return l.Client.ZAdd(ctx, l.Key, &redis.Z{Score: score, Member: user}).Err()
}

// GetTop 获取前 N 名
func (l *SimpleLeaderboard) GetTop(ctx context.Context, n int64) ([]redis.Z, error) {
	return l.Client.ZRevRangeWithScores(ctx, l.Key, 0, n-1).Result()
}

// GetRank 获取用户排名 (0-based)
func (l *SimpleLeaderboard) GetRank(ctx context.Context, user string) (int64, error) {
	return l.Client.ZRevRank(ctx, l.Key, user).Result()
}
```

## 使用示例

```go
lb := &stageD.SimpleLeaderboard{
    Client: rdb,
    Key:    "leaderboard:game:001",
}

// 添加分数
lb.AddScore(ctx, "user1", 100)
lb.AddScore(ctx, "user2", 90)
lb.AddScore(ctx, "user3", 80)

// 获取 Top 3
top, _ := lb.GetTop(ctx, 3)
for i, z := range top {
    fmt.Printf("第%d名: %s, 分数: %.0f\n", i+1, z.Member, z.Score)
}

// 获取 user1 的排名
rank, _ := lb.GetRank(ctx, "user1")
fmt.Printf("user1 排名: %d\n", rank+1)
```

## 面试回答模板

> **问题**: 如何实现一个排行榜？
> 
> **回答**:
> 1. 使用 Redis ZSet，有序集合天然支持按分数排序
> 2. 键名设计：`leaderboard:{业务线}:{游戏ID}`
> 3. ZADD 添加分数，ZINCRBY 原子递增
> 4. ZREVRANGE 获取 Top N，ZREVRANK 获取用户排名
> 5. 分页用 ZREVRANGEBYSCORE 按分数区间分页
> 6. 同分情况：ZSet 按 member 字典序排序，可作为二次排序依据
> 7. 大规模场景：考虑 Redis Cluster，使用哈希标签保证同一排行榜数据在同分片
