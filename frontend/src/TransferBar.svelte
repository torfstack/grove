<script lang="ts">
  import type { TransferDirection } from "./desktop";

  const { direction, left, upload = false }: { direction: TransferDirection; left: number; upload?: boolean } = $props();

  function size(bytes: number) {
    const units = ["B", "kB", "MB", "GB", "TB", "PB", "EB"];
    let unit = 0;
    while (bytes >= 1000 && unit < units.length - 1) {
      bytes /= 1000;
      unit++;
    }
    return Number(bytes.toFixed(bytes < 100 ? 1 : 0)) + " " + units[unit];
  }

  const name = $derived(upload ? "Uploads" : "Downloads");
  const done = $derived(left === 0);
  const queued = $derived(!done && direction.bytes === 0 && left === direction.files);
  const known = $derived(direction.total > 0 && direction.bytes <= direction.total);
  const percent = $derived.by(() => {
    if (done) return 100;
    if (queued) return 0;
    if (known) return Math.min(99, Math.floor(direction.bytes / direction.total * 100));
    return undefined;
  });
  const files = $derived(direction.files === 1 ? "1 file" : direction.files + " files");
  const amount = $derived(size(direction.bytes) + (known ? " / " + size(direction.total) : ""));
  const label = $derived(done ? "Complete" : queued ? "Queued" : amount);
</script>

{#if direction.files}
  <article class={{ upload }}>
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path d={upload ? "M12 17V3m-6 6 6-6 6 6M4 20h16" : "M12 3v14m-6-6 6 6 6-6M4 20h16"} />
    </svg>
    <h2>
      {done || queued ? name : upload ? "Uploading" : "Downloading"}
      <span>{label}{#if !done && !queued && percent !== undefined}<strong>{percent}%</strong>{/if}</span>
    </h2>
    <div class={["track", { unknown: percent === undefined }]} role="progressbar"
      aria-label={name} aria-valuenow={percent} aria-valuetext={done || queued || !known ? label : percent + "% · " + amount}>
      <i style:width={(percent ?? 34) + "%"}></i>
    </div>
    <footer>
      {#if done}
        {files} · {size(direction.bytes)}
      {:else if queued}
        {files} waiting
      {:else}
        {direction.files - left} of {files} complete · {known && direction.bytes === direction.total ? "Finishing…" : size(direction.rate) + "/s"}
      {/if}
    </footer>
  </article>
{/if}
