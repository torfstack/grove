<script lang="ts">
  import { onMount } from "svelte";
  import { call, type SharedItem, type SharedPreview, type View } from "./desktop";
  import { action } from "./navigation";
  import { settingsAccess } from "./preferences";
  import { status } from "./status";
  import Spinner from "./Spinner.svelte";
  import SharedChoice from "./SharedChoice.svelte";

  const { view }: { view: View } = $props();
  const editable = $derived(settingsAccess(view).edit && !view.NeedsDownload);
  let trail = $state.raw<SharedItem[]>([]);
  let items = $state.raw<SharedItem[]>([]);
  let selected = $state("");
  let query = $state("");
  let pending = $state(true);
  let failure = $state("");
  let preview = $state.raw<SharedPreview>();
  let inspecting = $state(false);
  let forward = $state(true);
  let request: { cancel?(): void } | undefined;
  let generation = 0;
  const filtered = $derived(items.filter(item =>
    [item.Name, item.Owner].some(value => value.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase()))));
  const keys = (rows: SharedItem[]) => rows.map(item => item.Key);
  const message = (error: unknown) => error instanceof Error ? error.message : String(error);

  function cancel() {
    generation++;
    request?.cancel?.();
    request = undefined;
    failure = "";
    inspecting = false;
    preview = undefined;
  }

  async function load(path: SharedItem[]) {
    cancel();
    const current = generation;
    forward = path.length >= trail.length;
    trail = path;
    items = [];
    query = selected = "";
    pending = true;
    try {
      const result = await (request = call("BrowseShared", view.ConnectionKey, keys(path)));
      if (current === generation) items = result ?? [];
    } catch (error) {
      if (current === generation) failure = message(error);
    } finally {
      if (current === generation) pending = false;
    }
  }

  onMount(() => {
    void load([]);
    return cancel;
  });

  function toggle(item: SharedItem) {
    cancel();
    selected = selected === item.Key ? "" : item.Key;
  }

  async function inspect(item: SharedItem) {
    cancel();
    const current = generation;
    inspecting = true;
    try {
      const result = await (request = call("PreviewShared", view.ConnectionKey, keys([...trail, item])));
      if (generation === current) preview = result;
    } catch (error) {
      if (generation === current) failure = message(error);
    } finally {
      if (generation === current) inspecting = false;
    }
  }

  function keep(item: SharedItem, reviewed: SharedPreview) {
    const key = view.ConnectionKey;
    return action("Saving offline choice…", async () => {
      await call("Change", key, { Action: "keep-shared", SharedTrail: keys([...trail, item]), SharedPreview: reviewed });
      try {
        if (!view.Paused) await call("Change", key, { Action: "sync" });
      } finally {
        await status();
      }
    });
  }
</script>

<div class="shared-heading-row">
  <h1 tabindex="-1">Shared with me</h1>
  <button id="shared-refresh" disabled={pending} onclick={() => load(trail)}>Refresh</button>
</div>
{#if trail.length}
  <nav class="crumbs" aria-label="Shared folder path">
    <button onclick={() => load([])}>Shared with me</button>
    {#each trail as folder, index (folder.Key)}
      <span aria-hidden="true">/</span>
      {#if index === trail.length - 1}<bdi aria-current="page">{folder.Name}</bdi>
      {:else}<button onclick={() => load(trail.slice(0, index + 1))}><bdi>{folder.Name}</bdi></button>{/if}
    {/each}
  </nav>
{/if}
<input type="search" id="shared-search" aria-label="Search this list by name or owner" placeholder="Search this list by name or owner" bind:value={query} oninput={() => { cancel(); selected = ""; }} disabled={pending} />
{#if pending}
  <p role="status"><Spinner /> Checking shared items…</p>
{:else if failure && !selected}
  <p role="alert">{failure}</p>
  <button onclick={() => load(trail)}>Try again</button>
{:else if !filtered.length}
  <p class="muted">{query ? "No matching items." : trail.length ? "This folder is empty." : "Nothing has been shared with you yet."}</p>
{:else}
  {#key trail}
    <div id="shared-list" class={{ back: !forward }}>
      {#each filtered as item (item.Key)}
        <div class="shared-entry">
          <div class="shared-line">
            <button class="shared-name" onclick={() => item.Folder ? load([...trail, item]) : toggle(item)}>
              <svg aria-hidden="true" viewBox="0 0 24 24">
                {#if item.Folder}<path d="M2 5h8l2 3h10v12H2zM2 11h20" />
                {:else}<path d="M5 2h9l5 5v15H5zM14 2v6h5M8 13h8M8 17h6" />{/if}
              </svg>
              <span>
                <bdi>{item.Name}</bdi>
                <small class="muted"><bdi>{item.Owner || "Owner unavailable"}</bdi> · {item.Editable ? "Editor" : "Viewer"}{item.Choice?.Enabled ? " · " + (item.Choice.Ready ? "Available offline" : "Queued") : ""}</small>
              </span>
              {#if item.Folder}<span aria-hidden="true">›</span>{/if}
            </button>
            <button class="shared-actions" aria-label={"Actions for " + item.Name} aria-expanded={selected === item.Key} onclick={() => toggle(item)}>•••</button>
          </div>
          {#if selected === item.Key}
            <div class="shared-options">
              {#if item.Choice}
                <SharedChoice {view} folder={item.Choice} allowReview={item.Editable} />
              {:else}
                <div class="row">
                  <button class="shared-online" onclick={() => action("Opening Drive…", () => call("OpenShared", view.ConnectionKey, keys([...trail, item])))}>Open in Drive</button>
                  {#if item.Reason}<span class="muted">{item.Reason}</span>
                  {:else if !preview}
                    <button class="shared-preview" disabled={!editable || inspecting} onclick={() => inspect(item)}><Spinner active={inspecting} />{inspecting ? "Checking…" : "Keep offline"}</button>
                  {/if}
                </div>
                {#if failure}<p role="alert">{failure}</p>{/if}
                {#if preview}
                  <p>{preview.Count} {preview.Count === 1 ? "file" : "files"} · {new Intl.NumberFormat().format(preview.Bytes)} bytes · {preview.Skipped} skipped</p>
                  <p>Download only · <bdi>{preview.Destination}</bdi></p>
                  {#if preview.Folder}<p>Includes future additions. Limits are 500 MB per file and 5 GB per folder.</p>{/if}
                  <div class="row">
                    <button onclick={cancel}>Cancel</button>
                    <button id="shared-confirm" class="primary" disabled={!editable} onclick={() => preview && keep(item, preview)}>Confirm download</button>
                  </div>
                {/if}
              {/if}
            </div>
          {/if}
        </div>
      {/each}
    </div>
  {/key}
{/if}
