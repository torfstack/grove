<script lang="ts">
  import { ui } from "./ui.svelte";
</script>

<div id="settings-bandwidth-panel" hidden={ui.section !== "bandwidth"}>
  <div class="card">
    <fieldset aria-label="Bandwidth limits">
      <p>Each limit applies across all files in that direction. Changes take effect during active transfers.</p>
      <div class="row">
        <label>Download (KiB/s) <input id="download-rate" type="number" min="1" max="1048576" step="1" required></label>
        <label><input id="download-unlimited" type="checkbox"> Unlimited</label>
      </div>
      <div class="row">
        <label>Upload (KiB/s) <input id="upload-rate" type="number" min="1" max="1048576" step="1" required></label>
        <label><input id="upload-unlimited" type="checkbox"> Unlimited</label>
      </div>
    </fieldset>
    <button id="bandwidth-save">Save limits</button>
  </div>
</div>
