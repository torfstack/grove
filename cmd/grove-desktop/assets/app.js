import { Call, Events, System } from "/wails/runtime.js";
import {
  activityReasons, diagnosis, directions, homeStatus, isActive, needsRestore, renderRecent, visibleActivity,
} from "./companion.js";
import { modeLabel, observedPreferences, reviewFolders, sameSettings, settingsAccess, settingsSummary } from "./preferences.js";

const call = (method, ...args) =>
  Call.ByName("main.Desktop." + method, ...args);
const el = (id) => document.getElementById(id);
let twoWay = false;
function setDirection(enabled) {
  twoWay = enabled;
  el("direction").textContent = modeLabel(enabled);
}
let tree;
let byID = new Map();
let root = "";
let current = "";
let destination = "";
let selected = new Set();
let fresh = false;
let needsRoot = false;
let busy = false;
let revision = 0;
let statusRequest = 0;

const nav = document.querySelector("nav");
let preferencesView;
let preferencesSection = "";
let accountFromSettings = false;

function show(page) {
  if (!el(page).hidden) return;
  revision++;
  for (const section of document.querySelectorAll("main > section")) {
    section.hidden = section.id !== page;
  }
  nav.hidden = !["status", "activity", "settings", "account"].includes(page);
  el("status-open").hidden = page !== "activity" && (page !== "account" || accountFromSettings);
  el("settings-back").hidden = page !== "settings" || Boolean(preferencesSection);
  el("section-back").hidden = !(page === "settings" && preferencesSection) && !(page === "account" && accountFromSettings);
  el("settings-open").hidden = page !== "status" || !preferencesView || !settingsAccess(preferencesView).edit;
  el("preferences-open").hidden = page !== "status" || !preferencesView || !settingsAccess(preferencesView).inspect ||
    settingsAccess(preferencesView).edit;
  window.scrollTo(0, 0);
  el(page).querySelector("h1").focus({preventScroll: true});
}
const folders = () => tree?.Folders ?? [];
const path = (id) => byID.get(id)?.Path ?? "";
const label = (id) => ["My Drive", path(id)].filter(Boolean).join(" / ");
const partial = () => document.querySelector('input[name="scope"]:checked').value === "selected";
const inRoot = (folder) => Boolean(root && folder && (root === tree.RootID || folder.Path.startsWith(path(root) + "/")));
const selectedFolders = () => [...selected].map((id) => byID.get(id)).filter(inRoot);
const effectiveSelection = (values = selectedFolders()) => {
  return values.filter((folder) => !values.some((parent) => folder.Path.startsWith(parent.Path + "/")));
};

function renderFolders() {
  const chosen = selectedFolders();
  const effective = effectiveSelection(chosen);
  const list = el("folders");
  list.replaceChildren();
  el("root").textContent = needsRoot
    ? "Choose a new sync root."
    : root ? "Sync root · " + label(root) : "Loading My Drive folders";
  el("current").textContent = current ? label(current) : "";
  el("up").disabled = !tree || current === tree.RootID;
  el("use-root").disabled = !current || current === root || !fresh;
  el("start").disabled = busy || needsRoot || !fresh || !destination || (partial() && effective.length === 0);
  el("selection").textContent = partial() ? effective.length + " selected folders" : "";
  if (!tree) return;
  const prefix = path(current);
  for (const folder of folders()) {
    const parent = folder.Path.split("/").slice(0, -1).join("/");
    if (parent !== prefix) continue;
    const row = document.createElement("li");
    if (partial() && inRoot(folder)) {
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      checkbox.setAttribute("aria-label", "Sync " + folder.Path);
      const inherited = chosen.some((ancestor) => folder.Path.startsWith(ancestor.Path + "/"));
      checkbox.checked = inherited || selected.has(folder.ID);
      checkbox.disabled = inherited || !fresh;
      checkbox.onchange = () => {
        if (checkbox.checked) selected.add(folder.ID);
        else selected.delete(folder.ID);
        renderFolders();
        list.querySelector(`input[aria-label="${CSS.escape("Sync " + folder.Path)}"]`)?.focus();
      };
      row.append(checkbox);
    }
    const button = document.createElement("button");
    button.textContent = folder.Path.split("/").at(-1);
    button.onclick = () => { current = folder.ID; renderFolders(); el("up").focus(); };
    row.append(button);
    list.append(row);
  }
  if (!list.childElementCount) {
    const empty = document.createElement("li");
    empty.textContent = "No folders here.";
    list.append(empty);
  }
}
async function loadFolders() {
  fresh = false;
  renderFolders();
  const next = await call("Browse");
  const valid = new Set([next.RootID, ...(next.Folders ?? []).map((folder) => folder.ID)]);
  tree = next;
  byID = new Map(folders().map((folder) => [folder.ID, folder]));
  if (root && !valid.has(root)) {
    root = "";
    needsRoot = true;
  }
  if (!root && !needsRoot) root = tree.RootID;
  if (!valid.has(current)) current = root || tree.RootID;
  const lostSelection = [...selected].some((id) => !valid.has(id) || !inRoot(byID.get(id)));
  if (lostSelection) {
    selected = new Set(selectedFolders().map((folder) => folder.ID));
  }
  fresh = true;
  renderFolders();
  if (needsRoot) throw new Error("The previous Drive root is unavailable. Choose a new root before continuing.");
  if (lostSelection) throw new Error("Some selected folders are no longer under the chosen root. Review the remaining selection.");
}
async function action(progress, operation) {
  if (busy) return;
  busy = true;
  revision++;
  el("error").textContent = "";
  el("progress").textContent = progress;
  try {
    await operation();
  } catch (error) {
    el("error").textContent = error.message || String(error);
  } finally {
    busy = false;
    el("progress").textContent = "";
    renderFolders();
  }
}
function details(id, values) {
  const node = el(id);
  node.replaceChildren();
  for (const [name, value] of values) {
    const title = document.createElement("dt");
    const content = document.createElement("dd");
    title.textContent = name;
    content.textContent = value;
    if (id === "counts") {
      const metric = document.createElement("div");
      metric.append(title, content);
      node.append(metric);
    } else {
      node.append(title, content);
    }
  }
}
function explainAccess() {
  el("access-help").textContent = el("two-way").checked
    ? "Google grants read and write access to all of Drive. After the first download, deleting a synced file locally can move it to Drive’s Trash."
    : "Google grants read access to all of Drive. Grove downloads the folders you choose and won’t upload your edits.";
}
el("two-way").closest("fieldset").onchange = explainAccess;

