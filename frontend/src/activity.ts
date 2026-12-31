import { ui } from "./ui.svelte";
import { el } from "./dom";
import { call } from "./desktop";
import type { Activity } from "./desktop";
import { flushSync } from "svelte";
import { show } from "./navigation";
import { visibleActivity } from "./companion";

let activityRows: Activity[] = [];
let activityRequest = 0;
let recentPending = false;

export function updateActivityConnection(key = "") {
  if (key === ui.connection) return;
  ui.connection = key;
  el("diagnostics-result").textContent = "";
  activityRequest++;
  activityRows = [];
  ui.history = [];
  ui.activityInfo = "";
  ui.recent = [];
  ui.recentInfo = key ? "Loading recent changes…" : "";
}

export async function refreshRecent(revisionAtRequest: number, connectionKey: string) {
  if (recentPending) return;
  recentPending = true;
  const current = () =>
    revisionAtRequest === ui.revision && connectionKey === ui.connection && !el("status").hidden;
  try {
    const rows = await call("Activity", connectionKey);
    if (!current()) return;
    const visible = visibleActivity(rows ?? [], el("show-unchanged").checked).slice(0, 3);
    const list = el("recent-list");
    const focused = document.activeElement;
    const hadFocus = list.contains(focused);
    flushSync(() => {
      ui.recent = visible;
      ui.now = Date.now();
      ui.recentInfo = visible.length
        ? ""
        : rows?.length
          ? "Routine file checks are hidden."
          : "No recorded file activity yet.";
    });
    if (hadFocus && focused instanceof HTMLElement && document.activeElement !== focused) {
      (list.contains(focused) ? focused : el("recent-view-all")).focus({ preventScroll: true });
    }
  } catch {
    if (current()) ui.recentInfo = "Could not refresh recent changes.";
  } finally {
    recentPending = false;
  }
}

function renderActivity() {
  const outcome = el("outcome-filter").value;
  const direction = el("direction-filter").value;
  const visible = visibleActivity(activityRows, el("show-unchanged").checked);
  const matches = visible.filter(
    (row) => (!outcome || row.outcome === outcome) && (!direction || row.direction === direction),
  );
  ui.activityInfo = !activityRows.length
    ? "No recorded file activity yet."
    : !visible.length
      ? "Routine file checks are hidden. Show them in Settings → Activity and exclusions."
      : !matches.length
        ? "No matching activity."
        : "Showing " + matches.length + " of " + visible.length + " recent entries, newest first.";
  ui.history = matches;
}

export async function refreshActivity() {
  const key = ui.connection;
  const request = ++activityRequest;
  const requestRevision = ui.revision;
  const current = () =>
    request === activityRequest &&
    requestRevision === ui.revision &&
    key === ui.connection &&
    !el("activity").hidden;
  if (!key) return;
  try {
    const rows = await call("Activity", key);
    if (!current()) return;
    activityRows = rows ?? [];
    renderActivity();
  } catch {
    if (!current()) return;
    ui.history = [];
    ui.activityInfo = "Could not refresh activity.";
  }
}

export function bindActivity() {
  el("outcome-filter").onchange = el("direction-filter").onchange = () => flushSync(renderActivity);
  el("recent-view-all").onclick = () => {
    if (ui.busy) return;
    show("activity");
    ui.error = "";
    return refreshActivity();
  };
}
