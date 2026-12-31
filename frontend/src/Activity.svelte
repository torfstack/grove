<script lang="ts">
  import { ui } from "./ui.svelte";
  import { keyedActivity, directions, activityReasons } from "./companion";
</script>

<section id="activity" hidden={ui.page !== "activity"}>
  <h1 tabindex="-1">Recent activity</h1>
  <div class="row">
    <label>Outcome
      <select id="outcome-filter">
        <option value="">All outcomes</option>
        <option value="completed">Completed</option>
        <option value="skipped">Skipped</option>
        <option value="pending">Pending</option>
        <option value="interrupted">Interrupted</option>
        <option value="failed">Failed</option>
      </select>
    </label>
    <label>Direction
      <select id="direction-filter">
        <option value="">All activity</option>
        <option value="upload">Uploads</option>
        <option value="download">Downloads</option>
        <option value="sync">Sync checks and conflicts</option>
        <option value="move">Local moves</option>
        <option value="trash">Drive trash</option>
        <option value="recovery">Recovery</option>
      </select>
    </label>
  </div>
  <p class="muted" id="activity-info" role="status">{ui.activityInfo}</p>
  <ol id="activity-list">
    {#each keyedActivity(ui.history) as {key, row} (key)}
      <li data-reason={row.reason}>
        <strong>{row.path}</strong>
        <span class={row.outcome}>{directions[row.direction]} · {row.outcome}</span>
        <time datetime={row.time}>{new Date(row.time).toLocaleString()}</time>
        {#if row.reason}<span>{activityReasons[row.reason]}</span>{/if}
      </li>
    {/each}
  </ol>
</section>