function configureSignIn(configured) {
  explainAccess();
  el("client-help").hidden = configured;
  el("connect-help").textContent = configured
    ? "Sign in through your browser, then choose your Drive folders and an empty folder on this computer."
    : "This build needs a Google Desktop app client JSON. Choose the file to continue in your browser.";
  el("connect").textContent = configured ? "Sign in with Google" : "Choose client and sign in";
  el("connect").onclick = () => signIn(!configured);
  el("client-options").hidden = !configured;
}

function renderAccountIdentity(view) {
  const identity = el("account-label");
  identity.hidden = !view.AccountNumber || !view.OtherConfigured;
  identity.textContent = view.AccountNumber ? "Account " + view.AccountNumber : "";
  const other = el("other-account");
  other.hidden = !view.AccountNumber;
  other.textContent = (view.OtherConfigured ? "Open account " : "Set up account ") + (3 - view.AccountNumber);
  other.onclick = () => action("Opening account…", () => call("OpenOtherAccount"));
}

function renderLocalFolder(view) {
  const path = el("folder-path");
  path.title = view.Destination || "";
  path.textContent = view.Destination || "";
  el("folder-direction").textContent = modeLabel(view.TwoWay);
  el("drive-folder").hidden = !view.Destination;
  const open = el("open-folder");
  open.hidden = view.Stage !== "ready" || !view.ConnectionKey || !view.Destination;
  open.onclick = () => action("", () => call("OpenFolder", view.ConnectionKey));
}

