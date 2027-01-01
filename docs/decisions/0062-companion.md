# A compact Linux Companion

Design direction accepted on 2026-12-31. [Spec 58](../spec/000058-companion-design.md)
prioritizes the common single-account experience. Open on sync status, the
local folder and recent changes. Keep detailed history and controls reachable
without giving service diagnostics or a second account permanent space.

Keep the Wails window, the [per-account process boundary](0035-multiple-accounts.md)
and [independent background service](0018-linux-desktop-tray.md). Add another
account through Settings. A larger combined workspace would require new
cross-account action handling. A file manager inspector can complement the
standalone window where the optional add-ons are installed.

Start with the existing sync capabilities. Future sharing must be online by
default. Receiving a share alone never authorizes a download. Storage limits,
shared-item handling and later implementation phases need their own review.

The approved [Landscape design](../spec/000059-landscape-design.md)
adds motion to the existing window. Use the system reduced-motion
preference and existing theme choices. Keep motion tied to observed
state and navigation so a status refresh cannot imply a successful sync.
