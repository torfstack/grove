# Versioned Linux artifacts

[GROV-23](https://torfstack.atlassian.net/browse/GROV-23) builds Debian 13,
Ubuntu 24.04, Fedora 45 and Arch x86-64 packages from one tagged revision.
Include the distribution, version and architecture in each filename.
Supply SHA-256 checksums, installation instructions and signing status.
Require a native install and upgrade on every target before staging a draft.
Manual runs and packaging PRs must exercise these checks without publishing.
