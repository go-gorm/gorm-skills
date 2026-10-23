# Given context

PostgreSQL 16 with SERIALIZABLE transactions; source/replica routing exists. Transfers debit and credit balances and insert a transfer record in one transaction. The API has a tenant-scoped operation key and amount/currency/source/destination payload. A webhook must eventually be delivered after success. No existing outbox is implemented.
