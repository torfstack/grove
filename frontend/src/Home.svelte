<script lang="ts">
  import Spinner from "./Spinner.svelte";
  import { ui } from "./ui.svelte";
  import Recent from "./Recent.svelte";
  import { modeLabel } from "./preferences";
  import Details from "./Details.svelte";
</script>

<section id="status" data-tone={ui.home?.tone} data-syncing={String(!!ui.home?.running && ui.view?.Stage === "ready")} hidden={ui.page !== "status"}>
  <div class="overview">
    <div class="eyebrow"><span class="dot"></span>Sync status</div>
    <h1 tabindex="-1" id="headline" aria-live="polite">{ui.home?.headline}</h1>
    <p id="summary">{ui.home?.summary}</p>
  </div>
  <div class="notice" id="attention" hidden>
    <div class="row" id="attention-actions">
      <button id="finish-disconnect" hidden>Finish disconnecting</button>
      <button id="finish-reset" hidden>Finish reset</button>
      <button id="restore" hidden>Resume download</button>
      <button id="retry" hidden>Retry setup</button>
      <button id="conflicts-open" hidden>Review conflicts</button>
      <button id="check-account" aria-busy={ui.checkingAccount} hidden>Check account<Spinner active={ui.checkingAccount} /></button>
      <button id="watch-recover" hidden>Turn off local file watching</button>
      <button id="edit" hidden>Edit setup choices</button>
    </div>
    <p id="status-message" role="status">{ui.message}</p>
  </div>
  <div id="drive-folder" hidden={!ui.view?.Destination}>
    <div>
      <strong>My Drive</strong>
      <span id="folder-direction" class="muted">{modeLabel(ui.view?.TwoWay)}</span>
      <p id="folder-path" class="muted" title={ui.view?.Destination}>{ui.view?.Destination}</p>
    </div>
    <button id="open-folder" aria-describedby="folder-path" hidden={ui.view?.Stage !== "ready" || !ui.view.ConnectionKey || !ui.view.Destination}><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M2 5h8l2 3h10v12H2zM2 11h20"/></svg>Open folder</button>
  </div>
  <Recent />
  <details id="sync-details">
    <summary id="details-toggle">Sync details</summary>
    <div id="transfers" hidden>
      <h2 id="transfer-heading">{ui.home?.running ? "Pending transfers" : "Last attempt"}</h2>
      <Details id="counts" />
    </div>
    <Details id="status-details" />
  </details>
  <div class="row" id="controls" hidden>
    <button id="now"><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M3 4v6h6M3 10a9 9 0 0 1 17-2M21 20v-6h-6m6 0a9 9 0 0 1-17 2"/></svg><span id="now-label">Sync now</span></button>
    <button id="pause"><svg aria-hidden="true" viewBox="0 0 24 24"><path class="bars" d="M8 5v14M16 5v14"/><path class="play" d="M6 4v16l13-8z"/></svg><span id="pause-label">Pause sync</span></button>
  </div>
</section>
