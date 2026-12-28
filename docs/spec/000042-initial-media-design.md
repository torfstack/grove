# Initial download concurrency

[GROV-36](https://torfstack.atlassian.net/browse/GROV-36) targets small
files during initial population. Overlap read-only Drive media requests
after preflight. Keep one writer, fresh metadata checks and the existing
publication order. Bound memory even on a larger-than-listed response.
On error, discard speculative content and join workers before releasing
credentials or the profile lease. Preserve aggregate bandwidth limits.
Compare request counts and elapsed time under controlled latency.
