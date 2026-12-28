# Bind a renewed grant to the original My Drive root

[Spec 45](../spec/000045-account-recovery-design.md) stores the resolved
My Drive root in private setup state. A user can select a subfolder or
lose access to the prior grant, so the selected folder and a current
email lookup are insufficient for identity verification.

Use the settings guard and token lock during browser consent. A temporary
grant must resolve the same owned root and match the original client.
Only then replace the token atomically. Older pre-release profiles without
the identity cannot use this action. Disconnect remains separate.
