# Delay verification behind earlier media transfers

[Spec 54](../spec/000054-drive-latency-design.md) refines [decision 46](0046-verified-reads.md). A slow early media transfer can leave up to eleven later observations waiting long enough to expire before publication. Keep the one-second freshness limit. Let media downloads overlap as before. Each worker waits for earlier transfers to finish, then signals the next worker before requesting metadata. The first file can proceed immediately and metadata requests still overlap.

This trades some overlap between later checks and earlier downloads for fewer wasted checks during a stall. A slow metadata response or local publication can still cause refreshes. The writer still rejects mismatches and refreshes expired matches. Keep the 16-file default and 12-file verification window given the [variable live timings](../TESTBED.md#drive-verification-after-stalls). Cancellation releases waiting workers.
