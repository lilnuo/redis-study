# StageA：核心数据类型与命令映射

## 核心数据类型及典型命令

### String
- 常用命令：SET、GET、INCR、DECR、SETNX、EXPIRE、PEXPIRE
- 适用场景：缓存简单值、计数器、分布式锁

### Hash
- 常用命令：HSET、HGET、HGETALL、HINCRBY、HEXISTS
- 适用场景：存储对象、用户资料、商品信息

### List
- 常用命令：LPUSH、RPUSH、LPOP、RPUSH、LRANGE、LTRIM
- 适用场景：队列、消息流、最新列表

### Set
- 常用命令：SADD、SREM、SMEMBERS、SISMEMBER、SUNION、SINTER
- 适用场景：标签、去重、好友关系

### ZSet（有序集合）
- 常用命令：ZADD、ZRANGE、ZREVRANGE、ZSCORE、ZCARD、ZINCRBY
- 适用场景：排行榜、权重排序

### HyperLogLog
- 常用命令：PFADD、PFCOUNT、PFMERGE
- 适用场景：UV 统计、去重计数

### Geo
- 常用命令：GEOADD、GEOPOS、GEODIST、GEORADIUS、GEORADIUSBYMEMBER
- 适用场景：位置服务、就近查询

---

## 设计要点

### 数据类型选型
- 使用场景与数据特性决定数据结构
- 内存与性能权衡

### TTL/过期策略
- 热点键设较短 TTL，冷数据设较长 TTL
- 考虑缓存穿透/击穿的防护

### Pipeline 与事务
- Pipeline：批量操作，提升吞吐量
- 事务（MULTI/EXEC）：保证原子性
