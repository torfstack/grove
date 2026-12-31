<script lang="ts">
  import type { Activity } from "./desktop";
  import { activityReasons, activityText, relativeActivityTime } from "./companion";
  const { row, now }: { row: Activity; now: number } = $props();
  const name = $derived(row.path.split("/").at(-1) ?? "");
  const extension = $derived(name.match(/\.([a-z0-9]{1,4})$/i)?.[1]?.toUpperCase() ?? "");
  const timestamp = $derived(new Date(row.time).toLocaleString());
</script>

<li data-reason={row.reason}>
  <details>
    <summary>
      <span class="recent-icon" data-type={extension} aria-hidden="true">{extension || "FILE"}</span>
      <span class="recent-file">
        <strong title={row.path}>{name}</strong>
        <span data-outcome={row.outcome}>{activityText(row)}</span>
      </span>
      <time datetime={row.time} title={timestamp}>{relativeActivityTime(row.time, now)}</time>
    </summary>
    <p>{[row.path, activityReasons[row.reason ?? ""], timestamp].filter(Boolean).join(" · ")}</p>
  </details>
</li>
