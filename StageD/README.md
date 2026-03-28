# StageD：设计题、实战练习与面试强化

目标
- 通过具体设计题与实战练习，掌握 Redis 的数据建模、键设计、TTL 策略，以及面试中的可落地解法
- 提供可直接落地的 Go 实现骨架，帮助你在笔试/面试中快速给出答案

## 内容结构

| 文件 | 说明 |
|------|------|
| Overview.md | 整体概述与学习路径 |
| CachePattern.md | 缓存模式实现骨架 |
| LeaderboardPattern.md | 排行榜模式实现骨架 |
| LimiterPattern.md | 限流模式实现骨架 |
| UVPattern.md | UV 统计模式实现骨架 |
| GeoPattern.md | 就近定位模式实现骨架 |
| DesignTemplates.md | 通用设计模板 |
| Exercises.md | 实战练习清单 |
| RunningTips.md | 运行与测试要点 |
| Main.go | 运行入口 |

## 核心模板

1. **缓存模式** - GET/SET + TTL + 回源
2. **排行榜** - ZSet 实现分页排行
3. **限流** - Lua 脚本保证原子性
4. **UV 统计** - HyperLogLog 高效去重
5. **就近定位** - Geo 查询附近地点
