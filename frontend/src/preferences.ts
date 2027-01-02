import type { Selection, View } from "./desktop";
import { isActive } from "./companion";

export function settingsAccess(view: View) {
  const inspect = Boolean(view.ConnectionKey && ["ready", "error"].includes(view.Stage));
  const edit =
    inspect &&
    view.Stage === "ready" &&
    isActive(view) &&
    Boolean(view.IntervalSeconds) &&
    !view.SettingsUnavailable;
  const disableLogin = inspect && view.MacSync && view.Stage === "ready" && view.AtLogin &&
    view.Service === "inactive" && !view.SettingsUnavailable;
  return {
    inspect,
    disableLogin,
    edit,
    reason: disableLogin ? "You can turn off login startup. Start sync to edit other settings." : inspect && !edit ? "Editing sync settings requires an active Grove sync service." : "",
  };
}

export function observedPreferences(view: View, previous?: View): View {
  if (view.Stage === "ready" && view.IntervalSeconds) return view;
  const verified = view.ConnectionKey && view.ConnectionKey === previous?.ConnectionKey ? previous : undefined;
  return {
    ...view,
    SettingsUnavailable: true,
    TwoWay: ["ready", "error"].includes(view.Stage) ? undefined : view.TwoWay,
    IntervalSeconds: verified?.IntervalSeconds,
    AtLogin: verified?.AtLogin,
    Limits: verified?.Limits,
    WatchLocal: verified?.WatchLocal,
  };
}

export function modeLabel(enabled?: boolean) {
  if (enabled === undefined) return "Direction unavailable";
  return enabled ? "Two-way" : "Download only";
}

function intervalLabel(seconds?: number) {
  if (!seconds) return "Interval unavailable";
  return seconds % 60 === 0 ? seconds / 60 + " min" : seconds + " sec";
}

function limitLabel(value?: number) {
  if (value === undefined) return "Unavailable";
  return value ? value + " KiB/s" : "Unlimited";
}

export function settingsSummary(view: View) {
  const login =
    view.AtLogin === undefined
      ? "Start at login unavailable"
      : view.AtLogin
        ? "Start at login on"
        : "Start at login off";
  return [
    {
      id: "account",
      label: "Account",
      value: view.AccountNumber ? "Account " + view.AccountNumber : "Google Drive",
    },
    { id: "drive", label: "My Drive", value: view.TwoWay ? "Two-way sync" : modeLabel(view.TwoWay) },
    { id: "schedule", label: "Schedule and startup", value: intervalLabel(view.IntervalSeconds) + " · " + login },
    {
      id: "bandwidth",
      label: "Bandwidth",
      value: "↓ " + limitLabel(view.Limits?.DownloadKiB) + " · ↑ " + limitLabel(view.Limits?.UploadKiB),
    },
    {
      id: "activity",
      label: "Activity and exclusions",
      value: view.ShowUnchanged ? "Showing routine file checks" : "Hiding routine file checks",
    },
    {
      id: "help",
      label: "Help and diagnostics",
      value: settingsAccess(view).edit ? "Service active" : "Service unavailable",
    },
  ];
}

export function sameSettings(a: View, b: View) {
  return (
    (["ConnectionKey", "TwoWay", "AtLogin", "WatchLocal", "IntervalSeconds", "ShowUnchanged"] as const).every(
      (field) => a[field] === b[field],
    ) &&
    a.Limits?.UploadKiB === b.Limits?.UploadKiB &&
    a.Limits?.DownloadKiB === b.Limits?.DownloadKiB &&
    settingsAccess(a).edit === settingsAccess(b).edit
  );
}

export function reviewFolders(initial: Selection, current: Selection, ids: string[] | null) {
  const before = initial.Selected ?? [];
  const selected = new Set(current.Selected ?? []);
  const paths = new Map((current.Folders ?? []).map(({ ID, Path }) => [ID, Path]));
  const folders = initial.Folders ?? [];
  if (ids !== null && !ids.length) throw new Error("Choose at least one folder or the entire root.");
  if (
    initial.Revision !== current.Revision ||
    initial.All !== current.All ||
    before.length !== selected.size ||
    before.some((id) => !selected.has(id)) ||
    paths.size !== folders.length ||
    folders.some(({ ID, Path }) => paths.get(ID) !== Path) ||
    (ids ?? []).some((id) => !paths.has(id))
  ) {
    throw new Error("Folders changed or became unavailable. Choose folders again.");
  }
  const available = before.filter((id) => paths.has(id));
  const previous = folderScope(paths, initial.All ? null : available);
  const next = folderScope(paths, ids);
  const rows = [["Sync", ids === null ? "Entire root" : ids.map((id) => paths.get(id)).join(", ")]];
  if (available.length < before.length) {
    rows.push(["Keep local copies", "Remove unavailable folders from the saved selection."]);
  }
  for (const { Path } of folders) {
    const from = previous(Path);
    const to = next(Path);
    if (from === to) continue;
    if (to === "partial") rows.push(["Partially synced", Path]);
    else if (to === "excluded") rows.push(["Keep local copy only", Path]);
    else rows.push([from === "partial" ? "Sync all contents" : "Newly included", Path]);
  }
  return rows;
}

function folderScope(paths: Map<string, string>, selection: string[] | null) {
  if (selection === null) return () => "full";
  const roots = new Set(selection.map((id) => paths.get(id)!));
  const ancestors = new Set();
  const parent = (path: string) => path.slice(0, Math.max(0, path.lastIndexOf("/")));
  for (const root of roots) {
    for (let path = parent(root); path; path = parent(path)) ancestors.add(path);
  }
  return (path: string) => {
    for (let current = path; current; current = parent(current)) {
      if (roots.has(current)) return "full";
    }
    return ancestors.has(path) ? "partial" : "excluded";
  };
}