async function status(preserveSettings = false) {
  const request = ++statusRequest;
  const revisionAtRequest = revision;
  const observation = await call("Status");
  if (request !== statusRequest || revisionAtRequest !== revision) return;
  const view = observedPreferences(observation, preferencesView);
  if (view.Stage !== "ready" || view.ConnectionKey !== preferencesView?.ConnectionKey) el("reset-review").close();
  if (preserveSettings && (!el("settings").hidden || !el("account").hidden) &&
    preferencesView?.ConnectionKey === view.ConnectionKey && settingsAccess(view).inspect) {
    if (!sameSettings(preferencesView, view)) loadSettingsValues(view);
    preferencesView = view;
    updateSettingsAccess(view);
    renderSettingsSummary(view);
    renderAccountIdentity(view);
    return;
  }
  preferencesView = view;
  updateActivityConnection(view.ConnectionKey);
  el("show-unchanged").checked = Boolean(view.ShowUnchanged);
  renderAccountIdentity(view);
  renderLocalFolder(view);
  if (view.Stage === "setup" || view.CanEdit) configureSignIn(view.HasGoogleClient);
  if (view.Stage === "setup") {
    setDirection(view.TwoWay);
    el("back-to-folders").hidden = !view.SignedIn;
    show(view.SignedIn ? "setup" : "signin");
    if (view.SignedIn && !tree) await loadFolders();
    return;
  }
  const last = view.Sync.last_recorded;
  const profile = view.Sync.profile;
  const {headline, summary, tone, running} = homeStatus(view, Date.now());
  const active = isActive(view);
  const restoring = needsRestore(view);
  const problem = !running && last?.attempt_finished_at ? diagnosis(last) : null;
  const messages = [view.Message];
  if (running && view.Queued && !view.Paused) messages.push("Another sync is queued.");
  const rows = [
    ["Local destination", view.Destination || "Unavailable"],
    ["Sync direction", modeLabel(view.TwoWay)],
    ["Background service", view.Service || "Unavailable"],
    ["Start at login preference", view.AtLogin === undefined ? "Unavailable" : view.AtLogin ? "On" : "Off"],
  ];
  el("finish-disconnect").hidden = view.Stage !== "disconnect";
  el("finish-reset").hidden = view.Stage !== "reset";
  el("finish-reset").onclick = () => resetGrove({ConnectionKey: view.ResetKey});
  el("recent-view-all").hidden = !["ready", "service"].includes(view.Stage);
  const watchRecovery = view.Stage === "ready" && view.WatchLocal && ["inactive", "failed"].includes(view.Service);
  el("watch-recover").hidden = !watchRecovery;
  if (watchRecovery) messages.push("The service stopped with local file watching enabled. If watching failed, turn it off and restart the service.");
  if (view.TwoWay && view.IntervalSeconds) rows.push(["Local file watching", view.WatchLocal ? "On" : "Off"]);
  const access = settingsAccess(view);
  el("controls").hidden = !access.edit;
  const diagnostics = el("diagnostics-tools");
  const diagnosticsTarget = el(access.inspect ? "settings-help-panel" : "sync-details");
  if (diagnostics.parentElement !== diagnosticsTarget) diagnosticsTarget.append(diagnostics);
  const now = el("now");
  now.disabled = restoring || view.Paused || view.Queued || (last?.manual && last.phase === "syncing");
  const recover = profile?.recovery_pending && !el("controls").hidden && !now.disabled && !running;
  const actions = el(recover ? "attention-actions" : "controls");
  const restoreFocus = now.parentElement !== actions && document.activeElement === now;
  if (now.parentElement !== actions) actions.prepend(now);
  let actionLabel = "Sync now";
  if (recover) actionLabel = "Recover and sync";
  else if (problem && profile && !restoring && !profile.conflict_count) actionLabel = "Retry sync";
  el("now-label").textContent = view.Queued && !view.Paused ? "Sync queued" : actionLabel;
  el("check-account").hidden = view.Stage !== "ready" || !problem || last.reason !== "authentication_required";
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
  let counts = [];
  if (running) {
    if (last.pending) counts = [["Downloads", last.pending.downloads], ["Uploads", last.pending.uploads]];
    rows.push(["Last update", new Date(last.updated_at).toLocaleString()]);
  } else if (last?.attempt_finished_at) {
    rows.push(["Last attempt finished", new Date(last.attempt_finished_at).toLocaleString()]);
    rows.push(["Last result", last.outcome]);
    if (last.next_attempt_at) {
      rows.push(["Last recorded next check", new Date(last.next_attempt_at).toLocaleString()]);
    }
    counts = [["Downloaded", last.counts.downloaded], ["Uploaded", last.counts.uploaded], ["Updated", last.counts.updated]];
    if (problem) messages.push(problem[1]);
    if (last.outcome === "busy") messages.push("Another operation held the profile lock. Grove will retry while the service is running.");
  } else if (last) {
    rows.push(["Last recorded phase", last.phase], ["Last update", new Date(last.updated_at).toLocaleString()]);
  }
  el("transfers").hidden = counts.length === 0;
  el("transfer-heading").textContent = running ? "Pending transfers" : "Last attempt";
  details("counts", counts);
  el("restore").hidden = !restoring || !active || view.Paused;
  el("conflicts-open").hidden = view.Stage !== "ready" || !profile?.conflict_count;
  if (restoring) {
    messages.push("An interrupted restore needs a download before uploads can continue. Resume sync and use Resume download.");
  }
  if (profile?.recovery_pending) {
    rows.push(["Recovery pending", view.RecoveryPath || "Profile operation"]);
    messages.push("An operation may already have taken effect. Keep the files in place. Grove saved the recovery record and will check it before continuing.");
  }
  if (profile?.conflict_count) {
    rows.push(["Unresolved conflicts", profile.conflict_count]);
    for (const path of view.ConflictPaths ?? []) rows.push(["Conflict", path]);
  }
  if (["pending", "service"].includes(view.Stage)) messages.push("Setup is incomplete.");
  details("status-details", rows);
  if (profile?.conflict_count) messages.push(profile.conflict_count === 1 ? "One conflict needs review." : profile.conflict_count + " conflicts need review.");
  if (profile?.conflict_count) messages.push("Review both sides before confirming a change.");
  if (view.Paused && !active) messages.push("Sync is paused.");
  const message = messages.filter(Boolean).join(" ");
  if (el("status-message").textContent !== message) el("status-message").textContent = message;
  el("edit").hidden = !view.CanEdit;
  el("retry").hidden = ["disconnect", "reset", "error"].includes(view.Stage) || (view.Stage === "ready" && active);
  el("retry").textContent = view.Stage === "ready" ? "Retry service setup" : "Retry setup";
  el("attention").hidden = !message && !el("attention-actions").querySelector("button:not([hidden])");
  if (restoreFocus && !now.closest("[hidden]")) now.focus({preventScroll: !recover});
  if (el("headline").textContent !== headline) el("headline").textContent = headline;
  if (el("summary").textContent !== summary) el("summary").textContent = summary;
  el("status").dataset.tone = tone;
  el("status").dataset.syncing = String(running && view.Stage === "ready");
  show("status");
  el("settings-open").hidden = !access.edit;
  el("preferences-open").hidden = !access.inspect || access.edit;
  if (activityConnection) void refreshRecent(revision, activityConnection);
}

const settingsEditors = [
  "interval", "seconds", "interval-save", "upload-unlimited", "download-unlimited",
  "bandwidth-save", "mode-toggle", "choose-folders", "show-unchanged", "ignore-open", "reauthorize",
];

function updateSettingsAccess(view) {
  const {edit, reason} = settingsAccess(view);
  for (const id of ["settings-access", "account-access"]) {
    if (el(id).textContent !== reason) el(id).textContent = reason;
    el(id).hidden = !reason;
  }
  for (const id of settingsEditors) el(id).disabled = !edit;
  el("watch-toggle").disabled = !edit || !view.TwoWay || view.WatchLocal === undefined;
  el("login-toggle").disabled = !edit || view.AtLogin === undefined;
  for (const direction of ["upload", "download"]) {
    el(direction + "-rate").disabled = !edit || el(direction + "-unlimited").checked;
  }
  const canDisconnect = view.Stage === "ready" && Boolean(view.ConnectionKey);
  el("reset-open").disabled = el("disconnect").disabled = el("switch").disabled = !canDisconnect;
  if (!canDisconnect) el("account-confirm").hidden = true;
  if (!edit) {
    el("folder-editor").hidden = true;
    el("ignore-editor").hidden = true;
  }
}

function renderSettingsSummary(view) {
  for (const row of settingsSummary(view)) el("preference-" + row.id).textContent = row.value;
  details("settings-drive-details", [["Local destination", view.Destination || "Unavailable"]]);
  const last = view.Sync.last_recorded;
  details("settings-help-details", [
    ["Background service", view.Service || "Unavailable"],
    ["Last check", formatActivityTime(last?.attempt_finished_at)],
    ["Last result", lastResult(last)],
    ["Next scheduled check", formatActivityTime(last?.next_attempt_at)],
  ]);
}

function lastResult(last) {
  if (!last?.attempt_finished_at) return "Unavailable";
  if (last.remote_outcome === "failed") return "Drive check failed";
  return diagnosis(last)?.[0] ?? ({completed: "Completed", busy: "Profile busy"}[last.outcome] || "Unavailable");
}

