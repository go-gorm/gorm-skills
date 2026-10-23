# GORM Skills

A portable agent skill for building and maintaining Go applications with GORM, from database setup and modeling through data operations, migrations and production diagnostics.

[中文说明](README.zh-CN.md)

## GORM Application Development

**[skills/gorm-development/SKILL.md](skills/gorm-development/SKILL.md)** is the entry point. It routes an agent to relevant guides rather than loading an entire manual for every request.

| Area | Coverage |
| --- | --- |
| Setup | Drivers, context, errors, sessions, connection lifecycle and API selection |
| Models and migrations | Keys, null/default values, indexes, constraints, schema evolution and backfills |
| CRUD | Creation/batches, patches, zero values, upserts, soft/hard deletion and restoration |
| Queries | Filtering, parameter safety, access scopes, raw SQL, pagination and counts |
| Associations | Cardinality, preload/joins, relation writes and deletion semantics |
| Transactions | Rollback, locks, conditional writes, optimistic concurrency and retry boundaries |
| Extensions | Hooks, custom types, serializers, callbacks and plugins |
| Operations | Plans, pool contention, prepared statements, replicas, logging and tracing |
| Typed APIs | Generics, Gen and GORM CLI generation workflows |
| Testing | Behavioral regression cases, migration/dialect verification and agent evaluation scenarios |

The skill respects the installed versions and existing project conventions. It is not a wrapper library or MCP server, and has no private repository dependency. It does not require switching API styles or installing every GORM plugin.

## Installation

```sh
npx skills add go-gorm/gorm-skills --skill gorm-development
```

To install globally for Codex:

```sh
npx skills add go-gorm/gorm-skills --skill gorm-development -g -a codex
```

### Manual installation

Copy the complete `skills/gorm-development/` directory to a skills directory supported by your agent, such as a project's `.agents/skills/`. Retain `references/`. Discovery depends on the client; otherwise explicitly ask the agent to read `SKILL.md` and the relevant guides.

Example requests:

- Use $gorm-development to implement user creation, profile patching and soft deletion with the required model, migration and tests.
- Use $gorm-development to add order items while preserving association ownership and transaction rollback.
- Use $gorm-development to diagnose this slow paginated query and verify any performance assumptions.
- Use $gorm-development to extend this Gen-based project without editing generated files manually.

## Decision workflows

The skill also covers project discovery, business-to-database invariants, API/strategy selection, migration rollout, evidence-driven troubleshooting and error recovery. These workflows are selected by task; they do not turn every small fix into an architecture review.

## Agent evaluations

[evaluation harness](evals/README.md) contains six fixed-input cases with separate assessor rubrics. Two code cases have held-out checks; four evaluate design/diagnosis. Evaluator material is outside the installed skill. No comparative agent results have been measured yet.

## Executable examples

```sh
cd examples/gorm
go test ./...
```

The example module pins GORM v1.31.2 and SQLite driver v1.6.0. Tests exercise query boundaries and broader persistence behavior: defaults, JSON serialization, creation, patching, upsert, soft deletion/restoration, associations, hooks, Generics and transaction rollback. Fixtures use disposable SQLite files; no service credentials are needed.

These checks do not establish production performance, PostgreSQL/MySQL locking, all plugin integrations, migration compatibility or agent adherence. Behavioral verification guidance is in `skills/gorm-development/references/testing.md`; agent evaluation materials are in `evals/`.

## Maintenance

Keep the entry point compact and the guides task-oriented. Verify version-sensitive behavior against installed source and official docs. Add a reproducible semantic case for new guidance instead of accumulating universal rules. Contributions should preserve the distinction between example tests, target-database integration tests and evaluations of agent behavior.
