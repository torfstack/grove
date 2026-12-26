# Linux hosted CI

[GROV-9](https://torfstack.atlassian.net/browse/GROV-9) moves hosted checks
to Linux because macOS runner shortages delayed merges and caused jobs
to fail before any tests ran. Keep the existing Linux and security checks,
portable builds and plist parsing. Native macOS tests and app builds remain
[manual checks](../TESTBED.md#manual-macos-checks). A green PR can therefore
miss Darwin runtime and native desktop regressions.
