# Release readiness

[Spec 49](../spec/000049-release-readiness-design.md)

1. Match release version syntax and attach package version to diagnostics.
2. Collect module licenses from the command dependency graph. Check installed
   notices after installation and upgrade for each target.
3. Rehearse detached signatures with disposable keys and negative checks.
4. Record outstanding license, publisher and signing decisions.
