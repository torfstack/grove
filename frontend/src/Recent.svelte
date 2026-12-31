<script lang="ts">
  import { ui } from "./ui.svelte";
  import { keyedActivity } from "./companion";
  import RecentItem from "./RecentItem.svelte";
</script>

<section id="recent-changes" aria-labelledby="recent-heading" hidden={!ui.connection}>
  <div class="recent-header">
    <h2 id="recent-heading">Recent changes</h2>
    <button id="recent-view-all">View all</button>
  </div>
  <p id="recent-info" class="muted" role="status" hidden={!ui.recentInfo}>{ui.recentInfo}</p>
  <ol id="recent-list">
    {#each keyedActivity(ui.recent) as {key, row} (key)}
      <RecentItem {row} now={ui.now} />
    {/each}
  </ol>
</section>
