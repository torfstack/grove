<script lang="ts">
  import { ui } from "./ui.svelte";
  import { selectFolder, enterFolder } from "./setup";
  import Details from "./Details.svelte";
</script>

<section id="setup" hidden={ui.page !== "setup"}>
  <h1 tabindex="-1">Set up sync</h1>
  <p>Choose a Drive root and an empty local destination. Reconnect to change direction.</p>
  <div class="card">
    <div class="row"><strong>My Drive</strong><button id="refresh-folders">Refresh</button><button id="reconnect">Reconnect Google account</button></div>
    <p id="root"></p>
    <fieldset>
      <legend id="direction"></legend>
      <label><input type="radio" name="scope" value="all" checked> Entire root</label>
      <label id="selective"><input type="radio" name="scope" value="selected"> Selected folders</label>
    </fieldset>
    <div class="row"><span id="current"></span><button id="up">Up</button><button id="use-root">Use this folder as root</button></div>
    <ul id="folders" aria-label="Drive folders">
      {#each ui.folders as folder (folder.ID)}
        <li>
          {#if folder.selectable}
            <input type="checkbox" aria-label={"Sync " + folder.Path} checked={folder.checked}
              disabled={folder.disabled} onchange={event => selectFolder(folder.ID, event.currentTarget.checked)}>
          {/if}
          <button onclick={() => enterFolder(folder.ID)}>{folder.Path.split("/").at(-1)}</button>
        </li>
      {:else}
        {#if ui.browsed}<li>No folders here.</li>{/if}
      {/each}
    </ul>
    <p id="selection" class="muted"></p>
  </div>
  <div class="card">
    <div class="row"><strong>Local destination</strong><button id="destination">Choose folder</button></div>
    <p id="destination-path" class="muted">Choose an empty folder.</p>
    <label hidden={ui.view?.ReviewOnly || ui.view?.MacSync}><input id="login" type="checkbox" checked> Start sync at login</label>
  </div>
  <button id="start" class="primary" disabled>Review setup</button>
</section>
<section id="review" hidden={ui.page !== "review"}>
  <h1 tabindex="-1">Review setup</h1>
  <Details id="review-details" />
  {#if ui.view?.ReviewOnly}
    <p>This build stops at review. Your sign-in is saved in Keychain. Folder choices last until you close the window.</p>
  {:else if ui.view?.MacSync}
    <p>Grove will prepare this folder and show a Terminal command to start background sync. Two-way setup downloads your selection first. Closing Grove leaves the service running.</p>
  {/if}
  <div class="row"><button id="back">Back</button><button id="confirm" hidden={ui.view?.ReviewOnly} class="primary">Start sync</button></div>
</section>
