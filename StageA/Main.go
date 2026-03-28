package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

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

	fmt.Println("=== StageA: 核心数据类型演示 ===")

	// String 示例
	if err := demoString(ctx, rdb); err != nil {
		log.Fatalf("String 示例失败: %v", err)
	}
	fmt.Println("String OK")

	// Hash 示例
	if err := demoHash(ctx, rdb); err != nil {
		log.Fatalf("Hash 示例失败: %v", err)
	}
	fmt.Println("Hash OK")

	// List 示例
	if err := demoList(ctx, rdb); err != nil {
		log.Fatalf("List 示例失败: %v", err)
	}
	fmt.Println("List OK")

	// Set 示例
	if err := demoSet(ctx, rdb); err != nil {
		log.Fatalf("Set 示例失败: %v", err)
	}
	fmt.Println("Set OK")

	// ZSet 示例
	if err := demoZSet(ctx, rdb); err != nil {
		log.Fatalf("ZSet 示例失败: %v", err)
	}
	fmt.Println("ZSet OK")

	// HyperLogLog 示例
	if err := demoHyperLogLog(ctx, rdb); err != nil {
		log.Fatalf("HyperLogLog 示例失败: %v", err)
	}
	fmt.Println("HyperLogLog OK")

	// Geo 示例
	if err := demoGeo(ctx, rdb); err != nil {
		log.Fatalf("Geo 示例失败: %v", err)
	}
	fmt.Println("Geo OK")

	// Pipeline 示例
	if err := demoPipeline(ctx, rdb); err != nil {
		log.Fatalf("Pipeline 示例失败: %v", err)
	}
	fmt.Println("Pipeline OK")

	fmt.Println("\n所有示例执行完成!")
}

// String 演示
func demoString(ctx context.Context, rdb *redis.Client) error {
	// SET/GET
	if err := rdb.Set(ctx, "stagea:string:hello", "world", 0).Err(); err != nil {
		return err
	}
	val, err := rdb.Get(ctx, "stagea:string:hello").Result()
	if err != nil {
		return err
	}
	if val != "world" {
		return fmt.Errorf("String 值不匹配: %s", val)
	}

	// INCR 计数器
	rdb.Set(ctx, "stagea:counter", "0", 0)
	incr, err := rdb.Incr(ctx, "stagea:counter").Result()
	if err != nil {
		return err
	}
	if incr != 1 {
		return fmt.Errorf("计数器 increment 失败: %d", incr)
	}

	// 带 TTL
	return rdb.Set(ctx, "stagea:string:ttl", "ok", time.Minute*30).Err()
}

// Hash 演示
func demoHash(ctx context.Context, rdb *redis.Client) error {
	// HSET
	if err := rdb.HSet(ctx, "stagea:hash:user1", "name", "alice", "age", "30").Err(); err != nil {
		return err
	}

	// HGET
	name, err := rdb.HGet(ctx, "stagea:hash:user1", "name").Result()
	if err != nil {
		return err
	}
	if name != "alice" {
		return fmt.Errorf("Hash name 不匹配: %s", name)
	}

	// HGETALL
	user, err := rdb.HGetAll(ctx, "stagea:hash:user1").Result()
	if err != nil {
		return err
	}
	if user["name"] != "alice" || user["age"] != "30" {
		return fmt.Errorf("Hash 数据不匹配: %v", user)
	}

	// HINCRBY
	rdb.HIncrBy(ctx, "stagea:hash:user1", "age", 1)
	age, _ := rdb.HGet(ctx, "stagea:hash:user1", "age").Int()
	if age != 31 {
		return fmt.Errorf("HINCRBY 失败: %d", age)
	}

	return nil
}

// List 演示
func demoList(ctx context.Context, rdb *redis.Client) error {
	// RPUSH
	if err := rdb.RPush(ctx, "stagea:list:tasks", "task1", "task2", "task3").Err(); err != nil {
		return err
	}

	// LRANGE
	tasks, err := rdb.LRange(ctx, "stagea:list:tasks", 0, -1).Result()
	if err != nil {
		return err
	}
	if len(tasks) != 3 {
		return fmt.Errorf("List 长度不匹配: %d", len(tasks))
	}

	// LPOP
	task, err := rdb.LPop(ctx, "stagea:list:tasks").Result()
	if err != nil {
		return err
	}
	if task != "task1" {
		return fmt.Errorf("LPOP 结果不匹配: %s", task)
	}

	return nil
}

