export function diagnosis(last) {
  if (last?.outcome === "cancelled") return ["Sync interrupted", "The last sync stopped before it finished. Check Activity for transfers with an unknown result."];
  if (last?.outcome !== "failed") return null;
  switch (last.reason) {
    case "authentication_required":
      return ["Google sign-in needed", "Unlock your login keyring and retry sync. If Google still needs permission, open Account and choose Sign in again with the same account. Keep your local folder and saved profile in place."];
    case "sync_timeout":
      return ["Sync timed out", "Check your connection and any bandwidth limits before trying again."];
    case "connection_failed":
      return ["Connection failed", "Check your network and wait for Drive to become reachable."];
    case "drive_permission_denied":
      return ["Drive access denied", "Check Activity for the affected item. Ask its owner for access or check the permissions granted to Grove."];
    case "local_permission_denied":
      return ["Local access denied", "Check Activity and verify that Grove can read and write the local folder and profile."];
    default:
      return ["Sync failed", "Grove could not identify the cause. Check Activity and available disk space before trying again."];
  }
}

export function isActive(view) {
  return view.Service === "active" && view.Sync.owner === "active";
}

export function needsRestore(view) {
  return view.Stage === "ready" && view.TwoWay && view.Sync.profile?.population_complete === false;
}

function relativeDuration(ms, round) {
  const minutes = round(ms / 60000);
  if (minutes < 60) return minutes + " min";
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return hours + " hr";
  const days = Math.floor(hours / 24);
  return days + (days === 1 ? " day" : " days");
}

export function homeStatus(view, nowMs) {
  const {last_recorded: last, profile, profile_state: profileState} = view.Sync;
  const state = (headline, tone, summary = "", running = false) => ({headline, summary, tone, running});
  const active = isActive(view);
  const running = active && last?.phase === "syncing";
  let progress = "";
  if (running) {
    progress = last.pending
      ? last.pending.downloads + " downloads · " + last.pending.uploads + " uploads pending"
      : "Checking files and changes";
  }
  if (view.Stage === "reset") return state("Finish resetting Grove", "warning");
  if (view.Stage === "disconnect") return state("Finish disconnecting", "warning", progress, running);
  if (view.Stage === "error") return state("Status unavailable", "warning", progress, running);
  if (view.Stage !== "ready") return state("Setup incomplete", "warning", progress, running);
  if (!active) return state(view.Service === "inactive" ? "Service stopped" : "Service unavailable", "warning");
  if (running) return state(view.Paused ? "Pausing after this sync" : "Syncing files", "active", progress, running);
  if (view.Paused) return state("Sync paused", "quiet");
  if (needsRestore(view) || profile?.recovery_pending) return state("Recovery pending", "warning");
  if (profile?.conflict_count) return state("Conflicts need review", "warning");
  if (view.Message) return state("Status unavailable", "warning");
  if (view.Queued) return state("Sync queued", "active");
  const problem = last?.attempt_finished_at && diagnosis(last);
  if (problem) return state(problem[0], "warning");
  if (last?.remote_outcome === "failed") return state("Drive check failed", "warning");
  if (last?.outcome === "busy") return state("Profile busy", "warning");
  if (last?.phase === "starting") return state("Starting sync", "active");
  if (last?.phase !== "waiting") return state("Waiting for status", "quiet");
  const next = Date.parse(last.next_attempt_at);
  if (next < nowMs) return state("Next check overdue", "warning");
  if (view.NeedsDownload) return state("Download pending", "idle");
  const finish = Date.parse(last.attempt_finished_at);
  if (profileState !== "available" || profile?.population_complete !== true ||
      last.outcome !== "completed" || last.reason || !Number.isFinite(finish) ||
      finish > nowMs || !Number.isFinite(next)) return state("Waiting for next sync", "idle");
  const headline = nowMs - finish < 60000
    ? "Synced just now"
    : "Synced " + relativeDuration(nowMs - finish, Math.floor) + " ago";
  const summary = next === nowMs
    ? "Next check due now"
    : "Next check in " + relativeDuration(next - nowMs, Math.ceil);
  return state(headline, "healthy", summary);
}

