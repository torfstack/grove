import { ui } from "./ui.svelte";
import { el, controlElement } from "./dom";
import { call } from "./desktop";
import { action, details, show } from "./navigation";
import { status } from "./status";
import { flushSync } from "svelte";
import type { Change, Methods, View, Attempt } from "./desktop";
import { diagnosis } from "./companion";
import { modeLabel, observedPreferences, reviewFolders, sameSettings, settingsAccess } from "./preferences";

const settingsEditors = [
  "interval",
  "seconds",
  "interval-save",
  "upload-unlimited",
  "download-unlimited",
  "bandwidth-save",
  "mode-toggle",
  "choose-folders",
  "review-shortcuts",
  "show-unchanged",
  "ignore-open",
  "reauthorize",
];

export function updateSettingsAccess(view: View) {
  const { edit, reason, disableLogin } = settingsAccess(view);
  for (const id of ["settings-access", "account-access"]) {
    if (el(id).textContent !== reason) el(id).textContent = reason;
    el(id).hidden = !reason;
  }
  for (const id of settingsEditors) controlElement(id).disabled = !edit;
  el("watch-toggle").disabled = !edit || !view.TwoWay || view.WatchLocal === undefined;
  el("login-toggle").disabled = (!edit && !disableLogin) || view.AtLogin === undefined;
  for (const direction of ["upload", "download"] as const) {
    el(`${direction}-rate`).disabled = !edit || el(`${direction}-unlimited`).checked;
  }
  const canDisconnect = view.Stage === "ready" && Boolean(view.ConnectionKey);
  el("reset-open").disabled = el("disconnect").disabled = el("switch").disabled = !canDisconnect;
  if (!canDisconnect) el("account-confirm").hidden = true;
  if (!edit) {
    ui.shortcuts = undefined;
    el("folder-editor").hidden = true;
    el("ignore-editor").hidden = true;
  }
}

export function renderSettingsSummary(view: View) {
  details("settings-drive-details", [["Local destination", view.Destination || "Unavailable"]]);
  const last = view.Sync.last_recorded;
  details("settings-help-details", [
    ["Background service", view.Service || "Unavailable"],
    ["Last check", formatActivityTime(last?.attempt_finished_at)],
    ["Last result", lastResult(last)],
    ["Next scheduled check", formatActivityTime(last?.next_attempt_at)],
  ]);
}

function lastResult(last?: Attempt) {
  if (!last?.attempt_finished_at) return "Unavailable";
  if (last.remote_outcome === "failed") return "Drive check failed";
  return (
    diagnosis(last)?.[0] ??
    (last.outcome === "completed" ? "Completed" : last.outcome === "busy" ? "Profile busy" : "Unavailable")
  );
}

function formatActivityTime(value?: string) {
  if (!value) return "Unavailable";
  const date = new Date(value);
  return date.getTime() > 0 ? date.toLocaleString() : "Unavailable";
}

export function showSettings(section: string, view: View) {
  ui.section = section;
  updateSettingsAccess(view);
  renderSettingsSummary(view);
  show("settings");
  window.scrollTo(0, 0);
  el("settings-title").focus({ preventScroll: true });
}

export function loadSettingsValues(view: View) {
  el("show-unchanged").checked = Boolean(view.ShowUnchanged);
  el("seconds").value = String(view.IntervalSeconds || "");
  const interval = el("interval");
  const selectInterval = () => {
    interval.value = el("seconds").value;
    if (interval.selectedIndex < 0) interval.value = "";
  };
  selectInterval();
  el("seconds").oninput = selectInterval;
  interval.onchange = () => {
    el("seconds").value = interval.value;
    if (!interval.value) el("seconds").focus();
  };
  for (const direction of ["upload", "download"] as const) {
    const field = direction === "upload" ? "UploadKiB" : "DownloadKiB";
    setLimit(direction, view.Limits?.[field]);
  }
  el("current-mode").textContent = modeLabel(view.TwoWay);
  el("mode-help").hidden = view.TwoWay === undefined;
  el("mode-help").textContent = view.TwoWay
    ? "With selected folders, review local deletions before moving items to Drive Trash. Switching to download only keeps your Google authorization."
    : "Two-way sync can upload changes and move deleted files to trash. Download your chosen folders first. Google may ask for write access.";
  el("mode-effect").textContent = view.TwoWay
    ? "Stop uploads and local file watching. Local changes stay on this computer."
    : "Allow uploads and moving deleted files to Drive Trash for the current selection. Confirm Google write access if prompted.";
  el("mode-review").hidden = true;
  el("mode-toggle").onclick = () =>
    action("Reviewing direction…", async () => {
      el("folder-editor").hidden = true;
      el("mode-review").hidden = true;
      details("mode-scope", []);
      if (view.TwoWay) {
        el("mode-save").onclick = () => saveSetting(view, "download");
      } else {
        const initial = await readSettingsDraft(view, "Folders");
        const ids = initial.All ? null : (initial.Selected ?? []);
        details("mode-scope", reviewFolders(initial, initial, ids));
        el("mode-save").onclick = () =>
          saveSetting(view, "two-way", { SelectionRevision: initial.Revision }, async () =>
            reviewFolders(initial, await readSettingsDraft(view, "Folders"), ids),
          );
      }
      el("mode-review").hidden = false;
      el("mode-cancel").focus();
    });
  el("mode-cancel").onclick = () => {
    if (ui.busy) return;
    el("mode-review").hidden = true;
    el("mode-toggle").focus();
  };
  el("folder-editor").hidden = true;
  ui.shortcuts = undefined;
  el("review-shortcuts").onclick = () => action("Checking folder shortcuts…", async () => {
    ui.shortcuts = undefined;
    const choices = await readSettingsDraft(view, "Shortcuts");
    ui.shortcuts = {
      choices: choices ?? [],
      save: (folder) => saveSetting(view, "shortcut", { ShortcutKey: folder.Key, KeepOffline: !folder.Enabled }),
    };
  });
  el("choose-folders").onclick = () => editFolders(view);
  el("ignore-editor").hidden = true;
  invalidateRules();
  el("interval-save").onclick = () => {
    if (el("seconds").reportValidity()) saveSetting(view, "interval", { Seconds: el("seconds").valueAsNumber });
  };
  el("bandwidth-save").onclick = () => saveBandwidth(view);
}

