<script lang="ts">
  import Spinner from "./Spinner.svelte";
  import { ui } from "./ui.svelte";
  import { settingsSummary } from "./preferences";
  import { openAccount } from "./account";
  import { showSettings } from "./settings";
  import Schedule from "./Schedule.svelte";
  import Bandwidth from "./Bandwidth.svelte";
  import Drive from "./Drive.svelte";
  import Exclusions from "./Exclusions.svelte";
  import Help from "./Help.svelte";

  const summary = $derived(ui.view ? settingsSummary(ui.view) : []);
  function openSection(id: string) {
    if (ui.busy || !ui.view) return;
    if (id === "account") void openAccount(true);
    else showSettings(id, ui.view);
  }
</script>

<section id="settings" hidden={ui.page !== "settings"}>
  <h1 tabindex="-1" id="settings-title">{summary.find(row => row.id === ui.section)?.label ?? "Settings"}</h1>
  <div id="appearance" hidden={!!ui.section}>
    <div class="theme-row" role="radiogroup" aria-labelledby="theme-label">
      <strong id="theme-label">Theme</strong>
      <div class="theme-options">
        <label><input id="theme-system" type="radio" name="theme" value="system" checked>System</label>
        <label><input id="theme-light" type="radio" name="theme" value="light">Light</label>
        <label><input id="theme-dark" type="radio" name="theme" value="dark">Dark</label>
      </div>
    </div>
    <p id="theme-notice" role="status"></p>
  </div>
  <p class="muted" id="settings-access" role="status" hidden></p>
  <div id="settings-summary" hidden={!!ui.section} class="preferences-list">
    {#each summary as row, index (row.id)}
      <button id={row.id === "account" ? "account-open" : "settings-" + row.id}
        aria-busy={row.id === "account" && ui.checkingAccount} class="preferences-row" style:--delay={index * 24 + "ms"}
        data-preference={row.id} onclick={() => openSection(row.id)}>
        <span class="preferences-icon">
          <svg aria-hidden="true" viewBox="0 0 24 24">
            {#if row.id === "account"}
              <circle cx="12" cy="7" r="4"/><path d="M4 21a8 7 0 0 1 16 0"/>
            {:else if row.id === "drive"}
              <path d="M3 19V5h7l3 3h8v11z"/>
            {:else if row.id === "schedule"}
              <circle cx="12" cy="12" r="9"/><path d="M12 6v6l4 2"/>
            {:else if row.id === "bandwidth"}
              <path d="M4 16h16M4 8h16m-5-5 5 5-5 5m-6-2-5 5 5 5"/>
            {:else if row.id === "activity"}
              <path d="M2 12h5l3-9 4 18 3-9h5"/>
            {:else if row.id === "help"}
              <circle cx="12" cy="12" r="9"/><path d="M9 9a3 3 0 1 1 4 3l-1 1v1m0 3h.01"/>
            {/if}
          </svg>
        </span>
        <span><strong>{row.label}<Spinner active={row.id === "account" && ui.checkingAccount} /></strong><span class="preferences-value" id={"preference-" + row.id}>{row.value}</span></span>
        <svg aria-hidden="true" viewBox="0 0 24 24"><path d="m9 6 6 6-6 6"/></svg>
      </button>
    {/each}
  </div>
  <Schedule />
  <Bandwidth />
  <Drive />
  <Exclusions />
  <Help />
</section>
