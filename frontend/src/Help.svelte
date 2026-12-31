<script lang="ts">
  import { ui } from "./ui.svelte";

  import Details from "./Details.svelte";
</script>

<div id="settings-help-panel" hidden={ui.section !== "help"}>
  <Details id="settings-help-details" />
  <div id="diagnostics-tools">
    <button id="export-diagnostics">Save diagnostics locally</button>
    <p class="muted">Saves service status, recovery flags and sync counts. No file names or account details. Nothing is sent.</p>
    <p id="diagnostics-result" class="muted" role="status"></p>
  </div>
</div>
