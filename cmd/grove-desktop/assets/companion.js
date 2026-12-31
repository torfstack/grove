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
