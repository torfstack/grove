<script lang="ts">
  import { displaySyncPath, type SkippedFile } from "./desktop";

  const { files }: { files: SkippedFile[] } = $props();
  const reasons: Record<string, string> = {
    shortcut: "Drive shortcut · Review shared folders in Settings → My Drive",
    "shared-conflict": "Another edit arrived during upload. Review the saved revisions in Google Drive.",
    "shared-permission": "Drive blocked a change. Check your access to this shared folder.",
    "shared-recovery": "Restore the original shared folder and any moved files so Grove can finish recovery",
    "nested-shortcut": "Grove skips shortcuts inside shared folders",
    "shared-unavailable": "Shared folder unavailable · Check access and the shortcut location. Local copies are kept.",
    "shared-changes": "Some files changed locally, moved or disappeared. Grove kept your copies.",
    "shared-limit": "Shared sync limit reached · 500 MB per file, 5 GB per folder, 10,000 items or 100 folder levels",
    form: "Google Forms isn’t supported",
    drawing: "Google Drawings isn’t supported",
    "google-file": "Unsupported Google file type",
    permission: "Drive doesn’t allow downloads for this file",
    size: "Missing or invalid file size",
    checksum: "Missing or invalid checksum",
    type: "Missing file type",
    version: "Missing file version",
  };
</script>

<details id="skipped-files">
  <summary id="skipped-toggle">Review skipped files ({files.length})</summary>
  <p>Grove couldn’t sync these items. Existing local copies may be out of date. Grove will check again on the next sync.</p>
  <ul aria-label="Skipped files">
    {#each files as file ((file.direct ? "shared/" : "drive/") + file.path)}
      <li><bdi>{displaySyncPath(file.path, file.direct)}</bdi><span>{reasons[file.reason] ?? "File unavailable"}</span></li>
    {/each}
  </ul>
</details>
