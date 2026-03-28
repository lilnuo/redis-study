# 就近定位模式 (Geo Pattern)

## 设计要点

### 数据结构
- **Geo**: 基于 ZSet 实现，存储经纬度信息
- **存储方式**: 内部使用 zset (score = 经纬度编码值)

### 核心操作
- **GEOADD**: 添加位置
- **GEOPOS**: 获取位置坐标
- **GEODIST**: 计算两点距离
- **GEORADIUS**: 查询附近地点
- **GEORADIUSBYMEMBER**: 相对某地点查询附近

### 单位
- **m**: 米
- **km**: 公里
- **mi**: 英里
- **ft**: 英尺

## Go 实现骨架

```go
package stageD

import (
	"context"

	"github.com/go-redis/redis/v8"
)

type GeoOps struct {
	Client *redis.Client
}

// AddLocation 添加位置
func (g *GeoOps) AddLocation(ctx context.Context, key string, locations ...redis.GeoLocation) error {
	return g.Client.GeoAdd(ctx, key, locations...).Err()
}

// GetPosition 获取位置坐标
func (g *GeoOps) GetPosition(ctx context.Context, key string, members ...string) ([]redis.GeoPos, error) {
	return g.Client.GeoPos(ctx, key, members...).Result()
}

// GetDistance 计算两点距离
func (g *GeoOps) GetDistance(ctx context.Context, key, member1, member2 string, unit string) (float64, error) {
	return g.Client.GeoDist(ctx, key, member1, member2, unit).Result()
}

// Nearby 查询附近地点
func (g *GeoOps) Nearby(ctx context.Context, key string, longitude, latitude float64, query *redis.GeoRadiusQuery) ([]redis.GeoLocation, error) {
	return g.Client.GeoRadius(ctx, key, longitude, latitude, query).Result()
}

// NearbyByMember 相对某地点查询附近
func (g *GeoOps) NearbyByMember(ctx context.Context, key, member string, query *redis.GeoRadiusQuery) ([]redis.GeoLocation, error) {
	return g.Client.GeoRadiusByMember(ctx, key, member, query).Result()
}
```

## 使用示例

### 1. 添加地点

```go
geo := &stageD.GeoOps{Client: rdb}

// 添加多个地点
locations := []redis.GeoLocation{
    {Name: "天安门", Longitude: 116.397428, Latitude: 39.90923},
    {Name: "故宫", Longitude: 116.397496, Latitude: 39.90937},
    {Name: "王府井", Longitude: 116.41009, Latitude: 39.91323},
    {Name: "望京", Longitude: 116.48318, Latitude: 39.93888},
}
err := geo.AddLocation(ctx, "geo:places:beijing", locations...)
```

### 2. 获取坐标

```go
pos, _ := geo.GetPosition(ctx, "geo:places:beijing", "天安门")
if len(pos) > 0 && pos[0] != nil {
    fmt.Printf("天安门坐标: %.6f, %.6f\n", pos[0].Longitude, pos[0].Latitude)
}
```

### 3. 计算距离

```go
dist, _ := geo.GetDistance(ctx, "geo:places:beijing", "天安门", "王府井", "km")
fmt.Printf("天安门到王府井距离: %.2f km\n", dist)
```

### 4. 查询附近

```go
query := &redis.GeoRadiusQuery{
    Radius:     5,      // 5 公里
    Unit:        "km",
    WithCoord:   true,   // 返回坐标
    WithDist:    true,   // 返回距离
    Count:       10,     // 返回前 10 个
    Sort:        "ASC",  // 按距离排序
}

nearby, _ := geo.Nearby(ctx, "geo:places:beijing", 116.397428, 39.90923, query)
for _, loc := range nearby {
    fmt.Printf("名称: %s, 距离: %.2f km\n", loc.Name, loc.Dist)
}
```

### 5. 基于某地点查询附近

```go
query := &redis.GeoRadiusQuery{
    Radius:   3,
    Unit:     "km",
    WithDist: true,
}

nearby, _ := geo.NearbyByMember(ctx, "geo:places:beijing", "天安门", query)
for _, loc := range nearby {
    fmt.Printf("附近: %s (%.2f km)\n", loc.Name, loc.Dist)
}
```

## 面试回答模板

> **问题**: 如何实现"附近的人"或"附近商家"功能？
> 
> **回答**:
> 1. 使用 Redis Geo 数据结构，基于 ZSet 实现
> 2. GEOADD 存储地点（经纬度 + 标识）
> 3. GEORADIUS 或 GEORADIUSBYMEMBER 查询附近
> 4. 键设计：`geo:{业务}:{城市}`，如 `geo:shop:beijing`
> 5. 支持参数：半径 (km/m)、排序、返回数量、返回坐标/距离
> 6. 集群注意：Redis Cluster 不支持跨槽的 GEO 操作，需要使用哈希标签或客户端分区

---

## 注意事项

1. **精度**: 经纬度精度约 1-2 米
2. **数据量**: 单个 key 支持上百万地点
3. **集群**: 需要哈希标签确保同 key 在同一分片
4. **过期**: Geo 本身不过期，如需清理可 ZREM 删除成员
5. **性能**: GEORADIUS 是 O(N)，大数据量考虑预分片或使用 Scan
