# GORM Skills

面向 agent 的完整 GORM 开发 skill，覆盖从接入数据库、建模到业务开发、迁移和运行诊断的流程。

[English](README.md)

## 入口与覆盖范围

入口是 **[skills/gorm-development/SKILL.md](skills/gorm-development/SKILL.md)**，名称为 `gorm-development`。主体使用英文以便开源社区协作，agent 根据任务按需读取指南。

| 主题 | 实际指导内容 |
| --- | --- |
| 数据库接入 | 驱动、连接生命周期、Context、错误、Session、API 选择 |
| 模型与迁移 | 主键、NULL/零值/默认值、索引约束、已有数据迁移、回填与兼容发布 |
| CRUD | 创建与批量写入、部分更新、upsert、软删除、恢复与永久删除 |
| 查询与安全 | 参数绑定、动态排序、权限范围、分页、聚合、Raw SQL |
| 关联 | 一对一/一对多/多对多、预加载、关联写入与删除语义 |
| 事务与并发 | 回滚、条件更新、行锁、乐观并发、重试边界 |
| 扩展 | Hooks、Serializer、自定义类型、Callbacks 与插件 |
| 性能与运行 | 执行计划、N+1、连接池、预编译、读写分离、日志与追踪 |
| 类型化开发 | Generics、gorm/gen、GORM CLI，生成代码的维护方式 |
| 测试 | 行为回归、迁移验证、方言边界和 agent 使用评估 |

全面覆盖使用场景，不等于每次加载整本手册。新增业务功能时要连通模型、迁移、数据操作和测试；修一个查询时只读相关内容。保留目标项目的版本和风格，不强制升级、换 API 或安装插件。

## 安装

```sh
npx skills add go-gorm/gorm-skills --skill gorm-development
```

全局安装给 Codex：

```sh
npx skills add go-gorm/gorm-skills --skill gorm-development -g -a codex
```

### 手动安装

把整个 `skills/gorm-development/` 目录复制到 agent 支持的 skills 目录，例如项目的 `.agents/skills/`，保留 `references/`。不支持自动发现时，明确让 agent 读取入口及相关指南。

示例：

- 使用 $gorm-development 实现用户创建、资料部分更新和软删除，补齐模型、迁移和测试。
- 使用 $gorm-development 增加订单明细，确保关联数据权限正确，失败时完整回滚。
- 使用 $gorm-development 检查这个慢查询，给出有证据的优化建议。
- 使用 $gorm-development 扩展现有 Gen 项目，不直接改生成文件。

## 决策与工作流

除了标准用法，新增项目识别、业务约束建模、API/方案选择、迁移发布、证据驱动排障、错误与恢复六份指南，按任务读取。它们指导 agent 从需求和当前项目出发选择实现方式，不要求每个小改动都执行完整流程。

## Agent 评估

[evals 使用说明](evals/README.md)提供六个固定输入场景：部分更新、事务、约束建模、迁移发布、排障、错误恢复。其中两个有可运行的代码修复题和独立验收测试，四个使用评分规则。评估材料独立于安装的 skill，防止把标准答案混入使用指导。尚未进行有/无 skill 的 agent 对比。

## 验证

```sh
cd examples/gorm
go test ./...
```

示例固定 GORM v1.31.2、SQLite driver v1.6.0，使用临时数据库，覆盖查询边界，以及默认值、JSON 序列化、创建、部分更新、upsert、软删除/恢复、关联、Hook、Generics 和事务回滚。

这些测试不等于验证了生产性能、PostgreSQL/MySQL 锁行为、所有插件、迁移兼容性或 agent 遵循情况。行为验证指南在 `references/testing.md`；针对 agent 的独立评估在 `evals/`。
