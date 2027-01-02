# Mac Companion local file watching

[GROV-159](https://torfstack.atlassian.net/browse/GROV-159) extends the
[desktop watching policy](0060-desktop-watching.md) to two-way Mac accounts.
The [standalone foreground daemon](0014-macos-foreground-daemon.md) keeps
its existing configuration contract. Mac builds without cgo reject watching.

Use a native FSEvents stream per enabled account in the helper. Subscribe
before the first scan, ignore changes made by the helper itself and watch
for root changes. IgnoreSelf avoids filtering legitimate user filenames
that resemble Grove staging files. The callback combines flags, discards
paths and sends a hint through the shared bounded mailbox. A dropped batch
also requests full reconciliation. Losing the root or failing to open the
stream stops the service visibly. A verified inactive account can turn
watching off before restart.

The one-second desktop tick compares wall time with elapsed awake time.
A gap over one second requests reconciliation after sleep. A forward clock
adjustment can cause an extra scan. Normal debounce, retry and periodic
deadlines still apply. The engine alone decides what to sync.

Pause and shutdown stop and invalidate the stream, drain its serial
dispatch queue, then release the Go callback handle. Resume starts a
new stream and a full scan.
