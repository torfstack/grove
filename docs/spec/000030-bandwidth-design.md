# Desktop bandwidth limits

[GROV-14](https://torfstack.atlassian.net/browse/GROV-14) covers desktop-managed file transfers after setup.

Offer independent upload and download fields in KiB/s and an Unlimited
choice for each. Validate whole numbers from 1 to 1,048,576. Persist zero
for unlimited and default missing values to unlimited. Retain both values
when changing other settings or restarting.

Share each direction's allowance across files and retries. Include ordinary
downloads, revision reads, recovery and resumable uploads. Exclude metadata
and transport overhead. Observe new limits during transfers. Allow immediate
cancellation of pacing waits. Keep pause available during an attempt and
let that attempt finish under the existing desktop control policy.

Use virtual time to test aggregate rates, independent directions, unlimited
mode, live changes and interrupted transfer recovery. Exercise validation,
restart persistence and saving changes while a sync holds the settings lease.