function formatActivityTime(value) {
  const date = new Date(value);
  return date.getTime() > 0 ? date.toLocaleString() : "Unavailable";
}

function showSettings(section, view) {
  preferencesSection = section;
  const rows = settingsSummary(view);
  el("settings-title").textContent = rows.find(row => row.id === section)?.label ?? "Settings";
  el("settings-summary").hidden = Boolean(section);
  el("appearance").hidden = Boolean(section);
  for (const {id} of rows.filter(row => row.id !== "account")) {
    el("settings-" + id + "-panel").hidden = id !== section;
  }
  updateSettingsAccess(view);
  renderSettingsSummary(view);
  show("settings");
  el("section-back").hidden = !section;
  el("settings-back").hidden = Boolean(section);
  window.scrollTo(0, 0);
  el("settings-title").focus({preventScroll: true});
}

function scheduleCheckbox(view, name, value) {
  const input = el(name + "-toggle");
  input.indeterminate = value === undefined;
  input.checked = Boolean(value);
  input.onchange = () => {
    if (busy) input.checked = Boolean(value);
    else saveSetting(view, name + (input.checked ? "-on" : "-off"));
  };
}

function loadSettingsValues(view) {
  el("show-unchanged").checked = Boolean(view.ShowUnchanged);
  el("seconds").value = view.IntervalSeconds || "";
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
  el("watch-settings").hidden = !view.TwoWay;
  scheduleCheckbox(view, "watch", view.WatchLocal);
  scheduleCheckbox(view, "login", view.AtLogin);
  el("login-unavailable").hidden = view.AtLogin !== undefined;
  for (const direction of ["upload", "download"]) {
    const field = direction === "upload" ? "UploadKiB" : "DownloadKiB";
    setLimit(direction, view.Limits?.[field]);
  }
  el("current-mode").textContent = modeLabel(view.TwoWay);
  el("mode-help").hidden = view.TwoWay === undefined;
  el("mode-help").textContent = view.TwoWay
    ? "With selected folders, review local deletions before moving items to Drive Trash. Switching to download only keeps your Google authorization."
    : "Two-way sync can upload changes and move deleted files to trash. Download your chosen folders first. Google may ask for write access.";
  el("mode-save").textContent = view.TwoWay ? "Switch to download only" : "Enable two-way sync";
  el("mode-effect").textContent = view.TwoWay
    ? "Stop uploads and local file watching. Local changes stay on this computer."
    : "Allow uploads and moving deleted files to Drive Trash for the current selection. Confirm Google write access if prompted.";
  el("mode-review").hidden = true;
  el("mode-toggle").onclick = () => action("Reviewing direction…", async () => {
    el("folder-editor").hidden = true;
    el("mode-review").hidden = true;
    const scope = el("mode-scope");
    scope.replaceChildren();
    if (view.TwoWay) {
      el("mode-save").onclick = () => saveSetting(view, "download");
    } else {
      const initial = await readSettingsDraft(view, "Folders");
      const ids = initial.All ? null : initial.Selected ?? [];
      details("mode-scope", reviewFolders(initial, initial, ids));
      el("mode-save").onclick = () => saveSetting(view, "two-way", {SelectionRevision: initial.Revision},
        async () => reviewFolders(initial, await readSettingsDraft(view, "Folders"), ids));
    }
    el("mode-review").hidden = false;
    el("mode-cancel").focus();
  });
  el("mode-cancel").onclick = () => {
    if (busy) return;
    el("mode-review").hidden = true;
    el("mode-toggle").focus();
  };
  el("folder-editor").hidden = true;
  el("choose-folders").onclick = () => editFolders(view);
  el("ignore-editor").hidden = true;
  rules.oninput();
  el("show-unchanged").onchange = event => {
    if (busy) event.target.checked = Boolean(view.ShowUnchanged);
    else saveSetting(view, event.target.checked ? "show-unchanged" : "hide-unchanged");
  };
  el("interval-save").onclick = () => {
    if (el("seconds").reportValidity()) saveSetting(view, "interval", {Seconds: el("seconds").valueAsNumber});
  };
  el("bandwidth-save").onclick = () => saveBandwidth(view);
}

el("status-open").onclick = () => action("", async () => {
  const fromActivity = !el("activity").hidden;
  await status();
  if (fromActivity) el("recent-view-all").focus({preventScroll: true});
  else if (!el("check-account").hidden) el("check-account").focus({preventScroll: true});
});
el("settings-open").onclick = el("preferences-open").onclick = () => action("Loading settings…", async () => {
  const view = observedPreferences(await call("Status"), preferencesView);
  if (!settingsAccess(view).inspect || preferencesView?.ConnectionKey !== view.ConnectionKey) {
    await status();
    return;
  }
  preferencesView = view;
  renderAccountIdentity(view);
  loadSettingsValues(view);
  showSettings("", view);
});
el("settings-back").onclick = () => action("", async () => {
  await status();
  const entry = el("settings-open").hidden ? el("preferences-open") : el("settings-open");
  if (!entry.hidden) entry.focus({preventScroll: true});
});
el("section-back").onclick = () => {
  if (busy) return;
  const origin = preferencesSection;
  loadSettingsValues(preferencesView);
  el("error").textContent = "";
  showSettings("", preferencesView);
  el(origin === "account" ? "account-open" : "settings-" + origin).focus({preventScroll: true});
};
for (const row of document.querySelectorAll("[data-preference]:not(#account-open)")) {
  row.onclick = () => {
    if (!busy) showSettings(row.dataset.preference, preferencesView);
  };
}

