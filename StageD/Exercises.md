# 实战练习清单

## 练习说明

本清单包含 StageD 的实战练习，建议按顺序完成。每个练习都提供题目要求和实现要点。

---

## 练习 A: 缓存计数器

### 题目要求
实现一个带 TTL 的页面访问计数器，支持：
1. 每访问一次，计数 +1
2. 计数器每秒重置
3. 支持查询当前计数

### 实现要点
- 使用 `INCR` + `EXPIRE`
- 键名: `counter:page:{pageID}`
- 窗口: 1 秒

### 验收标准
```bash
# 执行
INCR counter:page:home
INCR counter:page:home
GET counter:page:home  # 应返回 2

# 1 秒后
GET counter:page:home  # 应返回 0 或新计数
```

---

## 练习 B: 简单限流器

### 题目要求
实现一个接口限流器：
1. 每个接口每分钟最多 100 次请求
2. 返回是否允许访问
3. 记录剩余可用次数

### 实现要点
- 使用 String + EXPIRE
- 键名: `limiter:api:{apiPath}`
- 窗口: 60 秒

### 验收标准
```bash
# 允许 100 次
for i in {1..100}; do
    result=$(INCR limiter:api:/user/list)
done
# 第 101 次应返回 0 或错误
```

---

## 练习 C: 用户签到

### 题目要求
实现用户签到功能：
1. 记录用户某天的签到状态
2. 查询用户某月签到天数
3. 查询用户连续签到天数

### 实现要点
- 使用 Bit (SETBIT/GETBIT) 或 Hash
- 键名: `sign:{year-month}:{userID}`
- 位偏移: 某天是当月第几天

### 验收标准
```bash
# 签到
SETBIT sign:2024-01:123 1 1   # 1月1日签到
SETBIT sign:2024-01:123 2 1   # 1月2日签到

# 查询
BITCOUNT sign:2024-01:123     # 返回签到天数
```

---

## 练习 D: 排行榜

### 题目要求
实现游戏排行榜：
1. 添加/更新用户分数
2. 获取 Top 10
3. 获取用户排名

### 实现要点
- 使用 ZSet
- 键名: `leaderboard:game:{gameID}`
- ZADD 添加分数，ZREVRANGE 获取 Top

### 验收标准
```bash
ZADD leaderboard:game:1 100 user1 90 user2 80 user3
ZREVRANGE leaderboard:game:1 0 9 WITHSCORES
ZREVRANK leaderboard:game:1 user1
```

---

## 练习 E: 消息队列

### 题目要求
实现简单的消息队列：
1. 生产者发送消息
2. 消费者消费消息
3. 支持多个消费者

### 实现要点
- 使用 List (LPUSH + BRPOP)
- 键名: `queue:{name}`
- 或使用 Stream

### 验收标准
```bash
LPUSH queue:orders "order1"
LPUSH queue:orders "order2"
RPOP queue:orders  # 返回 order1
```

---

## 练习 F: 分布式锁

### 题目要求
实现一个分布式锁：
1. 获取锁（带超时）
2. 释放锁（仅持有者能释放）
3. 支持重试

### 实现要点
- SET key value NX EX
- Lua 脚本释放锁
- 键名: `lock:{resource}`

### 验收标准
```bash
# 获取锁
SET lock:resource1 123 NX EX 10  # 返回 OK

# 尝试重复获取
SET lock:resource1 456 NX EX 10  # 返回 nil

# 释放锁（需验证 value）
# Lua 脚本实现原子删除
```

---

## 练习 G: 附近商家

### 题目要求
实现附近商家查询：
1. 添加商家位置
2. 查询附近商家（5km 内）
3. 返回距离

### 实现要点
- 使用 Geo
- 键名: `geo:shops:{city}`
- GEORADIUS 查询

### 验收标准
```bash
GEOADD geo:shops:beijing 116.397428 39.90923 shop1
GEOADD geo:shops:beijing 116.41009 39.91323 shop2
GEORADIUS geo:shops:beijing 116.397428 39.90923 5 km WITHDIST
```

---

## 练习 H: UV 统计

### 题目要求
实现日活统计：
1. 记录用户访问
2. 查询今日 UV
3. 按小时汇总

### 实现要点
- 使用 HyperLogLog
- 键名: `hll:uv:daily:{date}`
- PFADD 添加，PFCOUNT 统计

### 验收标准
```bash
PFADD hll:uv:daily:2024-01-01 user1 user2 user3
PFCOUNT hll:uv:daily:2024-01-01  # 返回 3
```

---

## 练习 I: 延迟任务

### 题目要求
实现延迟任务队列：
1. 添加延迟任务（指定延迟时间）
2. 定时检查并执行
3. 支持取消任务

### 实现要点
- 使用 ZSet
- 键名: `delay:task`
- Score = 执行时间戳
- 定时扫描 score <= now 的任务

### 验收标准
```bash
# 添加任务，10秒后执行
ZADD delay:task 1234567890 task1
Zrangebyscore delay:task -inf 1234567890
```

---

## 练习 J: Session 存储

### 题目要求
实现用户 Session 存储：
1. 存储用户信息
2. 设置过期时间
3. 支持续期

### 实现要点
- 使用 Hash
- 键名: `session:{sessionID}`
- 字段: userID, loginTime, expireTime

### 验收标准
```bash
HSET session:abc123 userID 123 loginTime 1234567890
EXPIRE session:abc123 1800
HGET session:abc123 userID
```
