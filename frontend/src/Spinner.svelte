<script lang="ts">
  const { active = true }: { active?: boolean } = $props();
</script>

{#if active}<span class="spinner" aria-hidden="true"></span>{/if}