function resetSetup() {
  tree = undefined;
  byID.clear();
  root = current = destination = "";
  selected.clear();
  needsRoot = fresh = false;
  updateActivityConnection("");
  el("ignore-rules").value = "";
  el("ignore-rules").oninput();
  el("account-details").replaceChildren();
  el("client-options").open = false;
  el("connect-title").textContent = "Connect Google Drive";
  el("destination-path").textContent = "Choose an empty folder.";
  document.querySelector('input[value="all"]').checked = true;
  document.querySelector('input[name="direction"]').checked = true;
  el("login").checked = true;
  setDirection(false);
}

function disconnect(account, switching) {
  return action("Disconnecting Google account…", async () => {
    try {
      await call("Disconnect", account, true);
    } catch (error) {
      await status();
      throw error;
    }
    resetSetup();
    await status();
    if (switching) {
      el("connect-title").textContent = "Connect another Google account";
      el("connect").focus();
    }
  });
}

function resetGrove(account) {
  return action("Resetting Grove…", async () => {
    try {
      await call("Reset", account, true);
    } catch (error) {
      await status();
      throw error;
    }
    resetSetup();
    el("theme-system").checked = true;
    theme = "system";
    applyTheme();
    let saved = true;
    try {
      window.localStorage.removeItem(themeKey);
    } catch {
      saved = false;
    }
    await status();
    if (!saved) el("error").textContent = "Grove reset, but the saved theme couldn’t be cleared.";
  });
}

function reviewReset(account) {
  const dialog = el("reset-review");
  el("account-confirm").hidden = true;
  details("reset-details", [
    ["Account", account.Email || "Email unavailable. Verify the folder below."],
    ["Local folder", account.Destination],
  ]);
  el("reset-cancel").onclick = () => dialog.close();
  el("reset-apply").onclick = () => {
    if (!dialog.open) return;
    dialog.close();
    return resetGrove(account);
  };
  dialog.showModal();
  el("reset-body").scrollTop = 0;
}

el("finish-disconnect").onclick = () => disconnect({}, false);
el("check-account").onclick = el("account-open").onclick = event => action("Checking Google account…", async () => {
  const fromSettings = event.currentTarget === el("account-open");
  const account = await call("Account");
  const view = observedPreferences(await call("Status"), preferencesView);
  if (preferencesView?.ConnectionKey !== view.ConnectionKey || account.ConnectionKey !== view.ConnectionKey || !settingsAccess(view).inspect) {
    await status();
    return;
  }
  preferencesView = view;
  accountFromSettings = fromSettings;
  el("reauthorize").onclick = () => reauthorize(view.ConnectionKey);
  if (fromSettings) preferencesSection = "account";
  updateSettingsAccess(view);
  details("account-details", [
    ["Connected account", account.Email || "Google account unavailable. Verify the local folder before disconnecting."],
    ["Local destination", account.Destination],
  ]);
  el("reauthorize-result").textContent = "";
  show("account");
  const confirm = el("account-confirm");
  confirm.hidden = true;
  const ask = (switching) => {
    confirm.hidden = false;
    el("account-question").textContent = switching
      ? "Disconnect this account and set up another one?"
      : "Disconnect this account from Grove?";
    el("account-apply").onclick = () => disconnect(account, switching);
    el("account-apply").textContent = switching ? "Disconnect and continue" : "Confirm disconnect";
    el("account-cancel").focus();
  };
  el("disconnect").onclick = () => ask(false);
  el("reset-open").onclick = () => reviewReset(account);
  el("switch").onclick = () => ask(true);
  el("account-cancel").onclick = () => {
    confirm.hidden = true;
    el("disconnect").focus();
  };
});
const reauthorize = key => action("Waiting for Google sign-in…", async () => {
  el("account-confirm").hidden = true;
  el("reauthorize-result").textContent = "";
  const request = call("Change", key, {Action: "reauthorize"});
  const cancel = el("cancel-reauthorize");
  let cancelled = false;
  cancel.hidden = false;
  cancel.onclick = () => { cancelled = true; request.cancel(); };
  try {
    await request;
    el("reauthorize-result").textContent = "Google access restored. Use Sync now or wait for the next scheduled sync.";
  } catch (error) {
    if (!cancelled) throw error;
  } finally {
    cancel.onclick = null;
    cancel.hidden = true;
  }
});
el("choose-client").onclick = () => signIn(true);
const signIn = chooseFile => action("Waiting for sign-in…", async () => {
  const requested = el("two-way").checked;
  el("two-way").closest("fieldset").disabled = true;
  const request = call("SignIn", requested, chooseFile);
  el("connect").disabled = el("choose-client").disabled = el("back-to-folders").disabled = true;
  const cancel = el("cancel-signin");
  cancel.hidden = false;
  let cancelled = false;
  cancel.onclick = () => {
    cancelled = true;
    request.cancel();
  };
  try {
    if (await request) {
      resetSetup();
      setDirection(requested);
    }
    await status();
  } catch (error) {
    if (!cancelled) throw error;
  } finally {
    el("connect").disabled = el("choose-client").disabled = el("back-to-folders").disabled = false;
    cancel.hidden = true;
    el("two-way").closest("fieldset").disabled = false;
    cancel.onclick = null;
    if (!el("signin").hidden) el("connect").focus();
  }
});
el("reconnect").onclick = () => show("signin");
el("back-to-folders").onclick = () => show("setup");
el("refresh-folders").onclick = () => action("Loading folders…", loadFolders);
el("destination").onclick = () => action("", async () => {
  const value = await call("Destination");
  if (value) destination = el("destination-path").textContent = value;
});
el("up").onclick = () => {
  const parent = path(current).split("/").slice(0, -1).join("/");
  current = folders().find((folder) => folder.Path === parent)?.ID ?? tree.RootID;
  renderFolders();
};
el("use-root").onclick = () => {
  root = current;
  needsRoot = false;
  selected = new Set(selectedFolders().map((folder) => folder.ID));
  renderFolders();
};
document.querySelectorAll('input[name="scope"]').forEach((input) => { input.onchange = renderFolders; });
el("start").onclick = () => {
  details("review-details", [
    ["Sync direction", modeLabel(twoWay)],
    ["Drive root", label(root)],
    ["Folders", partial() ? effectiveSelection().map((folder) => folder.Path).join(", ") : "Entire root"],
    ["Local destination", destination],
    ["Start at login", el("login").checked ? "On" : "Off"],
  ]);
  show("review");
  el("back").focus();
};
el("back").onclick = () => { show("setup"); el("start").focus(); };
el("confirm").onclick = () => action("Preparing sync… Keep Grove open during the initial two-way download.", async () => {
  try {
    await call("Start", {TwoWay: twoWay, RootID: root, Destination: destination, FolderIDs: partial() ? effectiveSelection().map((folder) => folder.ID) : null, AtLogin: el("login").checked});
  } finally {
    await status();
  }
});
el("edit").onclick = () => action("Loading folders…", async () => {
  const view = await call("Status");
  if (!view.Draft) return;
  setDirection(view.Draft.TwoWay);
  root = view.Draft.RootID;
  current = root;
  needsRoot = false;
  selected = new Set(view.Draft.FolderIDs ?? []);
  const scope = view.Draft.FolderIDs === null ? "all" : "selected";
  document.querySelector(`input[name="scope"][value="${scope}"]`).checked = true;
  destination = el("destination-path").textContent = view.Destination;
  el("login").checked = view.AtLogin;
  show("setup");
  await loadFolders();
});
el("retry").onclick = () => action("Starting sync…", async () => { await call("Retry"); await status(); });
function control(view, Action) {
  return action(Action === "restore" ? "Resuming download…" : "Applying change…", async () => {
    try {
      await call("Change", view.ConnectionKey, {Action});
    } finally {
      await status();
    }
  });
}

