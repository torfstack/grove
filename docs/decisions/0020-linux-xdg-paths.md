# Linux XDG defaults and profile bindings

The user approved separating Grove configuration from new desktop profile
state and keeping the pre-alpha cutover free of legacy migration. See
[spec 000020](../spec/000020-linux-xdg-paths-design.md).

Linux defaults follow the XDG Base Directory Specification. Config and OAuth
records live under XDG_CONFIG_HOME, and new profiles and the destination
registry live under XDG_STATE_HOME. Prepared and interrupted setups use the
recorded profile and registry directories.

The generic systemd template now uses %E for the user manager's config root.
This supersedes the fixed home-relative config path in
[decision 0010](0010-systemd-user-service.md). Desktop-generated units retain
a verified absolute config path and pin their setup's registry in daemon
JSON. Conflicting units and older desktop setup records require explicit
operator action.
