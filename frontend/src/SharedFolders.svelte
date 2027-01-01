<script lang="ts">
  import { call, type Shortcut, type View } from "./desktop";
  import { action } from "./navigation";
  import { settingsAccess } from "./preferences";
  import { status } from "./status";

  const { view }: { view: View } = $props();
  let review = $state("");
  const editable = $derived(settingsAccess(view).edit && !view.NeedsDownload);

  function save(folder: Shortcut, mode: "shortcut" | "shared-download" | "shared-upload" | "shared-reviewed") {
    const key = view.ConnectionKey;
    const keep = mode === "shortcut" && !folder.Enabled;
    review = "";
    return action(mode === "shared-upload" ? "Checking access… Complete any Google sign-in prompt." : "Saving shared folder…", async () => {
      try {
        await call("Change", key, { Action: mode, ShortcutKey: folder.Key, KeepOffline: keep, SharedConflict: folder.ConflictKey });
        if ((keep || mode === "shared-reviewed") && !view.Paused) await call("Change", key, { Action: "sync" });
      } finally {
        await status();
      }
    });
  }

  function label(folder: Shortcut) {
    if (folder.Unavailable) return "Unavailable";
    if (folder.Primary) return "Linked to " + folder.Primary + (folder.TwoWay ? " · Two-way" : "");
    if (folder.Retained) return "Sync stopped · Local copies kept";
    if (folder.ConflictKey) return "Paused for review";
    if (!folder.Enabled) return "Online only";
    if (!folder.Ready) return "Waiting for download";
    return folder.TwoWay ? "Available offline · Two-way" : "Available offline · Download only";
  }
</script>

<section id="shared-folders" aria-labelledby="shared-heading">
  <h2 id="shared-heading">Shared folders</h2>
  {#each view.Shortcuts ?? [] as folder (folder.Path)}
    <div class="shared-item">
      <div class="shared-summary">
        <svg aria-hidden="true" viewBox="0 0 24 24"><path d="M3 19V5h7l3 3h8v11H3Z"/><circle cx="12" cy="12" r="1.5"/><path d="M9 17c0-3 6-3 6 0"/></svg>
        <div>
          <bdi>{folder.Path}</bdi>
          <span class="muted">{label(folder)}</span>
        </div>
      </div>
      <div class="row">
        {#if !folder.Unavailable}
          <button class="shared-open" onclick={() => action("Opening Drive…", () => call("OpenShortcut", view.ConnectionKey, folder.Key))}>Open in Drive</button>
        {/if}
        {#if !folder.Primary && (folder.Enabled || !folder.Unavailable)}
          {#if folder.TwoWay}
            <button disabled={!editable} onclick={() => save(folder, "shared-download")}>Stop uploads</button>
          {:else if folder.ConflictKey && folder.Enabled && !folder.Unavailable}
            <button class="shared-resume" disabled={!editable} onclick={() => save(folder, "shared-reviewed")}>Reviewed · Resume downloads</button>
          {:else}
            <button class="shared-keep" disabled={!editable} onclick={() => save(folder, "shortcut")}>
              {folder.Enabled ? "Stop syncing" : "Keep offline"}
            </button>
            {#if folder.Enabled && folder.Ready && !folder.Unavailable}
              <button class="shared-review" disabled={!editable} onclick={() => { review = folder.Key; }}>Review two-way sync</button>
            {/if}
          {/if}
        {/if}
      </div>
      {#if folder.ConflictKey}
        <p>Someone edited <bdi>{folder.ConflictPath}</bdi> during upload. Check its versions in Drive. Stop uploads and review the file before resuming downloads. Resuming clears Grove’s private conflict copies.</p>
      {/if}
      {#if review === folder.Key && folder.Ready && folder.Enabled && !folder.Primary && !folder.TwoWay && !folder.Unavailable}
        <div class="shared-confirm">
          <strong>Allow uploads to <bdi>{folder.Path}</bdi>?</strong>
          <p>New files and edits here or through linked shortcuts will change the originals for everyone with access. Local deletions stay local. My Drive’s direction stays the same.</p>
          <p>Google may ask for Drive write access. Grove checks each file’s permissions and leaves conflicting edits for review.</p>
          <div class="row">
            <button onclick={() => { review = ""; }}>Cancel</button>
            <button class="shared-confirm-upload" disabled={!editable} onclick={() => save(folder, "shared-upload")}>Allow uploads</button>
          </div>
        </div>
      {/if}
    </div>
  {/each}
</section>
