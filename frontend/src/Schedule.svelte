<script lang="ts">
  import PreferenceCheckbox from "./PreferenceCheckbox.svelte";
  import { ui } from "./ui.svelte";
</script>

<div id="settings-schedule-panel" hidden={ui.section !== "schedule"}>
  <div class="card">
    <label>Sync interval
      <select id="interval">
        <option value="60">1 minute</option>
        <option value="300">5 minutes</option>
        <option value="900">15 minutes</option>
        <option value="3600">1 hour</option>
        <option value="">Custom seconds</option>
      </select>
    </label>
    <label>Seconds between scheduled syncs <input id="seconds" type="number" min="1" required></label>
    <button id="interval-save">Save interval</button>
    <div class="schedule-options">
      <div id="watch-settings" hidden={ui.view?.MacSync || !ui.view?.TwoWay}>
        <PreferenceCheckbox id="watch-toggle" field="WatchLocal" label="Watch for local file changes"
          on="watch-on" off="watch-off" help="watch-help" />
        <p id="watch-help">Sync shortly after you edit a file. Scheduled syncs still check Drive and catch missed edits.</p>
      </div>
      <PreferenceCheckbox id="login-toggle" field="AtLogin" label="Start at login" on="login-on" off="login-off" />
      {#if ui.view?.MacSync}
        <p>Start background sync when you log in to this Mac. Changing this setting leaves the current session running. Closing the window keeps Grove in the menu bar. Quitting Grove leaves sync running.</p>
      {/if}
    </div>
  </div>
</div>
