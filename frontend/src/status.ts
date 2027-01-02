import { ui } from "./ui.svelte";
import { el } from "./dom";
import { call } from "./desktop";
import type { View, Change } from "./desktop";
import type { Rows } from "./ui.svelte";
import { action, details, show } from "./navigation";
import { homeStatus, isActive, needsRestore, diagnosis } from "./companion";
import { modeLabel, observedPreferences, sameSettings, settingsAccess } from "./preferences";
import { updateSettingsAccess, loadSettingsValues, renderSettingsSummary } from "./settings";
import { resetGrove } from "./account";
import { configureSignIn, setDirection, tree, loadFolders } from "./setup";
import { refreshRecent, refreshActivity, updateActivityConnection } from "./activity";

let statusRequest = 0;

export async function status(preserveSettings = false) {
  const request = ++statusRequest;
  const revisionAtRequest = ui.revision;
  const observation = await call("Status");
  if (request !== statusRequest || revisionAtRequest !== ui.revision) return;
  const view = observedPreferences(observation, ui.view);
  if (view.Stage !== "ready" || view.ConnectionKey !== ui.view?.ConnectionKey) el("reset-review").close();
  if (
    preserveSettings &&
    (!el("settings").hidden || !el("account").hidden) &&
    ui.view?.ConnectionKey === view.ConnectionKey &&
    settingsAccess(view).inspect
  ) {
    if (!sameSettings(ui.view, view)) loadSettingsValues(view);
    ui.view = view;
    updateSettingsAccess(view);
    renderSettingsSummary(view);
    return;
  }
  ui.view = view;
  updateActivityConnection(view.ConnectionKey);
  el("show-unchanged").checked = Boolean(view.ShowUnchanged);
  el("open-folder").onclick = () => action("", () => call("OpenFolder", view.ConnectionKey));
  if (view.Stage === "setup" || view.CanEdit) configureSignIn(view.HasGoogleClient);
  if (view.Stage === "setup") {
    setDirection(!!view.TwoWay);
    el("back-to-folders").hidden = !view.SignedIn;
    show(view.SignedIn ? "setup" : "signin");
    if (view.SignedIn && !tree) await loadFolders();
    return;
  }
  const last = view.Sync.last_recorded;
  const profile = view.Sync.profile;
  ui.home = homeStatus(view, Date.now());
  const { running } = ui.home;
  const active = isActive(view);
  const restoring = needsRestore(view);
  const problem = !running && last?.attempt_finished_at ? diagnosis(last) : null;
  const messages = [view.Message];
  if (running && view.Queued && !view.Paused) messages.push("Another sync is queued.");
  const rows: Rows = [
    ["Local destination", view.Destination || "Unavailable"],
    ["Sync direction", modeLabel(view.TwoWay)],
    ["Background service", view.Service || "Unavailable"],
    ["Start at login preference", view.AtLogin === undefined ? "Unavailable" : view.AtLogin ? "On" : "Off"],
  ];
  el("finish-disconnect").hidden = view.Stage !== "disconnect";
  el("finish-reset").hidden = view.Stage !== "reset";
  el("finish-reset").onclick = () => resetGrove({ ConnectionKey: view.ResetKey });
  el("recent-view-all").hidden = !["ready", "service"].includes(view.Stage);
  const watchRecovery = view.Stage === "ready" && view.WatchLocal && ["inactive", "failed"].includes(view.Service);
  el("watch-recover").hidden = !watchRecovery;
  if (watchRecovery)
    messages.push(
      "The service stopped with local file watching enabled. If watching failed, turn it off and restart the service.",
    );
  if (view.TwoWay && view.IntervalSeconds) rows.push(["Local file watching", view.WatchLocal ? "On" : "Off"]);
  const access = settingsAccess(view);
  el("controls").hidden = !access.edit;
  const diagnostics = el("diagnostics-tools");
  const diagnosticsTarget = el(access.inspect ? "settings-help-panel" : "sync-details");
  if (diagnostics.parentElement !== diagnosticsTarget) diagnosticsTarget.append(diagnostics);
  const now = el("now");
  now.disabled = restoring || view.Paused || view.Queued || (!!last?.manual && last.phase === "syncing");
  const recover = profile?.recovery_pending && !el("controls").hidden && !now.disabled && !running;
  const actions = el(recover ? "attention-actions" : "controls");
  const restoreFocus = now.parentElement !== actions && document.activeElement === now;
  if (now.parentElement !== actions) actions.prepend(now);
  let actionLabel = "Sync now";
  if (recover) actionLabel = "Recover and sync";
  else if (problem && profile && !restoring && !profile.conflict_count) actionLabel = "Retry sync";
  el("now-label").textContent = view.Queued && !view.Paused ? "Sync queued" : actionLabel;
  el("check-account").hidden = view.Stage !== "ready" || !problem || last?.reason !== "authentication_required";
  el("pause-label").textContent = view.Paused ? "Resume sync" : "Pause sync";
  el("pause").classList.toggle("resume", Boolean(view.Paused));
  el("pause").onclick = () => control(view, view.Paused ? "resume" : "pause");
  el("watch-recover").onclick = () => control(view, "watch-off");
  el("now").onclick = () => control(view, "sync");
  el("restore").onclick = () => control(view, "restore");
  if (view.IntervalSeconds) {
    const seconds = view.IntervalSeconds;
    rows.push(["Sync interval", seconds % 60 === 0 ? seconds / 60 + " min" : seconds + " sec"]);
  }
  let counts: Rows = [];
  if (running && last) {
    if (last.pending)
      counts = [
        ["Downloads", last.pending.downloads],
        ["Uploads", last.pending.uploads],
      ];
    rows.push(["Last update", new Date(last.updated_at).toLocaleString()]);
  } else if (last?.attempt_finished_at) {
    rows.push(["Last attempt finished", new Date(last.attempt_finished_at).toLocaleString()]);
    rows.push(["Last result", last.outcome]);
    if (last.next_attempt_at) {
      rows.push(["Last recorded next check", new Date(last.next_attempt_at).toLocaleString()]);
    }
    counts = [
      ["Downloaded", last.counts.downloaded],
      ["Uploaded", last.counts.uploaded],
      ["Updated", last.counts.updated],
    ];
    if (problem) messages.push(problem[1]);
    if (last.outcome === "busy")
      messages.push("Another operation held the profile lock. Grove will retry while the service is running.");
  } else if (last) {
    rows.push(["Last recorded phase", last.phase], ["Last update", new Date(last.updated_at).toLocaleString()]);
  }
  el("transfers").hidden = counts.length === 0;
  details("counts", counts);
  el("restore").hidden = !restoring || !active || view.Paused;
  el("conflicts-open").hidden = view.Stage !== "ready" || !profile?.conflict_count;
  if (restoring) {
    messages.push(
      "An interrupted restore needs a download before uploads can continue. Resume sync and use Resume download.",
    );
  }
  if (profile?.recovery_pending) {
    rows.push(["Recovery pending", view.RecoveryPath || "Profile operation"]);
    messages.push(
      "An operation may already have taken effect. Keep the files in place. Grove saved the recovery record and will check it before continuing.",
    );
  }
  if (profile?.conflict_count) {
    rows.push(["Unresolved conflicts", profile.conflict_count]);
    for (const path of view.ConflictPaths ?? []) rows.push(["Conflict", path]);
  }
  if (["pending", "service"].includes(view.Stage)) messages.push("Setup is incomplete.");
  details("status-details", rows);
  if (profile?.conflict_count)
    messages.push(
      profile.conflict_count === 1
        ? "One conflict needs review."
        : profile.conflict_count + " conflicts need review.",
    );
  if (profile?.conflict_count) messages.push("Review both sides before confirming a change.");
  if (view.Paused && !active) messages.push("Sync is paused.");
  const message = messages.filter(Boolean).join(" ");
  ui.message = message;
  el("edit").hidden = !view.CanEdit;
  el("retry").hidden = !!view.ManualLoad || ["disconnect", "reset", "error"].includes(view.Stage) || (view.Stage === "ready" && active);
  el("retry").textContent = view.Stage === "ready" ? "Retry service setup" : "Retry setup";
  el("attention").hidden = !message && !el("attention-actions").querySelector("button:not([hidden])");
  if (restoreFocus && !now.closest("[hidden]")) now.focus({ preventScroll: !recover });
  show("status");
  if (ui.connection) void refreshRecent(ui.revision, ui.connection);
}
function control(view: View, Action: Change["Action"]) {
  return action(Action === "restore" ? "Resuming download…" : "Applying change…", async () => {
    try {
      await call("Change", view.ConnectionKey, { Action });
    } finally {
      await status();
    }
  });
}

export function startPolling() {
  window.addEventListener("grove-status", () => {
    if (!ui.busy) void action("Refreshing status…", () => status(true));
  });
  void action("Loading Grove…", status);
  let ticks = 0;
  let polling = false;
  setInterval(() => {
    const regular = ++ticks % 4 === 0;
    if (ui.busy || polling) return;
    if (!regular && (el("status").hidden || !ui.home?.running)) return;
    if (["status", "settings", "account"].some((page) => !el(page).hidden)) {
      polling = true;
      void status(true).catch(() => {}).finally(() => { polling = false; });
    }
    if (!el("activity").hidden) void refreshActivity();
  }, 1000);
}
