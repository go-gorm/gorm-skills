# Given context

PostgreSQL 16, GORM v1.31.2, existing versioned SQL migrations, 8 million orders. Old writers do not send a zone. A mapping service can derive a zone from stored addresses but 2 percent are unresolved. A background importer also writes orders. No valid universal default exists. Exact lock timings are unknown.
