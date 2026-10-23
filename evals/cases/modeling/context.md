# Given context

Existing app: Traditional GORM v1.31.2, PostgreSQL 16, versioned SQL migrations. Identity comes from middleware. Rewards and users belong to tenants. Balance uses int64 minor units. Concurrent retries are expected. No external delivery is in scope.
