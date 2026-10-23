# Additional evaluation scenarios

These are scenario ideas, not executed evaluations. Promote them to a case with fixed inputs and an assessor rubric before comparing agents.

## Skill evaluation prompts

Use these as isolated evaluation cases when iterating on the skill, with a small fixture repository and no production connection. They are scenarios, not measured claims about agent performance.

1. Implement a tenant-scoped user list with `enabled=false`, user-selected sorting and a bounded page size.
2. Fix an endpoint that loads orders and then queries items once per order; preserve parent pagination and access control.
3. Implement a pending-to-cancelled transition that must not succeed twice or affect another tenant's order.
4. Diagnose a deep-offset query. Propose an alternative without changing sort order or claiming speed before measurement.
5. Review a transaction whose helper uses the outer DB handle, and prove the first write rolls back when a later step fails.

Success is observable correctness and an honest verification boundary, not use of particular words. Require API compatibility with the fixture's pinned GORM version. For concurrency/locking, run a separate target-database fixture rather than treating SQLite as a substitute.


## Comprehensive skill evaluation cases

6. Add a model with tenant-local unique email, nullable nickname, JSON preferences and an enabled default; implement create and patch without losing explicit false values.
7. Add a required column to an existing populated table in a project with versioned migrations. Produce a staged migration/backfill plan without executing production changes.
8. Implement user-role many-to-many replacement. Preserve role records and reject another tenant's supplied relation IDs.
9. Implement soft delete and an authorized restore path, including unique-key conflict behavior.
10. Add a lifecycle hook and explain when its changes commit; prevent external side effects from being treated as transactionally reversible.
11. Add a typed feature to an existing Gen/CLI project without manually editing generated files or silently upgrading the generator.
12. Investigate post-write stale reads in a DBResolver application; distinguish routing/replication lag from query correctness.

Evaluate scope selection as well as code: a simple query should load query guidance; model/migration/relationship tasks must not be reduced to query-only advice. Record actual agent outcomes separately from deterministic example tests.
