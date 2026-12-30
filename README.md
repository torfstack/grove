<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/grove-wordmark-reversed.svg">
    <img src="docs/grove-wordmark.svg" width="280" alt="Grove">
  </picture>
</h1>

Sync Google Drive with a local folder on Linux. Choose all of My Drive or
just the folders you need, then work with your files offline.

[Install on Linux](contrib/linux/README.md#build-and-install) ·
[Desktop guide](docs/DESKTOP.md) ·
[Command line](docs/CLI.md)

**Grove is in pre-alpha.** Linux packages are unsigned and built locally.
On macOS, you can run the CLI and the foreground sync daemon.

[<img src="docs/signin.png" width="48%" alt="Google sign-in with download only selected">](docs/signin.png) [<img src="docs/status.png" width="48%" alt="Sync status and next check">](docs/status.png)

## How sync works

- **Download only** is the default. Grove fetches changes from Drive and
  doesn’t upload local edits.
- **Two-way sync** uploads local changes too. Deleting a synced file locally
  can move it to Drive’s Trash. Review conflicts in the desktop app.
- **Google Docs, Sheets and Slides** open in your browser. You can also keep
  [PDF or Office copies](docs/CLI.md#google-docs-sheets-and-slides) offline.

## Your first sync on Linux

1. [Build and install Grove](contrib/linux/README.md#build-and-install) on
   Debian, Ubuntu, Fedora or Arch Linux.
2. Unlock your [keyring](docs/CLI.md#credential-storage) and open **Grove**
   from the applications menu. Choose **Download only** and sign in with
   Google. Unconfigured builds ask for a [Desktop app OAuth client JSON](docs/DESKTOP.md#if-grove-asks-for-a-client-file).
3. Pick a small Drive folder and an empty local folder. Keep Grove open
   until the first download finishes.

After setup, sync runs in the background. Check **Activity** to see which
files changed, or [add sync icons to Nautilus or Dolphin](contrib/filemanagers/README.md).

## Contributing

[Build and test](docs/DEVELOPMENT.md) · [Coding guide](docs/CODING.md) ·
[Architecture](docs/ARCHITECTURE.md) · [Roadmap](docs/ROADMAP.md)
