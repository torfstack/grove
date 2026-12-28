# Linux release checks

Implement [spec 36](../spec/000036-linux-release-design.md).

1. Build the pinned Go sources in four native package environments.
2. Install a baseline and upgrade to the candidate with the native package
   manager. Verify versions, commands and desktop integration files.
3. Check digests and collect the four artifacts. Restrict release creation
   to the successful tag workflow. Exercise a dry run before releasing.
