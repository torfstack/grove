# Initial Drive latency and repeated metadata reads

[Issue 89](https://github.com/torfstack/grove/issues/89) extends [verified reads](000052-verified-reads-design.md). Distinguish retry attempts from successful repeat verification on the dedicated 101-file initial download. Record aggregate timing and counts without exposing request URLs, provider IDs or credentials.

Reproduce slow media and metadata separately. Reduce avoidable rechecks behind a slow transfer. Keep the one-second observation limit, verification after media transfer, mismatch rejection, single ordered writer, bounded memory and cancellation. Compare the old and revised queues against the same disposable fixture. Keep timing targets separate from correctness gates.
