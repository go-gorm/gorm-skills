# Task

Fix Cancel so a pending order can be cancelled once, and cancellation plus database audit succeed or roll back together. Another tenant or a non-pending order must return an error without invoking audit. Preserve the public signature and dependencies. Add regression tests.
