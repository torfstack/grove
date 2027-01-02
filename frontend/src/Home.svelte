<script lang="ts">
  import Spinner from "./Spinner.svelte";
  import { ui } from "./ui.svelte";
  import SharedFolders from "./SharedFolders.svelte";
  import Recent from "./Recent.svelte";
  import { modeLabel } from "./preferences";
  import Details from "./Details.svelte";
  import Landscape from "./Landscape.svelte";
  import SkippedFiles from "./SkippedFiles.svelte";
  import TransferBar from "./TransferBar.svelte";

  const attempt = $derived(ui.page === "status" && ui.home?.running && ui.home.tone === "active"
    ? ui.view?.Sync.last_recorded : undefined);
  const scenic = $derived(ui.home?.tone === "healthy" || ui.home?.tone === "active" || ui.home?.tone === "quiet");
  let mark: HTMLSpanElement;
  let wasSyncing = false;
  $effect(() => {
    const home = ui.page === "status" ? ui.home : undefined;
    if (wasSyncing && home?.tone === "healthy" && !window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      mark.animate([
        { opacity: 0, transform: "translateY(-.22em) rotate(-65deg) scale(.25)" },
        { offset: .65, transform: "translateY(-.22em) rotate(-45deg) scale(1.3)" },
        { opacity: 1, transform: "translateY(-.22em) rotate(-45deg)" },
      ], { duration: 480, easing: "cubic-bezier(.21,.85,.23,1)" });
    }
    wasSyncing = home?.tone === "active" && home.running;
  });
</script>

<section id="status" data-tone={ui.home?.tone} data-syncing={String(!!ui.home?.running && ui.view?.Stage === "ready")} hidden={ui.page !== "status"}>
  <div class="overview">
    {#if ui.page === "status" && scenic}
      <Landscape />
    {/if}
    <div class="eyebrow"><span class="dot"></span>Sync status</div>
    <h1 tabindex="-1" id="headline" aria-live="polite"><span bind:this={mark} class="checkmark" aria-hidden="true"></span>{ui.home?.headline}</h1>
    <p id="summary">{ui.home?.summary}</p>
  </div>
  {#if attempt?.transfers && attempt.pending && (attempt.pending.downloads || attempt.pending.uploads)}
    <section id="meters" aria-label="Transfers">
      <TransferBar direction={attempt.transfers.downloads} left={attempt.pending.downloads} />
      <TransferBar upload direction={attempt.transfers.uploads} left={attempt.pending.uploads} />
    </section>
  {/if}
  {#if ui.view?.ManualLoad}
    <div class="card" id="manual-load">
      <strong>Start background sync</strong>
      <p>Run this command in Terminal once per login. Closing Grove keeps sync running.</p>
      <code style="user-select: text; overflow-wrap: anywhere">launchctl bootstrap "gui/$(id -u)" "$HOME/Library/Application Support/Grove/LaunchAgents/com.torfstack.groved.desktop{ui.view.AccountNumber === 2 ? "2" : ""}.plist"</code>
      {#if ui.view.Stage === "service"}<p>When the service starts, choose Retry setup.</p>{/if}
    </div>
  {/if}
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
  {#if ui.view?.Stage === "ready" && ui.view.SkippedFiles?.length}
    <SkippedFiles files={ui.view.SkippedFiles} />
  {/if}
  <div id="drive-folder" hidden={!ui.view?.Destination}>
    <div>
      <strong>My Drive</strong>
      <span id="folder-direction" class="muted">{modeLabel(ui.view?.TwoWay)}</span>
      <p id="folder-path" class="muted" title={ui.view?.Destination}>{ui.view?.Destination}</p>
    </div>
    <button id="open-folder" aria-describedby="folder-path" hidden={ui.view?.Stage !== "ready" || !ui.view.ConnectionKey || !ui.view.Destination}><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M2 5h8l2 3h10v12H2zM2 11h20"/></svg>Open folder</button>
  </div>
  {#if ui.view?.Stage === "ready" && ui.view.ConnectionKey}
    {#key ui.view.ConnectionKey}
      <SharedFolders view={ui.view} />
    {/key}
  {/if}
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
