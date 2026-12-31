<script lang="ts">
  import PreferenceCheckbox from "./PreferenceCheckbox.svelte";
  import { ui } from "./ui.svelte";
</script>

<div id="settings-activity-panel" hidden={ui.section !== "activity"}>
  <div class="card">
    <PreferenceCheckbox id="show-unchanged" field="ShowUnchanged" label="Show routine file checks"
      on="show-unchanged" off="hide-unchanged" help="routine-checks" />
    <p id="routine-checks" class="muted">Include skipped files that stayed the same or had only metadata changes.</p>
  </div>
  <h2>Exclusions</h2>
  <div class="card">
    <button id="ignore-open">Edit ignore patterns</button>
    <div id="ignore-editor" hidden>
      <p>Skip matching files and folders in both directions. Existing copies stay in place.</p>
      <label class="block">One pattern per line
        <textarea id="ignore-rules" rows="5" spellcheck="false" placeholder="*.tmp&#10;node_modules/&#10;/build/"></textarea>
      </label>
      <p>Use * for text, ? for one character and ** for multiple folders. Start with / for the sync root or end with / for folders only. Lines starting with # are comments.</p>
      <button id="ignore-preview">Preview matches</button>
      <p id="ignore-count" role="status"></p>
      <ul id="ignore-paths">
        {#each ui.ignorePaths as path, i (i)}<li>{path}</li>{/each}
      </ul>
      <p>Removing rules checks local changes before uploads resume. While rules apply, review file deletions and restore missing folders.</p>
      <button id="ignore-save" disabled>Save patterns</button>
    </div>
  </div>
</div>