async function readSettingsDraft(view, method, ...args) {
  const result = await call(method, ...args);
  await verifySettings(view);
  return result;
}

async function verifySettings(view) {
  const current = await call("Status");
  if (!settingsAccess(current).edit || !sameSettings(view, current)) {
    throw new Error("Settings or service changed. Review the current settings and try again.");
  }
}

async function refreshSettings(view) {
  try {
    await status(true);
  } catch {
    preferencesView = {...view, SettingsUnavailable: true, TwoWay: undefined};
    renderSettingsSummary(preferencesView);
    throw new Error("Could not verify settings. Check the service and try again.");
  }
}

function saveSetting(view, Action, fields = {}, validate) {
  const progress = Action === "two-way" ? "Checking access… Complete any Google sign-in prompt." : "";
  return action(progress, async () => {
    const focused = document.activeElement;
    const section = preferencesSection;
    const controls = el("settings").querySelectorAll("button:enabled, input:enabled, select:enabled, textarea:enabled");
    const saving = el("save-status");
    let timer;
    if (!progress) {
      saving.textContent = "Saving…";
      timer = window.setTimeout(() => saving.classList.add("visible"), 300);
    }
    for (const control of controls) {
      if (!progress) control.dataset.saving = "";
      control.disabled = true;
    }
    try {
      await verifySettings(view);
      if (validate) await validate();
      await call("Change", view.ConnectionKey, {Action, ...fields});
    } finally {
      try {
        await refreshSettings(view);
      } finally {
        window.clearTimeout(timer);
        saving.classList.remove("visible");
        saving.textContent = "";
        for (const control of controls) {
          delete control.dataset.saving;
          control.disabled = false;
        }
        if (!el("settings").hidden) {
          loadSettingsValues(preferencesView);
          updateSettingsAccess(preferencesView);
          if (preferencesSection === section) restoreSettingFocus(focused);
        }
      }
    }
  });
}

function restoreSettingFocus(focused) {
  if (!focused) return;
  if (focused.getClientRects().length && !focused.disabled) {
    focused.focus({preventScroll: true});
    return;
  }
  const opener = {"folders-save": "choose-folders", "mode-save": "mode-toggle", "ignore-save": "ignore-open"};
  if (opener[focused.id]) el(opener[focused.id]).focus();
}