async function readSettingsDraft<K extends "Folders" | "Ignore" | "Shortcuts">(
  view: View,
  method: K,
  ...args: Parameters<Methods[K]>
) {
  const result = await call(method, ...args);
  await verifySettings(view);
  return result;
}

async function verifySettings(view: View, action?: Change["Action"]) {
  const current = await call("Status");
  const access = settingsAccess(current);
  if ((!access.edit && !(action === "login-off" && access.disableLogin)) || !sameSettings(view, current)) {
    throw new Error("Settings or service changed. Review the current settings and try again.");
  }
}

async function refreshSettings(view: View) {
  try {
    await status(true);
  } catch {
    ui.view = { ...view, SettingsUnavailable: true, TwoWay: undefined };
    renderSettingsSummary(ui.view);
    throw new Error("Could not verify settings. Check the service and try again.");
  }
}

export function saveSetting(
  view: View,
  Action: Change["Action"],
  fields: Omit<Change, "Action"> = {},
  validate?: () => unknown,
) {
  const progress = Action === "two-way" ? "Checking access… Complete any Google sign-in prompt." : "";
  return action(progress, async () => {
    const focused = document.activeElement;
    const section = ui.section;
    const settings = el("settings");
    let timer: number | undefined;
    if (!progress) {
      flushSync(() => {
        ui.saving = true;
      });
      timer = window.setTimeout(() => {
        ui.showSaving = true;
      }, 300);
    }
    // Keep native controls from flashing their disabled styles during a save.
    settings.inert = true;
    try {
      await verifySettings(view, Action);
      if (validate) await validate();
      await call("Change", view.ConnectionKey, { Action, ...fields });
    } finally {
      try {
        await refreshSettings(view);
      } finally {
        window.clearTimeout(timer);
        ui.showSaving = ui.saving = false;
        settings.inert = false;
        if (!settings.hidden) {
          loadSettingsValues(ui.view!);
          updateSettingsAccess(ui.view!);
          if (ui.section === section) restoreSettingFocus(focused);
        }
      }
    }
    if (ui.view?.ConnectionKey === view.ConnectionKey && ui.page === "settings") ui.confirmSave();
  }, "message");
}

function restoreSettingFocus(focused: Element | null) {
  if (!(focused instanceof HTMLElement)) return;
  if (focused.getClientRects().length && !focused.matches(":disabled")) {
    focused.focus({ preventScroll: true });
    return;
  }
  if (focused.classList.contains("shortcut-save")) el("review-shortcuts").focus();
  const opener: Record<string, string> = {
    "folders-save": "choose-folders",
    "mode-save": "mode-toggle",
    "ignore-save": "ignore-open",
  };
  if (opener[focused.id]) el(opener[focused.id]).focus();
}

function setLimit(direction: "upload" | "download", value?: number) {
  const rate = el(`${direction}-rate`);
  const unlimited = el(`${direction}-unlimited`);
  unlimited.checked = value === 0;
  rate.value = String(value || "");
  unlimited.onchange = () => {
    rate.disabled = unlimited.checked;
    if (!rate.disabled) rate.focus();
  };
  rate.disabled = unlimited.checked;
}
function saveBandwidth(view: View) {
  const up = el("upload-rate");
  const down = el("download-rate");
  if (!up.reportValidity() || !down.reportValidity()) return;
  return saveSetting(view, "bandwidth", {
    Limits: {
      UploadKiB: up.disabled ? 0 : up.valueAsNumber,
      DownloadKiB: down.disabled ? 0 : down.valueAsNumber,
    },
  });
}
let rulesRevision = 0;
export function invalidateRules() {
  const saveRules = el("ignore-save");
  rulesRevision++;
  saveRules.disabled = true;
  saveRules.onclick = null;
  el("ignore-count").textContent = "";
  ui.ignorePaths = [];
}

