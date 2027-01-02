<script lang="ts">
  import { ui } from "./ui.svelte";

  import { displaySyncPath } from "./desktop";
  import Details from "./Details.svelte";
</script>

<div id="settings-drive-panel" hidden={ui.section !== "drive"}>
  <Details id="settings-drive-details" />
  <div class="card">
    <strong id="current-mode"></strong>
    <p id="mode-help" hidden={ui.view?.MacSync}></p>
    <button id="mode-toggle" hidden={ui.view?.MacSync}>Review direction change</button>
    <div id="mode-review" hidden>
      <Details id="mode-scope" />
      <p id="mode-effect"></p>
      <button id="mode-cancel">Cancel</button>
      <button id="mode-save">{ui.view?.TwoWay ? "Switch to download only" : "Enable two-way sync"}</button>
    </div>
    <button id="choose-folders">Choose folders</button>
  </div>
  <div class="card" id="folder-editor" hidden>
    <p id="folder-warning" hidden></p>
    <label><input id="whole" type="checkbox">Sync the entire root</label>
    <ul id="choices">
      {#each ui.choices as folder (folder)}
        <li><label><input type="checkbox" checked={folder.checked} value={folder.ID}>{folder.Path}</label></li>
      {/each}
    </ul>
    <p>Unselected folders stay on disk. Selecting a parent includes its subfolders. Newly selected folders must finish downloading before uploads resume.</p>
    <button id="folders-review">Review folders</button>
    <div id="folder-review" hidden>
      <Details id="folder-changes" />
      <p id="folder-effect"></p>
      <button id="folders-save">Save folders</button>
    </div>
    <button id="folders-cancel">Cancel</button>
  </div>
  <div class="card">
    <strong>Shared folders</strong>
    <p>Keep a shared folder offline where its shortcut appears in My Drive. Shared folders start in download-only mode. Manage uploads on Home. Changing folder selection or ignore rules turns off shared uploads.</p>
    <button id="review-shortcuts">Review folder shortcuts</button>
    {#if ui.shortcuts}
      <div id="shortcut-list">
        {#if ui.shortcuts.choices.length}
          <p>Changes start on the next sync. Stopping keeps local copies on disk. Grove skips nested shortcuts and files over 500 MB. Each folder can hold up to 5 GB.</p>
        {/if}
        {#each ui.shortcuts.choices as folder ((folder.Direct ? "shared/" : "drive/") + folder.Path)}
          <div class="shortcut">
            <bdi>{displaySyncPath(folder.Path, folder.Direct)}</bdi>
            {#if folder.Unavailable}<span>Unavailable or already linked elsewhere</span>{/if}
            {#if folder.Primary}
              <span>Linked to {folder.Primary}</span>
            {:else if folder.TwoWay}
              <span>Two-way · Manage on Home</span>
            {:else if folder.Enabled || !folder.Unavailable}
              <button class="shortcut-save" onclick={() => ui.shortcuts?.save(folder)}>
                {folder.Enabled ? "Stop syncing" : "Keep offline"}
              </button>
            {/if}
          </div>
        {:else}
          <p>No folder shortcuts found in the folders you sync.</p>
        {/each}
        <button onclick={() => { ui.shortcuts = undefined; }}>Close</button>
      </div>
    {/if}
  </div>
</div>
