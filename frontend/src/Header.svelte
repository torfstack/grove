<script lang="ts">
  import Spinner from "./Spinner.svelte";
  import { ui } from "./ui.svelte";
  import { settingsAccess } from "./preferences";
  const access = $derived(ui.view && settingsAccess(ui.view));
</script>

<header>
  <div class="bar">
    <strong class="brand">
      <img width="34" height="34" src="/pines.svg" alt="">
      <svg class="sync-mark" width="34" height="34" viewBox="0 0 100 100" aria-hidden="true">
        <g transform="translate(4 4) scale(0.91)">
          <path fill="currentColor" d="M27 12 Q31 6 35 12 L50 34 Q52 38 49 41 L41 45 L45 71 Q47 78 40 78 H38 V89 Q38 93 34 93 H25 Q21 93 21 89 V78 H9 C5 78 3.5 75 6 71 L21 45 H13 Q7 45 10 40 Z"/>
          <g fill="none" stroke="currentColor" stroke-width="9.5" stroke-linecap="round" stroke-linejoin="round">
            <path class="outgoing" d="M56 52H90L78 40"/>
            <path class="incoming" d="M90 72H56L68 84"/>
          </g>
        </g>
      </svg>
      Grove
      <span id="account-label" hidden={!ui.view?.AccountNumber || (!ui.view.MacSync && !ui.view.OtherConfigured)}>Account {ui.view?.AccountNumber}</span>
    </strong>
    <div class="feedback">
      <span role="status" class="loading" title={ui.progress}>
        {#if ui.progress && ui.progressLocation !== "message"}
          {#if ui.progressLocation === "header"}<Spinner />{/if}
          <span class="announcement">{ui.progress}</span>
        {/if}
      </span>
      <span id="save-status" role="status" class={{ pill: true, visible: ui.showSaving }}>
        {#if ui.saving}<Spinner /><span class="caption">Saving…</span>{/if}
      </span>
      <span id="saved-status" role="status" style:--saved-duration={ui.savedDuration + "ms"}>
        {#key ui.savedTimer}
          {#if ui.savedTimer !== undefined}
            <span class="pill"><span aria-hidden="true">✓</span><span class="caption">Saved</span></span>
          {/if}
        {/key}
      </span>
    </div>
    <nav aria-label="Grove" hidden={!["status", "shared", "activity", "settings", "account"].includes(ui.page ?? "")}>
      <button id="status-open" hidden={ui.page !== "shared" && ui.page !== "activity" && (ui.page !== "account" || ui.accountFromSettings)}>← Back</button>
      <button id="settings-back" hidden={ui.page !== "settings" || !!ui.section}>← Back</button>
      <button id="section-back" hidden={!(ui.page === "settings" && ui.section) && !(ui.page === "account" && ui.accountFromSettings)}>← Settings</button>
      <button id="settings-open" hidden={ui.page !== "status" || !access?.edit}><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M3 7h3m6 0h9M3 17h9m6 0h3"/><circle cx="9" cy="7" r="3"/><circle cx="15" cy="17" r="3"/></svg> Settings</button>
      <button id="preferences-open" hidden={ui.page !== "status" || !access?.inspect || access.edit}><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M3 7h3m6 0h9M3 17h9m6 0h3"/><circle cx="9" cy="7" r="3"/><circle cx="15" cy="17" r="3"/></svg> Settings</button>
    </nav>
  </div>
</header>
