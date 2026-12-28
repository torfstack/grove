# Pace desktop file content per direction

Accepted for [GROV-14](../spec/000030-bandwidth-design.md).

Keep rates in the desktop daemon configuration. Save them under the setup
lock while transfers are active. Refresh from the same profile and registry
at most once per second during media reads. Keep the last valid rates on
a temporary read failure. Reload the full configuration between attempts.

Use one byte allowance per direction across Drive clients in an attempt and
reuse both across daemon attempts. Credit at most 100 ms of idle time. Pace
actual bytes in small reads and cancel waits through the transfer context.
Preserve Drive chunk boundaries and the existing recovery journal. Foreground
conflict and recovery operations use the same settings while holding the
settings lease, which excludes background transfers.
