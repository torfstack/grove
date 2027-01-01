<script lang="ts">
  import type { View } from "./desktop";
  import { show } from "./navigation";
  import SharedChoice from "./SharedChoice.svelte";
  const { view }: { view: View } = $props();
</script>

<section id="shared-folders" aria-labelledby="shared-heading">
  <div class="shared-heading-row">
    <h2 id="shared-heading">Shared with me</h2>
    <button id="shared-browse" onclick={() => show("shared")}>Browse →</button>
  </div>
  {#each view.Shortcuts ?? [] as folder (folder.Key + (folder.Direct ? "/shared/" : "/drive/") + folder.Path)}
    <SharedChoice {view} {folder} />
  {/each}
</section>
