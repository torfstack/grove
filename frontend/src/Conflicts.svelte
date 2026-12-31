<script lang="ts">
  import { ui } from "./ui.svelte";
  import type { Candidate, Conflict } from "./desktop";
  function candidateLabel(review: Conflict, candidate: Candidate) {
    const local = candidate.side === "local";
    if (review.Deletion) return local ? "Keep local deletion" : "Restore from Drive";
    const name = local ? "Local file" : "Drive version " + candidate.ordinal;
    return [name, candidate.size.toLocaleString() + " bytes", candidate.modified_time].filter(Boolean).join(" · ");
  }
  import Details from "./Details.svelte";
</script>

<section id="conflicts" hidden={ui.page !== "conflicts"}>
  <h1 tabindex="-1">Review conflicts</h1>
  <button id="conflicts-back">Back to status</button>
  <p id="conflicts-help"></p>
  <div id="conflict-list">
    {#each ui.review?.conflicts ?? [] as review (review.Detail.id)}
      <article class="card">
        <h2>{review.Detail.path}</h2>
        {#if review.Deletion}
          Affected Drive items
          <ul>{#each review.DrivePaths ?? [] as path, i (i)}<li>{path}</li>{/each}</ul>
        {/if}
        {#each review.Detail.candidates as candidate, i (i)}
          {@const label = candidateLabel(review, candidate)}
          <button disabled={!ui.review?.ready || review.Pending || (candidate.side === "local" && !review.LocalAllowed)}
            onclick={event => ui.review?.choose(review, candidate, label, event.currentTarget)}>{label}{candidate.selected ? " (selected)" : ""}</button>
        {/each}
        {#if !review.LocalAllowed}Both files were added independently. Only the Drive version can be kept here.{/if}
        {#if review.Pending}A choice is already recorded. Check sync status before continuing.{/if}
      </article>
    {/each}
  </div>
</section>
<section id="confirm-resolution" hidden={ui.page !== "confirm-resolution"}>
  <h1 tabindex="-1">Confirm resolution</h1>
  <Details id="resolution-details" />
  <p id="resolution-effect"></p>
  <p>Grove will run a sync, which may also apply other pending changes. This choice can’t be undone in Grove.</p>
  <div class="row">
    <button id="resolution-cancel">Cancel</button>
    <button id="resolution-apply" class="primary">Confirm and sync</button>
  </div>
</section>
