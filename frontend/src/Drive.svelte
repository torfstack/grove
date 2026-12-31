<script lang="ts">
  import { ui } from "./ui.svelte";

  import Details from "./Details.svelte";
</script>

<div id="settings-drive-panel" hidden={ui.section !== "drive"}>
  <Details id="settings-drive-details" />
  <div class="card">
    <strong id="current-mode"></strong>
    <p id="mode-help"></p>
    <button id="mode-toggle">Review direction change</button>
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
</div>