function setLimit(direction, value) {
  const rate = el(direction + "-rate");
  const unlimited = el(direction + "-unlimited");
  unlimited.checked = value === 0;
  rate.value = value || "";
  unlimited.onchange = () => {
    rate.disabled = unlimited.checked;
    if (!rate.disabled) rate.focus();
  };
  rate.disabled = unlimited.checked;
}
function saveBandwidth(view) {
  const up = el("upload-rate");
  const down = el("download-rate");
  if (!up.reportValidity() || !down.reportValidity()) return;
  return saveSetting(view, "bandwidth", {Limits: {
    UploadKiB: up.disabled ? 0 : up.valueAsNumber,
    DownloadKiB: down.disabled ? 0 : down.valueAsNumber,
  }});
}
let rulesRevision = 0;
const rules = el("ignore-rules");
const saveRules = el("ignore-save");
rules.oninput = () => {
  rulesRevision++;
  saveRules.disabled = true;
  saveRules.onclick = null;
  el("ignore-count").textContent = "";
  el("ignore-paths").replaceChildren();
};
el("ignore-open").onclick = () => action("Loading ignore patterns…", async () => {
  const view = await readSettingsDraft(preferencesView, "Ignore", null);
  rules.value = view.Rules;
  rules.oninput();
  el("ignore-editor").hidden = false;
  rules.focus();
});
el("ignore-preview").onclick = () => action("Checking local and Drive paths…", async () => {
  rules.oninput();
  const draft = preferencesView;
  const revision = rulesRevision;
  const view = await readSettingsDraft(draft, "Ignore", rules.value);
  if (rulesRevision !== revision || view.Rules !== rules.value) return;
  const paths = view.Paths ?? [];
  el("ignore-count").textContent = paths.length
    ? paths.length + " matching paths. Matching folders include all contents."
    : "No matching paths in the current selection.";
  for (const path of paths) {
    const item = document.createElement("li");
    item.textContent = path;
    el("ignore-paths").append(item);
  }
  saveRules.disabled = false;
  saveRules.onclick = () => saveSetting(draft, "ignore", {Ignore: view}, () => {
    if (rulesRevision !== revision || view.Rules !== rules.value) throw new Error("Preview the current rules first.");
  });
});
const editFolders = view => action("Loading folders…", async () => {
  el("mode-review").hidden = true;
  el("folder-editor").hidden = true;
  const initial = await readSettingsDraft(view, "Folders");
  const {Folders, Selected, All} = initial;
  const choices = el("choices");
  choices.replaceChildren();
  const ids = new Set(Selected ?? []);
  const boxes = (Folders ?? []).map(({ID, Path}) => {
    const item = document.createElement("li");
    const label = document.createElement("label");
    const box = document.createElement("input");
    box.type = "checkbox";
    box.checked = ids.delete(ID);
    box.value = ID;
    label.append(box, Path);
    item.append(label);
    choices.append(item);
    return box;
  });
  const warning = el("folder-warning");
  warning.hidden = !ids.size;
  warning.textContent = ids.size
    ? "Some saved folders are unavailable (" + ids.size + "). Replacing this selection keeps local copies. Choose the folders to sync."
    : "";
  el("folders-save").textContent = ids.size ? "Replace selection" : "Save folders";
  const whole = el("whole");
  whole.checked = All;
  const selection = () => whole.checked ? null : boxes.filter(box => box.checked).map(box => box.value);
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
    if (busy) return;
    invalidate();
    el("folder-editor").hidden = true;
    el("choose-folders").focus();
  };
  el("folders-review").onclick = () => action("Checking folders…", async () => {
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
    el("folders-save").onclick = () => saveSetting(view, "folders", {FolderIDs, SelectionRevision: initial.Revision}, verify);
    el("folders-cancel").focus();
  });
  el("folder-editor").hidden = false;
});
window.addEventListener("grove-status", () => { if (!busy) void action("Refreshing status…", () => status(true)); });
void action("Loading Grove…", status);
setInterval(() => {
  if (!busy && ["status", "settings", "account"].some(page => !el(page).hidden)) void status(true).catch(() => {});
  if (!busy && !el("activity").hidden) void refreshActivity();
}, 4000);

el("conflicts-back").onclick = () => action("", status);
el("conflicts-open").onclick = () => action("Reading conflicts…", async () => {
  const view = await call("Status");
  if (!view.ConnectionKey || preferencesView?.ConnectionKey !== view.ConnectionKey) return status();
  const reviews = await call("Conflicts");
  if ((await call("Status")).ConnectionKey !== view.ConnectionKey) return status();
  const list = el("conflict-list");
  list.replaceChildren();
  const profile = view.Sync.profile;
  const ready = view.TwoWay && !view.Paused && view.Service === "active" &&
    view.Sync.owner === "active" && profile?.population_complete && !profile.recovery_pending;
  el("conflicts-help").textContent = !reviews.length ? "No conflicts remain." : ready
    ? "Choose a version to review its effect before confirming."
    : "Review only. Resume two-way sync and finish any pending recovery before choosing a version.";
  for (const review of reviews) {
    const card = document.createElement("article");
    card.className = "card";
    const heading = document.createElement("h2");
    heading.textContent = review.Detail.path;
    card.append(heading);
    if (review.Deletion) {
      const tree = document.createElement("ul");
      for (const path of review.DrivePaths ?? []) {
        const item = document.createElement("li");
        item.textContent = path;
        tree.append(item);
      }
      card.append("Affected Drive items", tree);
    }
    for (const candidate of review.Detail.candidates) {
      const local = candidate.side === "local";
      const choice = document.createElement("button");
      const name = local ? "Local file" : "Drive version " + candidate.ordinal;
      const label = review.Deletion
        ? (local ? "Keep local deletion" : "Restore from Drive")
        : [name, candidate.size.toLocaleString() + " bytes", candidate.modified_time].filter(Boolean).join(" · ");
      choice.textContent = label + (candidate.selected ? " (selected)" : "");
      choice.disabled = !ready || review.Pending || (local && !review.LocalAllowed);
      choice.onclick = () => confirmResolution(view.ConnectionKey, review, candidate, label, choice);
      card.append(choice);
    }
    if (!review.LocalAllowed) card.append("Both files were added independently. Only the Drive version can be kept here.");
    if (review.Pending) card.append("A choice is already recorded. Check sync status before continuing.");
    list.append(card);
  }
  show("conflicts");
  el("conflicts-back").focus();
});

function confirmResolution(key, review, candidate, label, choice) {
  const local = candidate.side === "local";
  const rows = [["Path", review.Detail.path], ["Keep", label]];
  for (const path of review.DrivePaths ?? []) rows.push(["Affected Drive item", path]);
  details("resolution-details", rows);
  el("resolution-effect").textContent = review.Deletion
    ? (local ? "Move the listed Drive item and all its contents to Trash." : "Download the Drive version and restore the deleted items locally.")
    : (local ? "Replace the Drive file with your local version." : "Replace your local file with this Drive version. Choosing an older version can also overwrite the current Drive file.");
  el("resolution-cancel").onclick = () => {
    if (busy) return;
    show("conflicts");
    choice.focus();
  };
  el("resolution-apply").onclick = () => action("Checking versions and syncing…", async () => {
    try {
      await call("Change", key, {Action: "resolve", Resolution: {
        ID: review.Detail.id, Side: candidate.side, Ordinal: candidate.ordinal, Confirmed: true,
      }});
    } finally {
      el("resolution-apply").onclick = null;
      show("status");
      await status();
    }
  });
  show("confirm-resolution");
  el("resolution-cancel").focus();
}