export const activityReasons = {
  checksum: "Downloaded size or checksum did not match Drive",
  unchanged: "File unchanged",
  metadata: "Only metadata changed",
  conflict: "Conflicting versions need review",
  "remote-changed": "The Drive version changed",
  missing: "Drive could not find this item",
  rejected: "Drive rejected the change",
  permission: "Permission denied",
  timeout: "The operation timed out",
  unverified: "Grove could not verify the result. Check sync status before retrying.",
  recovery: "Recovery needs attention",
  interrupted: "No final result was recorded",
};
export const directions = {upload: "Upload", download: "Download", sync: "Sync", move: "Local move", trash: "Drive trash", recovery: "Recovery"};

export function visibleActivity(rows, showRoutineChecks) {
  return showRoutineChecks ? rows : rows.filter(row =>
    row.outcome !== "skipped" || !["unchanged", "metadata"].includes(row.reason));
}

const completedTransfers = {upload: "Uploaded", download: "Downloaded", move: "Moved locally", trash: "Moved to Drive Trash"};

function activityText(row) {
  if (row.outcome === "skipped" && row.reason === "conflict") return "Skipped · Conflict";
  return (row.outcome === "completed" && completedTransfers[row.direction]) ||
    directions[row.direction] + " · " + row.outcome;
}

function relativeActivityTime(time, nowMs) {
  const elapsed = nowMs - Date.parse(time);
  return elapsed < 60000 ? "Just now" : relativeDuration(elapsed, Math.floor) + " ago";
}

function recentItem(row) {
  const item = document.createElement("li");
  if (row.reason) item.dataset.reason = row.reason;
  const detail = document.createElement("details");
  const summary = document.createElement("summary");
  const icon = document.createElement("span");
  const label = document.createElement("span");
  const file = document.createElement("strong");
  const result = document.createElement("span");
  const when = document.createElement("time");
  const name = row.path.split("/").at(-1);
  const extension = name.match(/\.([a-z0-9]{1,4})$/i)?.[1]?.toUpperCase();
  icon.className = "recent-icon";
  icon.dataset.type = extension ?? "";
  icon.textContent = extension ?? "FILE";
  icon.setAttribute("aria-hidden", "true");
  file.textContent = name;
  file.title = row.path;
  result.textContent = activityText(row);
  result.dataset.outcome = row.outcome;
  label.className = "recent-file";
  label.append(file, result);
  when.dateTime = row.time;
  when.title = new Date(row.time).toLocaleString();
  summary.append(icon, label, when);
  const description = document.createElement("p");
  description.textContent = [row.path, activityReasons[row.reason], when.title].filter(Boolean).join(" · ");
  detail.append(summary, description);
  item.append(detail);
  return item;
}

export function renderRecent(list, rows, nowMs, focusFallback) {
  const retained = Array.from(list.children);
  const focused = document.activeElement;
  const hadFocus = list.contains(focused);
  rows.forEach((row, index) => {
    const key = JSON.stringify([row.time, row.path, row.direction, row.outcome, row.reason]);
    const oldIndex = retained.findIndex(item => item.dataset.activity === key);
    const item = oldIndex < 0 ? recentItem(row) : retained.splice(oldIndex, 1)[0];
    item.dataset.activity = key;
    const time = item.querySelector("time");
    const relative = relativeActivityTime(row.time, nowMs);
    if (time.textContent !== relative) time.textContent = relative;
    if (list.children[index] !== item) list.insertBefore(item, list.children[index] ?? null);
  });
  for (const item of retained) item.remove();
  if (hadFocus && document.activeElement !== focused) {
    const target = list.contains(focused) ? focused : focusFallback;
    target.focus({preventScroll: true});
  }
}
