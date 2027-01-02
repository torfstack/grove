<script lang="ts">
  import { ui } from "./ui.svelte";

  import Details from "./Details.svelte";
</script>

<section id="account" hidden={ui.page !== "account"}>
  <h1 tabindex="-1">Account</h1>
  <p class="muted" id="account-access" role="status" hidden></p>
  <button id="other-account" hidden={!ui.view?.AccountNumber}>{ui.view?.OtherConfigured ? "Open account " : "Set up account "}{3 - (ui.view?.AccountNumber ?? 1)}</button>
  <Details id="account-details" />
  <p>To restore Google access, sign in with the same account. Your sync settings and files stay in place.</p>
  <div class="row">
    <button id="reauthorize">Sign in again</button>
    <button id="cancel-reauthorize" hidden>Cancel sign-in</button>
  </div>
  <p id="reauthorize-result" role="status"></p>
  <div hidden={ui.view?.MacSync}>
  <p>Disconnecting stops background sync, turns off start at login and removes this desktop connection’s saved Google credentials. Your local files, sync history and Drive files stay in place.</p>
  <p>To switch accounts, disconnect first. Then sign in with Google and choose a new empty folder. Canceling the new sign-in leaves Grove disconnected.</p>
  <div class="row">
    <button id="disconnect">Disconnect…</button>
    <button id="switch">Switch account…</button>
  </div>
  <div class="card" id="account-confirm" hidden>
    <p id="account-question"></p>
    <button id="account-cancel">Cancel</button>
    <button id="account-apply" class="primary">Confirm disconnect</button>
  </div>
  <div id="reset-section">
    <h2>Start over</h2>
    <p>Clear this connection’s settings and history. Keep your local files and everything in Google Drive.</p>
    <button id="reset-open">Reset Grove…</button>
  </div>
  </div>
  <dialog id="reset-review" aria-labelledby="reset-title" aria-describedby="reset-impact">
    <h2 id="reset-title">Reset Grove for this account?</h2>
    <!-- Keyboard users need to scroll the reset warning before confirming. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div id="reset-body" tabindex="0">
      <Details id="reset-details" />
      <p id="reset-impact">Grove will stop sync and login startup, clear this account’s saved sign-in, settings and history, and restore the System theme.</p>
      <p><strong>Local and Drive files stay in place.</strong> Unsynced edits stay local. Setup requires an empty folder.</p>
    </div>
    <div class="row">
      <button id="reset-cancel">Cancel</button>
      <button id="reset-apply">Reset Grove</button>
    </div>
  </dialog>
</section>
