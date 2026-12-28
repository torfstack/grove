# Live Drive performance

[GROV-26](https://torfstack.atlassian.net/browse/GROV-26) measures how
much work a download sync does on real Drive after the
[large-tree changes](000038-destination-validation-design.md).

Use a dedicated account, a disposable private profile and one fixture
folder large enough to require pagination at the normal page size.
Measure initial population, a same-size remote replacement and three
unchanged runs. Count list, metadata and media requests separately.
Verify local contents independently after every sync. Idle runs must
make zero media requests. Timings are observations on one network and
host, so acceptance depends on correctness and cleanup, without a
latency threshold.

Require explicit opt-in beyond the ordinary live suite. Restrict changes
to fixture operations, retain recovery records on cleanup failure and
keep account information, remote identifiers and file data out of logs.
