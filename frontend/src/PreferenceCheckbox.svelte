<script lang="ts">
  import { ui } from "./ui.svelte";
  import type { Change } from "./desktop";
  import { saveSetting } from "./settings";

  interface Props {
    id: string;
    field: "AtLogin" | "WatchLocal" | "ShowUnchanged";
    label: string;
    help?: string;
    on: Change["Action"];
    off: Change["Action"];
  }
  const { id, field, label, help, on, off }: Props = $props();
  const value = $derived(ui.view?.[field]);

  async function change(input: HTMLInputElement) {
    if (ui.view && !ui.busy) await saveSetting(ui.view, input.checked ? on : off);
    input.checked = !!ui.view?.[field];
  }
</script>

<label>
  <input {id} type="checkbox" aria-describedby={help} checked={!!value} indeterminate={value === undefined}
    onchange={event => change(event.currentTarget)}>
  {label}{#if value === undefined} (unavailable){/if}
</label>
