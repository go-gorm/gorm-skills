# Task

Fix UpdateUser so a caller can explicitly set enabled=false or name="" while omitted fields stay unchanged. Preserve tenant ownership and the documented no-op behavior for a missing row. Keep the public function signature and dependencies. Add regression tests and explain the change.
