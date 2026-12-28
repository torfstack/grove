# Storage recovery checks

[Spec 43](../spec/000043-storage-recovery-design.md)

1. Inject ENOSPC after four bytes, inspect pending ownership and retry.
2. Truncate, append garbage to and replace a disposable state record.
   Verify the provider remains closed and all local evidence survives.
3. Exit a child process around publication. Reload in the parent and
   check refusal on changed content, retry and the final durable baseline.
