package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

// ============ 缓存模式 ============

type Cache struct {
	Client *redis.Client
	TTL    time.Duration
}

func (c *Cache) GetWithCache(ctx context.Context, key string, fetch func() (string, error)) (string, error) {
	val, err := c.Client.Get(ctx, key).Result()
	switch err {
	case nil:
		return val, nil
	case redis.Nil:
		// miss
	default:
		return "", err
	}

	v, err := fetch()
	if err != nil {
		return "", err
	}
	_ = c.Client.Set(ctx, key, v, c.TTL).Err()
	return v, nil
}

// ============ 排行榜模式 ============

type Leaderboard struct {
	Client *redis.Client
	Key    string
}

func (lb *Leaderboard) AddScore(ctx context.Context, user string, score float64) error {
	return lb.Client.ZAdd(ctx, lb.Key, &redis.Z{Score: score, Member: user}).Err()
}

func (lb *Leaderboard) GetTop(ctx context.Context, n int64) ([]redis.Z, error) {
	return lb.Client.ZRevRangeWithScores(ctx, lb.Key, 0, n-1).Result()
}

func (lb *Leaderboard) GetRank(ctx context.Context, user string) (int64, error) {
	return lb.Client.ZRevRank(ctx, lb.Key, user).Result()
}

// ============ 限流模式 ============

const limiterLua = `
local cur = tonumber(redis.call('INCR', KEYS[1]))
if cur == 1 then
  redis.call('EXPIRE', KEYS[1], tonumber(ARGV[1]))
end
if cur > tonumber(ARGV[2]) then
  return 0
end
return 1
`

type Limiter struct {
	Client *redis.Client
	Window int64
	Limit  int64
}

func (l *Limiter) Allow(ctx context.Context, key string) (bool, error) {
	res, err := l.Client.Eval(ctx, limiterLua, []string{key}, l.Window, l.Limit).Int()
	if err != nil {
		return false, err
	}
	return res == 1, nil
}

// ============ UV 统计模式 ============

type UVStore struct {
	Client *redis.Client
}

func (u *UVStore) AddUV(ctx context.Context, key string, member string) error {
	return u.Client.PFAdd(ctx, key, member).Err()
}

func (u *UVStore) CountUV(ctx context.Context, key string) (int64, error) {
	return u.Client.PFCount(ctx, key).Result()
}

// ============ Geo 模式 ============

type GeoOps struct {
	Client *redis.Client
}

func (g *GeoOps) AddLocation(ctx context.Context, key string, longitude, latitude float64, name string) error {
	return g.Client.GeoAdd(ctx, key, &redis.GeoLocation{Name: name, Longitude: longitude, Latitude: latitude}).Err()
}

func (g *GeoOps) Nearby(ctx context.Context, key string, longitude, latitude float64, radius float64) ([]redis.GeoLocation, error) {
	q := &redis.GeoRadiusQuery{Radius: radius, Unit: "km", WithCoord: true, WithDist: true}
	return g.Client.GeoRadius(ctx, key, longitude, latitude, q).Result()
}

// ============ Main ============

func main() {
	ctx := context.Background()

	// 创建 Redis 客户端
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
		PoolSize: 10,
	})
	defer rdb.Close()

	// 测试连接
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}

	fmt.Println("=== StageD: 设计模式演示 ===")

	// 1. 缓存模式演示
	fmt.Println("\n--- 缓存模式 ---")
	cache := &Cache{Client: rdb, TTL: time.Minute * 10}
	result, err := cache.GetWithCache(ctx, "cache:test", func() (string, error) {
		return "fetched data", nil
	})
	if err != nil {
		log.Fatalf("缓存模式失败: %v", err)
	}
	fmt.Printf("缓存结果: %s\n", result)

	// 2. 排行榜模式演示
	fmt.Println("\n--- 排行榜模式 ---")
	lb := &Leaderboard{Client: rdb, Key: "leaderboard:game:001"}
	lb.AddScore(ctx, "user1", 100)
	lb.AddScore(ctx, "user2", 90)
	lb.AddScore(ctx, "user3", 80)
	top, _ := lb.GetTop(ctx, 3)
	for i, z := range top {
		fmt.Printf("Top %d: %s, 分数: %.0f\n", i+1, z.Member, z.Score)
	}
	rank, _ := lb.GetRank(ctx, "user1")
	fmt.Printf("user1 排名: %d\n", rank+1)

	// 3. 限流模式演示
	fmt.Println("\n--- 限流模式 ---")
	limiter := &Limiter{Client: rdb, Window: 60, Limit: 10}
	allowed, _ := limiter.Allow(ctx, "limiter:api:/test")
	fmt.Printf("限流测试: %v\n", allowed)

	// 4. UV 统计演示
	fmt.Println("\n--- UV 统计 ---")
	uv := &UVStore{Client: rdb}
	uv.AddUV(ctx, "hll:uv:2024-01-01", "user1")
	uv.AddUV(ctx, "hll:uv:2024-01-01", "user2")
	uv.AddUV(ctx, "hll:uv:2024-01-01", "user1") // 重复
	count, _ := uv.CountUV(ctx, "hll:uv:2024-01-01")
	fmt.Printf("UV 计数: %d\n", count)

	// 5. Geo 演示
	fmt.Println("\n--- Geo 模式 ---")
	geo := &GeoOps{Client: rdb}
	geo.AddLocation(ctx, "geo:places", 116.397428, 39.90923, "tiananmen")
	geo.AddLocation(ctx, "geo:places", 116.41009, 39.91323, "wangfujing")
	nearby, _ := geo.Nearby(ctx, "geo:places", 116.397428, 39.90923, 5)
	for _, loc := range nearby {
		fmt.Printf("附近: %s, 距离: %.2f km\n", loc.Name, loc.Dist)
	}

	fmt.Println("\n=== 所有模式演示完成 ===")
}
