# Transfer progress

Use advisory counts in the private daemon status record. Intermediate
writes are best effort and never change recovery intent. Normal attempt
boundary writes remain mandatory. Keep affected paths out of that record
and CLI status JSON. The local desktop reads them from validated profile
state under the existing lock, so they can be unavailable during a sync.