let activityRows = [];
let activityConnection = "";
let activityRequest = 0;
let recentPending = false;

function updateActivityConnection(key = "") {
  if (key === activityConnection) return;
  activityConnection = key;
  el("diagnostics-result").textContent = "";
  activityRequest++;
  activityRows = [];
  el("activity-list").replaceChildren();
  el("activity-info").textContent = "";
  el("recent-list").replaceChildren();
  el("recent-changes").hidden = !key;
  recentMessage(key ? "Loading recent changes…" : "");
}

function recentMessage(message) {
  const info = el("recent-info");
  if (info.textContent !== message) info.textContent = message;
  info.hidden = !message;
}

async function refreshRecent(revisionAtRequest, connectionKey) {
  if (recentPending) return;
  recentPending = true;
  const current = () => revisionAtRequest === revision &&
    connectionKey === activityConnection && !el("status").hidden;
  try {
    const rows = await call("Activity", connectionKey);
    if (!current()) return;
    const visible = visibleActivity(rows ?? [], el("show-unchanged").checked).slice(0, 3);
    renderRecent(el("recent-list"), visible, Date.now(), el("recent-view-all"));
    recentMessage(visible.length ? "" : rows?.length
      ? "Routine file checks are hidden." : "No recorded file activity yet.");
  } catch {
    if (current()) recentMessage("Could not refresh recent changes.");
  } finally {
    recentPending = false;
  }
}

function renderActivity() {
  const outcome = el("outcome-filter").value;
  const direction = el("direction-filter").value;
  const visible = visibleActivity(activityRows, el("show-unchanged").checked);
  const matches = visible.filter(row =>
    (!outcome || row.outcome === outcome) && (!direction || row.direction === direction));
  const info = el("activity-info");
  const message = !activityRows.length ? "No recorded file activity yet."
    : !visible.length ? "Routine file checks are hidden. Show them in Settings → Activity and exclusions."
    : !matches.length ? "No matching activity."
    : "Showing " + matches.length + " of " + visible.length + " recent entries, newest first.";
  if (info.textContent !== message) info.textContent = message;
  const list = el("activity-list");
  while (list.children.length > matches.length) list.lastElementChild.remove();
  for (const [index, row] of matches.entries()) {
    const previous = list.children[index];
    const key = JSON.stringify(row);
    if (previous?.dataset.activity === key) continue;
    const item = document.createElement("li");
    item.dataset.activity = key;
    if (row.reason) item.dataset.reason = row.reason;
    const file = document.createElement("strong");
    file.textContent = row.path;
    const when = document.createElement("time");
    when.dateTime = row.time;
    when.textContent = new Date(row.time).toLocaleString();
    const result = document.createElement("span");
    result.className = row.outcome;
    result.textContent = directions[row.direction] + " · " + row.outcome;
    item.append(file, result, when);
    if (row.reason) {
      const note = document.createElement("span");
      note.textContent = activityReasons[row.reason];
      item.append(note);
    }
    if (previous) previous.replaceWith(item);
    else list.append(item);
  }
}

async function refreshActivity() {
  const key = activityConnection;
  const request = ++activityRequest;
  const requestRevision = revision;
  const current = () => request === activityRequest && requestRevision === revision &&
    key === activityConnection && !el("activity").hidden;
  if (!key) return;
  try {
    const rows = await call("Activity", key);
    if (!current()) return;
    activityRows = rows ?? [];
    renderActivity();
  } catch {
    if (!current()) return;
    activityRows = [];
    el("activity-list").replaceChildren();
    el("activity-info").textContent = "Could not refresh activity.";
  }
}
el("outcome-filter").onchange = el("direction-filter").onchange = renderActivity;
el("recent-view-all").onclick = () => {
  if (busy) return;
  show("activity");
  el("error").textContent = "";
  return refreshActivity();
};

el("export-diagnostics").onclick = () => action("Saving diagnostics…", async () => {
  const path = await call("ExportDiagnostics");
  el("diagnostics-result").textContent = "Saved locally to " + path;
});

const themeKey = "grove.theme";
const darkScheme = window.matchMedia("(prefers-color-scheme: dark)");
let nativeDark = false;
let theme = "system";
function applyTheme() {
  const dark = theme === "dark" || (theme === "system" && (nativeDark || darkScheme.matches));
  document.documentElement.dataset.theme = dark ? "dark" : "light";
  document.querySelector(".brand img").src = dark ? "/pines-dark.svg" : "/pines.svg";
}

function loadTheme() {
  try {
    const saved = window.localStorage.getItem(themeKey);
    theme = saved === "light" || saved === "dark" ? saved : "system";
  } catch {
    theme = "system";
  }
  el("theme-" + theme).checked = true;
  applyTheme();
}

el("appearance").onchange = event => {
  theme = event.target.value;
  applyTheme();
  try {
    window.localStorage.setItem(themeKey, theme);
    el("theme-notice").textContent = "";
  } catch {
    el("theme-notice").textContent = "Couldn’t save the theme. It will apply until you close this window.";
  }
};
window.addEventListener("storage", event => {
  if (event.key === themeKey || event.key === null) loadTheme();
});
darkScheme.addEventListener("change", applyTheme);
loadTheme();

// Some WebKitGTK sessions expose the desktop preference only through the portal.
let themeRequest = 0;
async function refreshTheme() {
  const request = ++themeRequest;
  const dark = await System.IsDarkMode().catch(() => false);
  if (request !== themeRequest) return;
  nativeDark = dark;
  applyTheme();
}
Events.On("grove-theme-changed", refreshTheme);
refreshTheme();
