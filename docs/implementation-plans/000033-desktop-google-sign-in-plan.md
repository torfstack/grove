# Desktop Google sign-in plan

Implement [spec 000033](../spec/000033-desktop-google-sign-in-design.md).

1. Resolve the default path in the Linux desktop bridge. Route configured
   and manually selected clients through the same setup method.
2. Expose a direct browser action, advanced picker and cancellation.
3. Stage an optional public desktop client in each package format. Limit
   the exported fields and reject invalid inputs.
4. Test client selection, scopes, cancellation, package contents, native
   first run and the dedicated account. Document the release prerequisites.
