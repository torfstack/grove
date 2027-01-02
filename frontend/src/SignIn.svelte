<script lang="ts">
  import Landscape from "./Landscape.svelte";
  import { ui } from "./ui.svelte";
</script>

<section id="signin" hidden={ui.page !== "signin"}>
  <div class="overview">
    {#if ui.page === "signin"}<Landscape />{/if}
    <div class="eyebrow">Welcome to Grove</div>
    <h1 tabindex="-1" id="connect-title">Connect Google Drive</h1>
    <p id="connect-help"></p>
    {#if ui.view?.ReviewOnly}
      <p class="muted">This build saves your sign-in in Keychain and lets you review folders. Sync is unavailable.</p>
    {:else if ui.view?.MacSync}
      <p class="muted">Grove saves your sign-in in Keychain. Choose your sync direction now. You can’t change it later in this build.</p>
    {/if}
  </div>
  <fieldset class="card">
    <legend>Sync direction</legend>
    <label><input type="radio" name="direction" aria-describedby="access-help" checked> Download only · read-only access</label>
    <label><input type="radio" name="direction" aria-describedby="access-help" id="two-way"> Two-way · read and write access</label>
    <p id="access-help" aria-live="polite"></p>
  </fieldset>
  <div class="row">
    <button id="connect" class="primary">Sign in with Google</button>
    <button id="cancel-signin" hidden>Cancel sign-in</button>
    <button id="back-to-folders" hidden>Back to setup</button>
  </div>
  <details id="client-help" hidden>
    <summary>Which file do I need?</summary>
    <p>Use a Desktop app OAuth client JSON from a trusted distributor or your own Google Cloud project with the Drive API enabled. Keep it outside your sync folder and leave it in place for future syncs.</p>
    <p>If you expected one-click sign-in, check that you installed a package with Google sign-in configured.</p>
  </details>
  <details id="client-options" hidden>
    <summary>Advanced sign-in options</summary>
    <p>Developers can use their own Google desktop OAuth client JSON. Keep the file in place for future syncs.</p>
    <button id="choose-client">Use a different client file</button>
  </details>
</section>