const editFolders = (view: View) =>
  action("Loading folders…", async () => {
    el("mode-review").hidden = true;
    el("folder-editor").hidden = true;
    const initial = await readSettingsDraft(view, "Folders");
    const { Folders, Selected, All } = initial;
    const choices = el("choices");
    const ids = new Set(Selected ?? []);
    flushSync(() => {
      ui.choices = (Folders ?? []).map((folder) => ({ ...folder, checked: ids.delete(folder.ID) }));
    });
    const boxes = Array.from(choices.querySelectorAll("input"));
    const warning = el("folder-warning");
    warning.hidden = !ids.size;
    warning.textContent = ids.size
      ? "Some saved folders are unavailable (" +
        ids.size +
        "). Replacing this selection keeps local copies. Choose the folders to sync."
      : "";
    el("folders-save").textContent = ids.size ? "Replace selection" : "Save folders";
    const whole = el("whole");
    whole.checked = All;
    const selection = () => (whole.checked ? null : boxes.filter((box) => box.checked).map((box) => box.value));
    const review = el("folder-review");
    let version = 0;
    const invalidate = () => {
      version++;
      choices.hidden = whole.checked;
      el("folders-review").disabled = selection()?.length === 0;
      review.hidden = true;
      el("folders-save").onclick = null;
    };
    whole.onchange = choices.onchange = invalidate;
    invalidate();
    el("folders-cancel").onclick = () => {
      if (ui.busy) return;
      invalidate();
      el("folder-editor").hidden = true;
      el("choose-folders").focus();
    };
    el("folders-review").onclick = () =>
      action("Checking folders…", async () => {
        invalidate();
        const draft = version;
        const FolderIDs = selection();
        const verify = async () => {
          const current = await readSettingsDraft(view, "Folders");
          if (version !== draft) throw new Error("Review your changed selection again.");
          return reviewFolders(initial, current, FolderIDs);
        };
        details("folder-changes", await verify());
        el("folder-effect").textContent = view.TwoWay
          ? "Two-way sync can upload edits and move deleted files to Drive Trash after download."
          : "Download only. Grove won’t upload local changes.";
        review.hidden = false;
        el("folders-save").onclick = () =>
          saveSetting(view, "folders", { FolderIDs, SelectionRevision: initial.Revision }, verify);
        el("folders-cancel").focus();
      });
    el("folder-editor").hidden = false;
  });

export function bindSettings() {
  el("status-open").onclick = () =>
    action("", async () => {
      const fromActivity = !el("activity").hidden;
      await status();
      if (fromActivity) el("recent-view-all").focus({ preventScroll: true });
      else if (!el("check-account").hidden) el("check-account").focus({ preventScroll: true });
    });
  el("settings-open").onclick = el("preferences-open").onclick = () =>
    action("Loading settings…", async () => {
      const view = observedPreferences(await call("Status"), ui.view);
      if (!settingsAccess(view).inspect || ui.view?.ConnectionKey !== view.ConnectionKey) {
        await status();
        return;
      }
      ui.view = view;
      loadSettingsValues(view);
      showSettings("", view);
    });
  el("settings-back").onclick = () =>
    action("", async () => {
      await status();
      const entry = el("settings-open").hidden ? el("preferences-open") : el("settings-open");
      if (!entry.hidden) entry.focus({ preventScroll: true });
    });
  el("section-back").onclick = () => {
    if (ui.busy) return;
    const origin = ui.section;
    loadSettingsValues(ui.view!);
    ui.error = "";
    showSettings("", ui.view!);
    el(origin === "account" ? "account-open" : "settings-" + origin).focus({ preventScroll: true });
  };
  const rules = el("ignore-rules");
  const saveRules = el("ignore-save");
  rules.oninput = invalidateRules;
  el("ignore-open").onclick = () =>
    action("Loading ignore patterns…", async () => {
      const view = await readSettingsDraft(ui.view!, "Ignore", null);
      rules.value = view.Rules;
      invalidateRules();
      el("ignore-editor").hidden = false;
      rules.focus();
    });
  el("ignore-preview").onclick = () =>
    action("Checking local and Drive paths…", async () => {
      invalidateRules();
      const draft = ui.view!;
      const revision = rulesRevision;
      const view = await readSettingsDraft(draft, "Ignore", rules.value);
      if (rulesRevision !== revision || view.Rules !== rules.value) return;
      const paths = view.Paths ?? [];
      el("ignore-count").textContent = paths.length
        ? paths.length + " matching paths. Matching folders include all contents."
        : "No matching paths in the current selection.";
      ui.ignorePaths = paths;
      saveRules.disabled = false;
      saveRules.onclick = () =>
        saveSetting(draft, "ignore", { Ignore: view }, () => {
          if (rulesRevision !== revision || view.Rules !== rules.value)
            throw new Error("Preview the current rules first.");
        });
    });
  el("export-diagnostics").onclick = () =>
    action("Saving diagnostics…", async () => {
      const path = await call("ExportDiagnostics");
      el("diagnostics-result").textContent = "Saved locally to " + path;
    });
}
