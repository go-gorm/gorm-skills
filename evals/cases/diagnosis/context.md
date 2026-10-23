# Given context

Traditional GORM v1.31.2 with DBResolver: one source and two replicas; cache absent. Code: update with db.WithContext(ctx).Model(&Order{}).Where("id = ? AND tenant_id = ?", id, tenant).Update("status", status), check Error, then db.WithContext(ctx).Where("id = ? AND tenant_id = ?", id, tenant).First(&order). Traces: update statement 6ms, select statement 4ms, endpoint p95 800ms. Over the same 60-second load interval pool WaitCount increased 400 and WaitDuration increased 20s. Replica lag and affected rows were not recorded. No query plan is available.
