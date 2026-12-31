<script lang="ts">
  import { ui } from "./ui.svelte";
  const { id }: { id: string } = $props();
</script>

<dl {id}>
  {#each ui.details[id] ?? [] as [label, value], i (i)}
    {#if id === "counts"}
      <div><dt>{label}</dt><dd>{value ?? ""}</dd></div>
    {:else}
      <dt>{label}</dt><dd>{value ?? ""}</dd>
    {/if}
  {/each}
</dl>
