# Linux install plan

Implement [spec 000031](../spec/000031-linux-install-design.md).

1. Build all Linux commands from the same source into a private staging
   root. Install the launcher, icon, notices and unmodified service template.
2. Use native Debian, RPM and Arch tooling to package the tree. Resolve
   dependencies on the target distribution.
3. Check package paths, permissions, installation, upgrade and removal.
   Verify the desktop can launch outside Git and exercise user-manager
   and tray behavior with disposable fixtures.
4. Document the lifecycle and verification limits. Run the package layout
   check on Linux CI.
