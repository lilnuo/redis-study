# StageA：核心数据类型与基础操作（Go 实现）

目标
- 用 Go 调用 Redis 的五大数据结构（String、Hash、List、Set、ZSet）及少量进阶结构（HyperLogLog、Geo）。
- 掌握 Pipeline 与简单事务的使用方法，理解 TTL/过期策略的设计要点。

内容概要
- 环境准备与 Redis 客户端初始化
- 每种数据结构的核心示例代码
- Pipeline 与 事务的使用要点
- 小练习题与产出物

## 文件说明

- `CoreDataTypes.md` - 数据类型对照与命令映射
- `GoExamples.md` - 关键代码片段
- `RunAndTest.md` - 运行与测试说明
- `Main.go` - 运行入口
