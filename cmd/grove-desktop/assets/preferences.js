import { isActive } from "./companion.js";

export function settingsAccess(view) {
  const inspect = Boolean(view.ConnectionKey && ["ready", "error"].includes(view.Stage));
  const edit = inspect && view.Stage === "ready" && isActive(view) && Boolean(view.IntervalSeconds) && !view.SettingsUnavailable;
  return {inspect, edit, reason: inspect && !edit ? "Editing requires an active Grove sync service." : ""};
}

export function observedPreferences(view, previous) {
  if (view.Stage === "ready" && view.IntervalSeconds) return view;
  const verified = view.ConnectionKey && view.ConnectionKey === previous?.ConnectionKey ? previous : undefined;
  return {...view, SettingsUnavailable: true, IntervalSeconds: verified?.IntervalSeconds, AtLogin: verified?.AtLogin,
    Limits: verified?.Limits, WatchLocal: verified?.WatchLocal};
}

function intervalLabel(seconds) {
  if (!seconds) return "Interval unavailable";
  return seconds % 60 === 0 ? seconds / 60 + " min" : seconds + " sec";
}

function limitLabel(value) {
  if (value === undefined) return "Unavailable";
  return value ? value + " KiB/s" : "Unlimited";
}

export function settingsSummary(view) {
  const login = view.AtLogin === undefined ? "Start at login unavailable" :
    view.AtLogin ? "Start at login on" : "Start at login off";
  return [
    {id: "account", label: "Account", value: view.AccountNumber ? "Account " + view.AccountNumber : "Google Drive"},
    {id: "drive", label: "My Drive", value: view.TwoWay ? "Two-way sync" : "Download only"},
    {id: "schedule", label: "Schedule and startup", value: intervalLabel(view.IntervalSeconds) + " · " + login},
    {id: "bandwidth", label: "Bandwidth", value: "↓ " + limitLabel(view.Limits?.DownloadKiB) + " · ↑ " + limitLabel(view.Limits?.UploadKiB)},
    {id: "activity", label: "Activity and exclusions", value: view.ShowUnchanged ? "Showing unchanged checks" : "Hiding unchanged checks"},
    {id: "help", label: "Help and diagnostics", value: settingsAccess(view).edit ? "Service active" : "Service unavailable"},
  ];
}
