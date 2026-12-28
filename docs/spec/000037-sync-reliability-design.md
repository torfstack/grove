# Sustained Linux sync acceptance

[GROV-24](https://torfstack.atlassian.net/browse/GROV-24) exercises isolated
one-way and two-way profiles against a synthetic Drive. Populate 1,000
files in each, then run for at least two minutes and twelve update cycles
per mode. Record elapsed time, cycles, transfer counts and process heap.
Every tenth cycle starting with the first, inject three failed attempts,
an incomplete listing and an interrupted download. Require recovery on the
next healthy pass. After a final idle run, compare the complete local tree
with the fixture and verify six local changes reached Drive exactly once.
A final conflicting edit must preserve both versions through another pass.

Separately exercise daemon termination mid-transfer, second-writer
exclusion, restart and two successive logins to a disposable Linux account.
Use a private profile and local fixture provider. Keep live Drive access
behind the existing dedicated-account gates. Record cleanup and track
reproducible product defects separately.
