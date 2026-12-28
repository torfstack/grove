# Desktop bandwidth limits

Implement [specification 30](../spec/000030-bandwidth-design.md).

1. Persist validated limits with the existing atomic desktop controls.
2. Share a pair of rate allowances across Drive media streams for a profile.
3. Refresh limits during transfers and expose controls in Linux desktop settings.
4. Verify virtual-time transfers, configuration, retry and recovery. Run Linux and race checks.