// Set 演示
func demoSet(ctx context.Context, rdb *redis.Client) error {
	// SADD
	if err := rdb.SAdd(ctx, "stagea:set:tags", "go", "redis", "golang").Err(); err != nil {
		return err
	}

	// SMEMBERS
	tags, err := rdb.SMembers(ctx, "stagea:set:tags").Result()
	if err != nil {
		return err
	}
	if len(tags) != 3 {
		return fmt.Errorf("Set 大小不匹配: %d", len(tags))
	}

	// SISMEMBER
	exists, err := rdb.SIsMember(ctx, "stagea:set:tags", "go").Result()
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("SISMEMBER 返回 false")
	}

	return nil
}

// ZSet 演示
func demoZSet(ctx context.Context, rdb *redis.Client) error {
	// ZADD
	if err := rdb.ZAdd(ctx, "stagea:leaderboard",
		&redis.Z{Score: 100, Member: "user1"},
		&redis.Z{Score: 90, Member: "user2"},
		&redis.Z{Score: 80, Member: "user3"},
	).Err(); err != nil {
		return err
	}

	// ZREVRANGE
	top, err := rdb.ZRevRangeWithScores(ctx, "stagea:leaderboard", 0, 2).Result()
	if err != nil {
		return err
	}
	if len(top) != 3 {
		return fmt.Errorf("ZSet 大小不匹配: %d", len(top))
	}
	if top[0].Member != "user1" {
		return fmt.Errorf("排名第一不是 user1")
	}

	// ZINCRBY
	newScore, err := rdb.ZIncrBy(ctx, "stagea:leaderboard", 50, "user1").Result()
	if err != nil {
		return err
	}
	if newScore != 150 {
		return fmt.Errorf("ZINCRBY 失败: %f", newScore)
	}

	return nil
}

// HyperLogLog 演示
func demoHyperLogLog(ctx context.Context, rdb *redis.Client) error {
	// PFADD
	if err := rdb.PFAdd(ctx, "stagea:hll:uv", "user1", "user2", "user3").Err(); err != nil {
		return err
	}

	// PFCOUNT
	count, err := rdb.PFCount(ctx, "stagea:hll:uv").Result()
	if err != nil {
		return err
	}
	if count != 3 {
		return fmt.Errorf("HyperLogLog 计数不匹配: %d", count)
	}

	return nil
}

// Geo 演示
func demoGeo(ctx context.Context, rdb *redis.Client) error {
	// GEOADD - 添加位置 (天安门广场坐标)
	if err := rdb.GeoAdd(ctx, "stagea:geo:places",
		&redis.GeoLocation{Name: "tiananmen", Longitude: 116.397428, Latitude: 39.90923},
		&redis.GeoLocation{Name: "wangfujing", Longitude: 116.41009, Latitude: 39.91323},
	).Err(); err != nil {
		return err
	}

	// GEOPOS
	pos, err := rdb.GeoPos(ctx, "stagea:geo:places", "tiananmen").Result()
	if err != nil {
		return err
	}
	if len(pos) != 1 || pos[0] == nil {
		return fmt.Errorf("GEOPOS 返回为空")
	}

	// GEORADIUS - 查询附近 10km 内的地点
	locations, err := rdb.GeoRadius(ctx, "stagea:geo:places", 116.397428, 39.90923, &redis.GeoRadiusQuery{
		Radius:    10,
		Unit:      "km",
		WithCoord: true,
		WithDist:  true,
	}).Result()
	if err != nil {
		return err
	}
	if len(locations) < 1 {
		return fmt.Errorf("GEORADIUS 返回为空")
	}

	return nil
}

// Pipeline 演示
func demoPipeline(ctx context.Context, rdb *redis.Client) error {
	pipe := rdb.Pipeline()

	incr := pipe.Incr(ctx, "stagea:pipe:counter")
	set := pipe.Set(ctx, "stagea:pipe:key", "value", 0)
	expire := pipe.Expire(ctx, "stagea:pipe:key", time.Hour)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	if incr.Val() != 1 {
		return fmt.Errorf("Pipeline INCR 结果不匹配")
	}
	if set.Err() != nil {
		return fmt.Errorf("Pipeline SET 失败: %v", set.Err())
	}
	if !expire.Val() {
		return fmt.Errorf("Pipeline EXPIRE 失败")
	}

	// 清理测试数据
	rdb.Del(ctx, "stagea:pipe:counter", "stagea:pipe:key")

	return nil
}
