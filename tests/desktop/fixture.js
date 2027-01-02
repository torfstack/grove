const el = id => document.getElementById(id);
const view = {
  AccountNumber: 1, OtherConfigured: false, ConnectionKey: "fixture-connection",
  Stage: "ready", Service: "active", TwoWay: true, AtLogin: true, WatchLocal: false, ShowUnchanged: false,
  Destination: "/home/test/" + "folder".repeat(36),
  IntervalSeconds: 300, Limits: {UploadKiB: 0, DownloadKiB: 256},
  Sync: {
    owner: "active", profile_state: "available", profile: {population_complete: true},
    last_recorded: {
      phase: "waiting", outcome: "completed", attempt_finished_at: "2026-01-02T12:00:00Z",
      next_attempt_at: "2026-01-02T12:05:00Z",
      counts: {downloaded: 4, uploaded: 2, updated: 3},
    },
  },
};
const preview = new window.URLSearchParams(window.location.search).get("preview");
const restoreTheme = !preview && innerWidth === 460;
if (restoreTheme) window.localStorage.setItem("grove.theme", "dark");
if (preview) {
  view.Destination = "/home/alex/Drive";
  Date.now = () => Date.parse("2026-01-02T12:02:00Z");
  if (preview === "signin") {
    view.Stage = "setup";
    view.HasGoogleClient = true;
  }
}
let change;
const changes = [];
let rejectChange = false;
let failAfterUpgrade = false;
let folderView = {Revision: "1", All: false, Selected: ["a"], Folders: [{ID: "a", Path: "First"}, {ID: "b", Path: "Second"}]};
const openRequests = [];
let otherAccountRequests = 0;
let identityRequests = 0;
const resets = [];
let signIn;
let pendingSignIn = false;
let delayed;
let pendingAccount;
let pendingUpload;
const sampleTransfers = () => [
  {direction: "upload", path: "Proposal.pdf"},
  {direction: "download", path: "Budget.ods"},
  {direction: "download", path: "Coast.jpg"},
].map((row, i) => ({...row, outcome: "completed", time: new Date(Date.now() - (i + 2) * 60000).toISOString()}));
let activityResponse = preview ? sampleTransfers : undefined;
const activityRequests = [];
let poll;
let tick;
window.setInterval = (callback, interval) => {
  tick = callback;
  poll = () => { for (let ms = 0; ms < 4000; ms += interval) tick(); };
};
export const Call = {
  ByName(method, request, chooseFile) {
    switch (method) {
      case "main.Desktop.SignIn": {
        signIn = {twoWay: request, chooseFile};
        if (!pendingSignIn) return Promise.resolve(false);
        let cancel;
        const attempt = new Promise((_, reject) => { cancel = reject; });
        attempt.cancel = () => cancel(new Error("Canceled"));
        return attempt;
      }
      case "main.Desktop.Status":
        if (failAfterUpgrade && view.TwoWay) throw new Error("Status unavailable");
        return delayed || structuredClone(view);
      case "main.Desktop.BrowseShared":
        check(request === view.ConnectionKey, "Wrong browser account");
        return chooseFile.length ? [{Name: "Song.pdf", Key: "song", Owner: "Alex", Editable: false}] : [
          {Name: "Music", Key: "music", Folder: true, Owner: "Band", Editable: true, Choice: view.Shortcuts?.find(folder => folder.Key === "music")},
          {Name: "Schedule", Key: "schedule", Owner: "Alex", Reason: "Online only"},
        ];
      case "main.Desktop.PreviewShared":
        check(chooseFile.join("/") === "music/song", "Wrong preview path");
        return {Destination: "/example/Shared with me/Song.pdf", Count: 1, Bytes: 87, Skipped: 0};
      case "main.Desktop.OpenShared":
        check(chooseFile.join("/") === "music/song", "Wrong shared item");
        openRequests.push("song");
        return;
      case "main.Desktop.OpenShortcut":
        check(request === view.ConnectionKey && chooseFile === "share", "Opened wrong shared folder");
        openRequests.push("share");
        return;
      case "main.Desktop.OpenFolder": openRequests.push(request); return;
      case "main.Desktop.OpenOtherAccount": otherAccountRequests++; return;
      case "main.Desktop.ExportDiagnostics": return "/private/grove-diagnostics.json";
      case "main.Desktop.Activity":
        activityRequests.push(request);
        return activityResponse ? activityResponse() : [
        {time: "2026-01-02T12:00:00Z", direction: "sync", outcome: "skipped", reason: "unchanged", path: "same.txt"},
        {time: "2026-01-02T11:59:00Z", direction: "upload", outcome: "completed", path: "new.txt"},
        {time: "2026-01-02T11:58:00Z", direction: "sync", outcome: "skipped", reason: "metadata", path: "metadata.txt"},
        {time: "2026-01-02T11:57:00Z", direction: "sync", outcome: "skipped", reason: "conflict", path: "conflict.txt"},
      ];
      case "main.Desktop.Retry":
        view.Service = "active";
        view.Sync.owner = "active";
        return;
      case "main.Desktop.Browse":
        return {RootID: "root", Folders: [{ID: "first", Path: "Projects"}, {ID: "child", Path: "Projects/Subfolder"}]};
      case "main.Desktop.Destination": return "/fixture/Drive";
      case "main.Desktop.Shortcuts": return [{Key: "choice", Path: "Scores", Enabled: false, Unavailable: false}];
      case "main.Desktop.Folders": return structuredClone(folderView);
      case "main.Desktop.Ignore": return {Rules: request ?? "", Revision: 1, Paths: ["example"]};
      case "main.Desktop.Change":
        changes.push({key: request, change: chooseFile});
        check(request && request === view.ConnectionKey, "Wrong change connection");
        if (rejectChange) throw new Error("Cannot save");
        change = chooseFile;
        if (change.Action === "shared-upload") return pendingUpload;
        if (change.Action === "two-way") view.TwoWay = true;
        if (change.Action === "login-off") view.AtLogin = false;
        if (change.Action === "login-on") view.AtLogin = true;
        if (change.Action === "watch-on") view.WatchLocal = true;
        if (change.Action === "watch-off") view.WatchLocal = false;
        if (change.Action === "show-unchanged") view.ShowUnchanged = true;
        if (change.Action === "hide-unchanged") view.ShowUnchanged = false;
        return;
      case "main.Desktop.Account":
        identityRequests++;
        return pendingAccount || {Email: "test@example.invalid", Destination: view.Destination, ConnectionKey: view.ConnectionKey};
      case "main.Desktop.Reset":
        check(chooseFile && request.ConnectionKey === (view.ResetKey || view.ConnectionKey), "Wrong reset connection");
        resets.push(request);
        if (view.Stage === "ready") {
          Object.assign(view, {Stage: "reset", ResetKey: view.ConnectionKey, ConnectionKey: "", Message: "Reset pending"});
          throw new Error("Reset interrupted");
        }
        Object.assign(view, {Stage: "setup", ResetKey: "", Message: "", TwoWay: false});
        return;
      case "main.Desktop.Conflicts": return [{
        LocalAllowed: true,
        Detail: {id: "item", path: "test.txt", candidates: [{side: "local", size: 12, ordinal: 0}]},
      }];
      default: throw new Error("Unexpected call " + method);
    }
  },
};

function check(ok, label) {
  if (!ok) throw new Error(label);
}

const settle = () => new Promise(resolve => setTimeout(resolve, 0));
async function click(id) {
  check(el(id).getClientRects().length && !el(id).disabled, id + " unavailable");
  el(id).click();
  await settle();
  check(!el("error").textContent, el("error").textContent);
}

async function savePreference(trigger, other) {
  const controls = Array.from(el("settings").querySelectorAll("input, select, button, textarea"))
    .filter(control => control.getClientRects().length);
  const disabled = controls.map(control => control.disabled);
  trigger.focus();
  trigger.click();
  controls.forEach((control, index) => {
    check(control.disabled === disabled[index], control.id + " changed disabled style during " + trigger.id);
    check(control.closest("[inert]"), control.id + " allowed concurrent settings edits");
  });
  other.focus();
  check(document.activeElement !== other, "Could focus another setting during a save");
  await settle();
  check(!trigger.closest("[inert]") && document.activeElement === trigger, "Settings focus lost after save");
}

async function checkTransferBars() {
  const attempt = view.Sync.last_recorded;
  const bars = () => document.querySelectorAll("#meters [role=progressbar]");
  check(!bars().length, "Counts alone cannot supply byte progress");
  attempt.transfers = {
    downloads: {files: 10, bytes: 220000000, total: 440000000, rate: 40000000},
    uploads: {files: 7, bytes: 0, total: 80000000, rate: 0},
  };
  await home();
  const [down, up] = bars();
  check(down?.getAttribute("aria-valuenow") === "50" && up?.getAttribute("aria-valuenow") === "0", "Byte progress");
  check(el("summary").textContent === "1 of 17 files complete" && el("meters").textContent.includes("40 MB/s") &&
    el("meters").textContent.includes("Queued"), "Transfer details");
  checkInViewport("pause");
  attempt.transfers.downloads.bytes = 440000000;
  tick();
  await settle();
  check(down === bars()[0] && down.getAttribute("aria-valuenow") === "99", "Premature completion or rebuilt bar");
  attempt.pending.downloads = 0;
  Object.assign(attempt.transfers.uploads, {bytes: 10, total: -1});
  await home();
  check(down.getAttribute("aria-valuenow") === "100" && !up.hasAttribute("aria-valuenow"), "Unknown total");
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  check(up.getAnimations({subtree: true}).length === (reduced ? 0 : 1), "Indeterminate motion preference");
  attempt.pending.uploads = 0;
  await home();
  check(!bars().length && el("summary").textContent === "Finishing sync…", "Finalization");
  attempt.pending = {downloads: 0, uploads: 7};
  attempt.transfers.downloads = {files: 0, bytes: 0, total: 0, rate: 0};
  await home();
  check(bars().length === 1 && bars()[0].getAttribute("aria-label") === "Uploads", "Upload only");
  view.Sync.owner = "inactive";
  await home();
  check(!bars().length, "Lost ownership");
  view.Sync.owner = "active";
  delete attempt.transfers;
  attempt.pending = {downloads: 9, uploads: 7};
}

async function home() {
  if (!el("section-back").hidden && !el("section-back").closest("[hidden]")) await click("section-back");
  if (!el("settings-back").hidden && !el("settings-back").closest("[hidden]")) {
    await click("settings-back");
  } else if (!el("status-open").hidden && !el("status-open").closest("[hidden]")) {
    await click("status-open");
  } else {
    window.dispatchEvent(new Event("grove-status"));
    await settle();
    check(!el("error").textContent, el("error").textContent);
  }
}

async function openSettings(section) {
  if (el("status").hidden) await home();
  await click("settings-open");
  if (section) await click(section);
}

async function openActivity() {
  if (el("status").hidden) await home();
  await click("recent-view-all");
}

async function checkHomeStatus() {
  const {homeStatus} = await import("/cmd/grove-desktop/assets/app.js");
  const now = Date.parse("2026-01-02T12:02:00Z");
  const healthy = structuredClone(view);
  const stopped = {...healthy, Service: "inactive"};
  const unverified = {...healthy, Sync: {...healthy.Sync, owner: "unknown"}};
  const recovering = structuredClone(healthy);
  Object.assign(recovering.Sync.profile, {recovery_pending: true, conflict_count: 1});
  check(homeStatus(healthy, now).headline === "Synced 2 min ago", "completed attempt");
  check(homeStatus(stopped, now).headline === "Service stopped", "old success");
  check(!homeStatus(unverified, now).headline.startsWith("Synced"), "unknown owner");
  check(homeStatus(recovering, now).headline === "Recovery pending", "conflict also present");
  check(homeStatus(healthy, now).summary === "Next check in 3 min", "next check");
  check(!homeStatus(healthy, now + 180001).headline.startsWith("Synced"), "overdue next check");
  check(!homeStatus(healthy, now - 180000).headline.startsWith("Synced"), "future attempt");
  check(!homeStatus({...healthy, Queued: true}, now).headline.startsWith("Synced"), "queued attempt");
  check(!homeStatus({...healthy, Message: "Unavailable"}, now).headline.startsWith("Synced"), "status error");
  healthy.Sync.profile_state = "busy";
  check(!homeStatus(healthy, now).headline.startsWith("Synced"), "unverified profile");
  healthy.Sync.profile_state = "available";
  healthy.Sync.last_recorded.remote_outcome = "failed";
  check(homeStatus(healthy, now).headline === "Drive check failed", "failed remote check");
  healthy.Sync.last_recorded.remote_outcome = "completed";
  healthy.Sync.last_recorded.attempt_finished_at = "invalid";
  check(!homeStatus(healthy, now).headline.startsWith("Synced"), "invalid attempt");
}

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

function checkEntry(id, direction) {
  const effects = el(id).getAnimations();
  if (reducedMotion()) {
    check(!effects.length, id + " ignored reduced motion");
    return;
  }
  check(effects.length === 1, id + " missing a single entry transition");
  const frames = effects[0].effect.getKeyframes();
  check(frames[0].transform === "translateX(" + direction * 22 + "px)" && frames[0].opacity === "0" &&
    frames.at(-1).opacity === "1", id + " wrong entry direction");
  effects[0].finish();
}

async function checkSharedBrowser() {
  const panel = el("shared");
  const press = async selector => {
    panel.querySelector(selector).click();
    await settle();
  };
  changes.length = 0;
  await click("shared-browse");
  check(panel.textContent.includes("Editor") && !panel.hidden, "Missing shared items");
  const search = el("shared-search");
  search.value = "band";
  search.dispatchEvent(new Event("input"));
  await settle();
  check(!panel.textContent.includes("Schedule"), "Owner search did not filter");
  await press(".shared-name");
  check(panel.textContent.includes("Song.pdf") && panel.textContent.includes("Viewer"), "Missing folder contents");
  await press(".crumbs button");
  check(panel.textContent.includes("Schedule"), "Missing parent list");
  await press(".shared-name");
  await press(".shared-actions");
  await press(".shared-online");
  check(openRequests.pop() === "song", "Missing online open");
  await press(".shared-preview");
  check(!changes.length && panel.textContent.includes("87 bytes"), "Browsing must be read only");
  check(document.documentElement.scrollWidth <= innerWidth, "Shared browser overflow");
  await click("shared-confirm");
  check(changes.at(-2).change.SharedTrail.join("/") === "music/song" && change.Action === "sync", "Wrong download");
  changes.length = 0;
  await click("shared-browse");
  await click("status-open");
  check(panel.hidden, "Back did not leave browser");
  view.Shortcuts = [{Key: "music", Path: "Music", Enabled: true, Ready: true}];
  await home();
  await click("shared-browse");
  await press(".shared-actions");
  await press(".shared-review");
  let failUpload;
  pendingUpload = new Promise((_, reject) => { failUpload = reject; });
  await press(".shared-confirm-upload");
  check(panel.querySelector(".shared-summary .spinner") && !document.querySelector("header .spinner, #shared-folders .spinner"),
    "Browser upload progress appeared outside the selected folder");
  failUpload(new Error("Access denied"));
  pendingUpload = undefined;
  await settle();
  check(!document.querySelector(".shared-summary .spinner") && el("error").textContent === "Access denied",
    "Failed upload approval left a spinner or hid the error");
  view.Shortcuts = null;
  changes.length = 0;
  await home();
}

async function checkSharedFolders() {
  const folder = {Key: "share", Path: "Scores", Enabled: false, Ready: false, TwoWay: false};
  view.Shortcuts = [folder, {...folder, Primary: "Scores", Path: "Alias" + "long".repeat(45)}];
  await home();
  const list = el("shared-folders");
  const button = name => list.querySelector(".shared-" + name);
  check(list.textContent.includes("Online only") && !el("skipped-files") && list.querySelectorAll(".shared-keep").length === 1,
    "Shared shortcuts should be visible without warnings or duplicate downloads");
  check(document.documentElement.scrollWidth <= innerWidth, "Shared path overflow");
  button("open").click();
  await settle();
  check(openRequests.pop() === "share", "Did not open Drive");
  button("keep").click();
  await settle();
  check(changes.at(-2).change.KeepOffline && changes.at(-1).change.Action === "sync", "Keep offline did not request sync");
  folder.Enabled = folder.Ready = true;
  await home();
  changes.length = 0;
  button("review").click();
  await settle();
  check(!changes.length && list.textContent.includes("originals"), "Uploaded without explicit confirmation");
  let finishUpload;
  pendingUpload = new Promise(resolve => { finishUpload = resolve; });
  const selected = button("confirm-upload").closest(".shared-item");
  button("confirm-upload").click();
  await settle();
  check(change.Action === "shared-upload" && change.ShortcutKey === "share", "Wrong shared upload consent");
  const spinner = selected.querySelector('.shared-summary[aria-busy="true"] bdi .spinner');
  check(spinner?.getClientRects().length && list.querySelectorAll(".spinner").length === 1 &&
    !document.querySelector("header .spinner"), "Only the selected folder should show upload progress");
  check(document.querySelector(".loading").textContent.includes("Google sign-in"), "Missing upload announcement");
  finishUpload();
  pendingUpload = undefined;
  await settle();
  check(!list.querySelector('.spinner, .shared-summary[aria-busy="true"]'), "Upload progress remained after approval");
  folder.TwoWay = true;
  await home();
  check(!button("review") && list.textContent.includes("Stop uploads"), "No way to stop shared uploads");
  folder.TwoWay = false;
  folder.ConflictKey = "review";
  folder.ConflictPath = "song.pdf";
  await home();
  check(!button("review") && list.textContent.includes("song.pdf"), "Shared conflict missing");
  button("resume").click();
  await settle();
  check(changes.at(-2).change.SharedConflict === "review", "Wrong shared conflict");
  view.Shortcuts = null;
  await home();
  changes.length = 0;
}

async function checkSkippedFiles() {
  const name = "Reports/" + "Quarter".repeat(24) + "<b>One</b>";
  view.SkippedFiles = [{path: name, reason: "shortcut"}, {path: "notes", reason: "checksum"}];
  await home();
  check(el("status").dataset.tone === "warning" && el("headline").textContent === "2 files skipped", "Skipped files looked healthy");
  check(!el("skipped-files").open, "Skipped list starts collapsed");
  checkInViewport("skipped-toggle");
  await click("skipped-toggle");
  const list = el("skipped-files");
  check(list.open && list.textContent.includes(name) && list.textContent.includes("Drive shortcut") &&
    list.textContent.includes("checksum") && !list.querySelector("b"), "Missing safe paths and reasons");
  check(document.documentElement.scrollWidth <= innerWidth, "Skipped file overflow");
  el("skipped-toggle").focus();
  poll();
  await settle();
  check(list.open && document.activeElement === el("skipped-toggle"), "Refresh collapsed skipped files");
  const same = "Shared with me/song.pdf";
  view.SkippedFiles = [{path: same, reason: "form"}, {direct: true, path: same, reason: "shared-unavailable"}];
  await home();
  const paths = [...list.querySelectorAll("bdi")].map(node => node.textContent);
  check(paths.includes("My Drive/" + same) && paths.includes(same), "Shared and personal warnings collided");
  view.SkippedFiles = [{path: "notes", reason: "permission"}];
  await home();
  check(el("headline").textContent === "1 file skipped" && !list.textContent.includes(name), "Stale file in review");
  view.SkippedFiles = null;
  await home();
  check(!el("skipped-files") && el("status").dataset.tone === "healthy", "Skipped warning did not clear");
}

async function checkLandscape() {
  const scene = () => el("status").querySelector(".landscape");
  const last = view.Sync.last_recorded;
  check(scene() && !scene().getAnimations({subtree: true}).length, "Missing or moving idle landscape");
  view.Sync.last_recorded = {...last, phase: "syncing"};
  await home();
  const trail = scene().querySelector(".trail");
  const animations = trail.getAnimations();
  check(animations.length === (reducedMotion() ? 0 : 1), "Sync trail motion preference");
  poll();
  await settle();
  check(trail.getAnimations()[0] === animations[0], "Poll restarted the trail");
  view.Sync.last_recorded = last;
  await home();
  check(!scene().getAnimations({subtree: true}).length, "Landscape kept moving after sync");
  const mark = el("headline").querySelector(".checkmark");
  check(mark.getAnimations().length === (reducedMotion() ? 0 : 1), "Completion motion preference");
  mark.getAnimations().forEach(animation => animation.finish());
  poll();
  await settle();
  check(!mark.getAnimations().length, "Poll replayed completion");
  view.Sync.last_recorded = {...last, phase: "syncing"};
  await home();
  view.Sync.last_recorded = {...last, outcome: "failed"};
  await home();
  check(!scene()?.getClientRects().length && !mark.getClientRects().length, "Failure showed a success scene");
  view.Sync.last_recorded = last;
  await home();
}

function checkSavedFade(saved) {
  const pill = saved.querySelector(".pill");
  check(pill, "Missing Saved bubble");
  const animations = pill.getAnimations();
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
    check(!animations.length && window.getComputedStyle(pill).opacity === "1", "Saved should skip motion");
    return;
  }
  check(animations.length === 1, "Missing Saved fade");
  const fade = animations[0];
  const duration = fade.effect.getTiming().duration;
  function opacityAt(fraction) {
    fade.currentTime = duration * fraction;
    return Number(window.getComputedStyle(pill).opacity);
  }
  check(opacityAt(0) === 0 && opacityAt(.05) > 0 && opacityAt(.05) < 1 &&
    opacityAt(.5) === 1 && opacityAt(.93) < 1 && opacityAt(.93) > 0 &&
    opacityAt(1) === 0, "Saved should fade in, hold and fade out");
}

function checkInViewport(id) {
  const {top, bottom} = el(id).getBoundingClientRect();
  check(top >= 0 && bottom > top && bottom <= window.innerHeight, id + " outside initial viewport");
}

function checkHomeWidth() {
  el("status").getAnimations().forEach(animation => animation.finish());
  // The root viewport can include the reserved scrollbar gutter.
  const width = document.body.clientWidth;
  const content = Math.min(width - 40, 800);
  for (const selector of [".bar", "#status .overview", "#controls", "#drive-folder", "#recent-changes"]) {
    const rect = document.querySelector(selector).getBoundingClientRect();
    const inset = selector === "#drive-folder" || selector === "#recent-changes";
    check(rect.width === content + (inset ? 0 : 40) && rect.left + rect.right === width,
      selector + " is not centered at the responsive Home width");
  }
}

function headerGeometry() {
  const brand = document.querySelector(".brand").getBoundingClientRect();
  const nav = document.querySelector("header nav").getBoundingClientRect();
  check(brand.right <= nav.left && nav.right <= document.body.clientWidth, "Header navigation overflow");
  for (const item of document.querySelectorAll(".feedback .pill:not(:empty), .loading .spinner")) {
    const rect = item.getBoundingClientRect();
    check(rect.left >= brand.right && rect.right <= nav.left, "Feedback overlaps header controls");
  }
  return ["header", ".brand", ".brand img"].map(selector => {
    const {x, y, width, height} = document.querySelector(selector).getBoundingClientRect();
    return [x, y, width, height].join(",");
  }).join(" / ");
}

async function checkHeaderRoundTrip() {
  const initial = headerGeometry();
  await openSettings();
  check(headerGeometry() === initial, "Header shifted opening Settings: " + initial + " → " + headerGeometry());
  await home();
  check(headerGeometry() === initial, "Header shifted returning Home");
}

async function checkHeader() {
  await checkHeaderRoundTrip();
  document.documentElement.style.fontSize = "150%";
  await checkHeaderRoundTrip();
  document.documentElement.style.fontSize = "";
}

async function checkFolderAction() {
  checkHomeWidth();
  await checkHeader();
  check(el("account-label").hidden, "Single account label visible");
  check(el("folder-path").title === view.Destination, "Missing full folder path");
  check(el("folder-direction").textContent === "Two-way", "Missing sync direction");
  checkInViewport("open-folder");
  await click("open-folder");
  check(openRequests.length === 1 && openRequests[0] === view.ConnectionKey, "Wrong folder connection");
  view.OtherConfigured = true;
  view.AccountNumber = 2;
  await home();
  await checkHeader();
  check(!el("account-label").hidden && el("account-label").textContent === "Account 2", "Missing header identity");
  check(el("account-open").closest("section").id === "settings", "Other account action outside Settings");
  await openSettings();
  checkEntry("settings", 1);
  const rows = [...document.querySelectorAll(".preferences-row")];
  const delays = rows.map(row => row.getAnimations().find(animation => animation.animationName === "reveal")?.effect.getTiming().delay);
  check(delays.every((delay, index) => delay === (reducedMotion() ? undefined : index * 24)), "Settings stagger");
  rows.forEach(row => row.getAnimations().forEach(animation => animation.finish()));
  check(identityRequests === 0, "Settings summary loaded account identity");
  const row = el("account-open");
  const rowTop = row.getBoundingClientRect().top;
  let finishAccount;
  pendingAccount = new Promise(resolve => { finishAccount = resolve; });
  await click("account-open");
  check(el("account").hidden && !el("account").getAnimations().length, "Account entered before verification");
  const spinner = row.querySelector(".spinner");
  check(spinner && spinner.getClientRects().length && row.getAttribute("aria-busy") === "true" &&
    !el("progress").getClientRects().length && row.getBoundingClientRect().top === rowTop,
    "Account loading moved the row or missed the inline indicator");
  check((window.getComputedStyle(spinner).animationName === "none") ===
    window.matchMedia("(prefers-reduced-motion: reduce)").matches, "Account spinner motion preference");
  pendingAccount = undefined;
  finishAccount({Email: "test@example.invalid", Destination: view.Destination, ConnectionKey: view.ConnectionKey});
  await settle();
  checkEntry("account", 1);
  check(!row.querySelector(".spinner"), "Account loading indicator remained after navigation");
  check(identityRequests === 1, "Account row did not load identity");
  check(document.activeElement === el("account").querySelector("h1"), "Account heading focus");
  check(el("other-account").textContent === "Open account 1", "Wrong account switch");
  await click("other-account");
  check(otherAccountRequests === 1, "Other account action did not dispatch");
  await click("section-back");
  checkEntry("settings", -1);
  poll();
  await settle();
  check(!el("settings").getAnimations().length, "Status refresh replayed the page transition");
  check(document.activeElement === el("account-open"), "Account row did not regain focus");
  pendingAccount = Promise.reject(new Error("Account unavailable"));
  row.click();
  await settle();
  pendingAccount = undefined;
  check(!el("account").getAnimations().length && el("account").hidden, "Failed lookup opened Account");
  check(!row.querySelector(".spinner") && row.getAttribute("aria-busy") === "false" &&
    el("error").textContent === "Account unavailable", "Account failure left a spinner or hid the error");
  view.AccountNumber = 1;
  await home();
  await openSettings("account-open");
  check(el("other-account").textContent === "Open account 2", "Wrong account switch from account 1");
  await click("other-account");
  check(otherAccountRequests === 2, "Second account action did not dispatch");
  view.OtherConfigured = false;
  view.AccountNumber = 1;
  await home();
}

function checkConflictHighlight(conflict, other) {
  const tint = window.getComputedStyle(conflict, "::before");
  check(tint.backgroundColor !== window.getComputedStyle(other, "::before").backgroundColor,
    "Conflict row should stand out from other activity");
  check(parseFloat(tint.top) > 0 && parseFloat(tint.bottom) > 0 && parseFloat(tint.borderRadius) > 0,
    "Conflict highlight should have rounded corners and clear both dividers");
}

async function checkRecentChanges() {
  const {visibleActivity} = await import("/cmd/grove-desktop/assets/app.js");
  const time = new Date(Date.now() - 120000).toISOString();
  const rows = [
    {direction: "sync", outcome: "skipped", reason: "unchanged", path: "same.txt"},
    {direction: "sync", outcome: "skipped", reason: "metadata", path: "metadata.txt"},
    {direction: "sync", outcome: "skipped", reason: "conflict", path: "conflict.txt"},
    {direction: "upload", outcome: "failed", reason: "permission", path: "report.pdf"},
    {direction: "download", outcome: "completed", path: "images/<photo>.png"},
    {direction: "upload", outcome: "completed", path: "extra.docx"},
  ].map(row => ({...row, time}));
  check(typeof visibleActivity === "function", "Missing activity filtering helper");
  const recent = visibleActivity(rows, false).slice(0, 3);
  check(recent.map(row => row.path).join(",") === "conflict.txt,report.pdf,images/<photo>.png",
    "Filter routine checks before limiting rows");
  const important = [
    {outcome: "pending", reason: "metadata"}, {outcome: "interrupted", reason: "metadata"},
    {outcome: "failed", reason: "metadata"}, {outcome: "skipped", reason: "unknown"},
  ];
  check(visibleActivity(important, false).length === important.length, "Hid an unresolved operation or unfamiliar skip");
  activityResponse = () => rows;
  await home();
  const list = el("recent-list");
  check(list.children.length === 3 && list.firstElementChild.textContent.includes("conflict.txt") &&
    list.querySelector("summary").textContent.includes("Skipped · Conflict"), "Missing conflict reason in preview");
  checkConflictHighlight(list.firstElementChild, list.lastElementChild);
  check(list.textContent.includes("2 min ago") && list.textContent.includes("<photo>.png") &&
    !list.querySelector("photo"), "Preview uses relative time and literal paths");
  const disclosure = list.querySelector("summary");
  disclosure.focus();
  disclosure.click();
  poll();
  await settle();
  check(document.activeElement === disclosure && disclosure.parentElement.open, "Preview focus and disclosure on refresh");
  check(list.firstElementChild.getBoundingClientRect().bottom === list.children[1].getBoundingClientRect().top,
    "Expanded conflict details pushed the highlight away from the divider");
  activityResponse = () => rows.slice(3);
  poll();
  await settle();
  check(!list.contains(disclosure) && document.activeElement === el("recent-view-all"),
    "Focus moved to View all after the preview row was replaced");
  await click("recent-view-all");
  check(!el("activity").hidden, "View all opens Activity");
  const activity = el("activity-list");
  const original = Array.from(activity.children);
  activityResponse = () => structuredClone(rows.slice(3));
  poll();
  await settle();
  check(original.length === 3 && original.every((item, i) => activity.children[i] === item),
    "Unchanged Activity poll replaced rows");
  activityResponse = () => [{...rows[3], outcome: "completed", reason: ""}, rows[4]];
  poll();
  await settle();
  check(activity.children.length === 2 && activity.firstElementChild.textContent.includes("completed") &&
    !activity.textContent.includes("Permission denied") && activity.children[1] === original[1],
    "Activity poll missed a changed result, removed row or stable neighbor");
  activityResponse = () => Promise.reject(new Error("offline"));
  poll();
  await settle();
  check(!activity.children.length && el("activity-info").textContent.includes("Could not"), "Stale activity on error");
  activityResponse = () => rows.slice(3);
  poll();
  await settle();
  check(activity.children.length === 3 && el("activity-info").textContent.includes("3 of 3"), "Activity recovery");
  await home();

  activityResponse = () => rows.slice(0, 2);
  poll();
  await settle();
  check(!list.children.length && el("recent-info").textContent.includes("hidden"), "Routine checks in preview");
  await click("recent-view-all");
  check(!el("activity-list").children.length && el("activity-info").textContent.includes("Activity and exclusions"),
    "No guidance for hidden activity");
  await home();

  activityResponse = () => [];
  poll();
  await settle();
  const empty = el("recent-info").textContent;
  check(empty.includes("No recorded"), "Empty preview");
  activityResponse = () => Promise.reject(new Error("offline"));
  const headline = el("headline").textContent;
  poll();
  await settle();
  check(el("recent-info").textContent.includes("Could not") && el("headline").textContent === headline, "Activity rejection");

  let release;
  activityResponse = () => new Promise(resolve => { release = resolve; });
  poll();
  await settle();
  const pendingRequests = activityRequests.length;
  poll();
  await settle();
  check(activityRequests.length === pendingRequests, "Only one in-flight preview");
  await openSettings("settings-schedule");
  const focusedControl = el("seconds");
  focusedControl.focus();
  release(rows);
  await settle();
  check(document.activeElement === focusedControl, "Delayed preview preserved Settings focus");

  await home();
  const previousKey = view.ConnectionKey;
  view.ConnectionKey = "replacement";
  poll();
  await settle();
  activityResponse = () => rows;
  release([{time, direction: "download", outcome: "completed", path: "old-account.pdf"}]);
  await settle();
  check(!document.body.textContent.includes("old-account.pdf"), "Discard preview from replaced connection");
  poll();
  await settle();
  check(activityRequests.at(-1) === "replacement" && list.children.length === 3, "Use displayed connection for preview");
  await click("recent-view-all");
  check(activityRequests.at(-1) === "replacement", "Use displayed connection for full Activity");
  view.ConnectionKey = previousKey;
  activityResponse = undefined;
  await home();
}

async function checkSettingsAccess() {
  const prior = change;
  check(!el("preferences-open").hidden, "Missing read-only Settings");
  await click("preferences-open");
  await click("theme-dark");
  check(el("theme-dark").checked, "Local theme unavailable while sync is stopped");
  await click("theme-system");
  await click("settings-schedule");
  check(el("interval-save").disabled, "Stopped service allowed schedule edits");
  check(change === prior, "Settings inspection called Change");
  await click("section-back");
  check(document.activeElement === el("settings-schedule"), "Settings row did not regain focus");
  await click("settings-back");
  check(document.activeElement === el("preferences-open"), "Read-only Settings did not regain focus");
}

async function checkOutagePreferences() {
  view.TwoWay = false;
  await openSettings("settings-drive");
  await click("mode-toggle");
  failAfterUpgrade = true;
  el("mode-save").click();
  await settle();
  check(view.TwoWay && el("error").textContent && el("current-mode").textContent === "Direction unavailable" &&
    el("mode-review").hidden, "Unverified direction after enabling uploads");
  failAfterUpgrade = false;
  await home();
  const prior = change;
  const healthy = structuredClone(view);
  await openSettings("settings-schedule");
  el("seconds").value = "317";
  Object.assign(view, {Stage: "error", Service: "", IntervalSeconds: 0, AtLogin: false, TwoWay: false,
    Limits: {UploadKiB: 0, DownloadKiB: 0}});
  poll();
  await settle();
  check(el("interval-save").disabled && !el("settings-schedule-panel").hidden, "Outage edit access and navigation");
  await click("section-back");
  check(el("preference-drive").textContent === "Direction unavailable", "Outage displayed setup direction");
  await click("settings-drive");
  check(el("current-mode").textContent === "Direction unavailable", "Displayed incorrect mode");
  await click("section-back");
  check(el("preference-schedule").textContent.includes("5 min · Start at login on"), "Outage lost verified schedule");
  check(el("preference-bandwidth").textContent.includes("256 KiB/s"), "Outage lost verified bandwidth");
  await click("settings-schedule");
  check(el("seconds").value === "300" && el("login-toggle").checked && el("login-toggle").disabled,
    "Outage editor did not show verified values");
  await home();
  check(el("folder-direction").textContent === "Direction unavailable" &&
    el("status-details").textContent.includes("Direction unavailable"), "Outage displayed stale direction");
  view.ConnectionKey = "unknown-settings";
  await home();
  await click("preferences-open");
  check(el("preference-drive").textContent === "Direction unavailable", "Wrong account direction");
  check(el("preference-schedule").textContent.includes("Start at login unavailable"), "Unknown startup shown as Off");
  await click("settings-schedule");
  check(el("login-toggle").indeterminate && el("login-toggle").disabled, "Unknown login appeared unchecked");
  await click("section-back");
  check(!el("preference-bandwidth").textContent.includes("Unlimited"), "Unknown bandwidth shown as Unlimited");
  await click("settings-bandwidth");
  check(!el("download-unlimited").checked && !el("upload-unlimited").checked, "Unknown limits selected Unlimited");
  await home();
  Object.assign(view, healthy);
  await home();
  check(change === prior, "Outage inspection called Change");
}

async function checkDiagnosticsAccess() {
  const healthy = structuredClone(view);
  await openSettings("settings-help");
  await click("export-diagnostics");
  check(el("settings-help-details").textContent.includes("Last resultCompleted"), "Missing last sync result");
  await home();
  view.ConnectionKey = "replacement-diagnostics";
  await home();
  await openSettings("settings-help");
  check(!el("diagnostics-result").textContent.includes("grove-diagnostics.json"), "Previous connection diagnostic path visible");
  await home();
  for (const stage of ["service", "pending", "error"]) {
    Object.assign(view, {Stage: stage, ConnectionKey: stage === "error" ? "" : "replacement-diagnostics"});
    await home();
    check(el("settings-open").hidden && el("preferences-open").hidden, "Unexpected Settings for " + stage);
    if (!el("sync-details").open) await click("details-toggle");
    const exportButton = el("export-diagnostics");
    exportButton.focus();
    poll();
    await settle();
    check(document.activeElement === exportButton, "Diagnostic export lost focus during " + stage + " refresh");
    await click("export-diagnostics");
    check(el("diagnostics-result").textContent.includes("grove-diagnostics.json"), "Diagnostic export unavailable for " + stage);
  }
  await click("details-toggle");
  Object.assign(view, healthy);
  await home();
}

let dark = false;
let themeChanged;
export const System = {IsDarkMode: async () => dark};
export const Events = {
  On(name, callback) {
    if (name === "grove-theme-changed") themeChanged = callback;
  },
};

async function checkCompanionJourney() {
  const fits = label => check(document.documentElement.scrollWidth <= innerWidth, label + " overflow");
  const step = async id => {
    await click(id);
    fits(id);
  };
  const root = document.documentElement;
  const opened = openRequests.length;
  const saved = changes.length;
  const recent = el("recent-list");
  activityResponse = sampleTransfers;
  await home();
  fits("Home");
  check(recent.children.length === 3 && recent.firstElementChild.textContent.includes("Proposal.pdf") &&
    recent.firstElementChild.textContent.includes("Uploaded"), "Recent upload");
  root.style.fontSize = "150%";
  fits("Scaled home");
  checkInViewport("open-folder");
  checkInViewport("pause");
  check(el("open-folder").getBoundingClientRect().bottom <= el("controls").getBoundingClientRect().top,
    "Footer obscures Open folder at large text sizes");
  root.style.fontSize = "";
  if (innerWidth === 460) {
    check(el("now").getBoundingClientRect().top >= recent.getBoundingClientRect().bottom, "Controls obscure transfers");
    checkInViewport("pause");
  }
  await step("open-folder");
  check(openRequests.length === opened + 1, "Expected one folder request");
  await step("details-toggle");
  for (const time of [view.Sync.last_recorded.attempt_finished_at, view.Sync.last_recorded.next_attempt_at]) {
    check(el("status-details").textContent.includes(new Date(time).toLocaleString()), "Missing exact time");
  }
  await step("details-toggle");
  root.style.fontSize = "150%";
  for (const id of ["settings-open", "settings-drive", "choose-folders", "whole", "folders-review",
    "folders-cancel", "section-back", "settings-back"]) await step(id);
  check(!el("status").hidden && changes.length === saved, "Scope cancellation");
  root.style.fontSize = "";
  activityResponse = undefined;
  await home();
}

async function checkThemeChange() {
  const background = () => window.getComputedStyle(document.body).backgroundColor;
  const initial = background();
  const prior = changes.length;
  await openSettings();
  check(el("theme-system")?.checked, "Missing default System theme");
  checkInViewport("theme-dark");
  await click("theme-light");
  const firstConfirmation = el("saved-status").querySelector(".pill");
  const light = background();
  const mark = document.querySelector(".brand img");
  check(mark.currentSrc.endsWith("/pines.svg"), "Light theme logo");
  dark = true;
  themeChanged();
  await settle();
  check(background() === light, "Native dark mode overrode Light");
  await click("theme-dark");
  const secondConfirmation = el("saved-status").querySelector(".pill");
  check(firstConfirmation && secondConfirmation && firstConfirmation !== secondConfirmation,
    "A second save should restart the confirmation");
  const night = background();
  check(night !== light && mark.currentSrc.endsWith("/pines-dark.svg"), "Dark theme and logo");
  dark = false;
  themeChanged();
  await settle();
  check(background() === night && window.localStorage.getItem("grove.theme") === "dark", "Keep Dark preference");
  await click("settings-drive");
  check(!el("theme-dark").getClientRects().length, "Theme appears inside sync settings");
  await click("section-back");
  check(el("theme-dark").checked && background() === night, "Settings reset the theme");
  await click("theme-system");
  await home();
  check(background() === initial, "Return to System");
  check(changes.length === prior, "Theme changed sync settings");
  dark = true;
  themeChanged();
  await settle();
  if (!window.matchMedia("(prefers-color-scheme: dark)").matches) check(background() !== initial, "Native dark mode");
  dark = false;
  themeChanged();
  await settle();
  check(background() === initial, "Restore system theme");
}

export async function checkDesktop() {
  await settle();
  if (restoreTheme) {
    check(el("theme-dark").checked && document.documentElement.dataset.theme === "dark", "Restore saved theme");
    window.localStorage.removeItem("grove.theme");
    window.dispatchEvent(new window.StorageEvent("storage", {key: "grove.theme"}));
    check(el("theme-system").checked, "Reset from another window");
  }
  await checkHomeStatus();
  const now = Date.now();
  view.Sync.last_recorded.attempt_finished_at = new Date(now - 120000).toISOString();
  view.Sync.last_recorded.next_attempt_at = new Date(now + 180000).toISOString();
  await home();
  check(el("headline").textContent.startsWith("Synced"), "Missing completed attempt");
  await checkLandscape();
  await checkSkippedFiles();
  await checkSharedFolders();
  await checkSharedBrowser();
  await checkSettingsDrafts();
  await checkOutagePreferences();
  await checkDiagnosticsAccess();
  await checkFolderAction();
  await checkRecentChanges();
  await checkCompanionJourney();
  await checkThemeChange();
  checkInViewport("now");
  view.NeedsDownload = true;
  await home();
  check(!el("headline").textContent.startsWith("Synced") && el("status").dataset.tone !== "healthy", "Pending download appeared synced");
  view.NeedsDownload = false;
  await home();
  check(el("status").dataset.tone === "healthy", "Healthy landscape");
  check(!el("sync-details").open, "Details expanded by default");
  await click("details-toggle");
  check(el("status-details").textContent.includes(view.Destination), "Missing destination in details");
  el("details-toggle").focus();
  poll();
  await settle();
  check(document.activeElement === el("details-toggle") && el("sync-details").open, "Details focus on refresh");
  check(document.documentElement.scrollWidth <= innerWidth, "Destination overflow");
  let release;
  delayed = new Promise(resolve => { release = resolve; });
  poll();
  await openActivity();
  release(structuredClone(view));
  delayed = undefined;
  await settle();
  check(!el("activity").hidden, "Late status reply interrupted navigation");
  check(document.activeElement === el("activity").querySelector("h1"), "Activity heading focus");
  const files = () => Array.from(el("activity-list").querySelectorAll("strong"), item => item.textContent).join(",");
  check(files() === "new.txt,conflict.txt", "Default activity must retain uploads and conflict skips");
  checkConflictHighlight(el("activity-list").lastElementChild, el("activity-list").firstElementChild);
  check(el("activity-info").textContent.includes("2 of 2"), "Hidden checks counted");
  view.OtherConfigured = true;
  await openSettings("settings-activity");
  check(!el("show-unchanged").checked, "Routine checks enabled by default");
  function feedbackGeometry() {
    const normal = headerGeometry();
    document.documentElement.style.fontSize = "150%";
    const large = headerGeometry();
    document.documentElement.style.fontSize = "";
    return normal + " / " + large;
  }
  const headerBeforeSave = feedbackGeometry();
  const toggle = el("show-unchanged");
  const top = toggle.getBoundingClientRect().top;
  delayed = new Promise(resolve => { release = resolve; });
  toggle.focus();
  toggle.click();
  check(toggle.closest("[inert]") && !toggle.disabled && toggle.getBoundingClientRect().top === top, "Saving moved the setting");
  const saving = el("save-status");
  const visible = () => window.getComputedStyle(saving).opacity === "1";
  check(saving.getAttribute("role") === "status" && saving.textContent && !visible(), "Quick save flashed");
  await new Promise(resolve => setTimeout(resolve, 350));
  check(visible() && saving.textContent === "Saving…" && toggle.getBoundingClientRect().top === top,
    "Slow save needs feedback without a layout shift");
  checkInViewport("save-status");
  check(feedbackGeometry() === headerBeforeSave, "Saving shifted the header");
  check(saving.querySelector(".spinner") && !el("saved-status").textContent, "Pending save spinner missing");
  check(!el("account-label").hidden && document.documentElement.scrollWidth <= innerWidth,
    "Save feedback overflowed the two-account header");
  delayed = undefined;
  release(structuredClone(view));
  await settle();
  check(!saving.textContent && !toggle.disabled && document.activeElement === toggle &&
    toggle.getBoundingClientRect().top === top, "Save completion moved the control or left pending feedback");
  const saved = el("saved-status");
  check(saved.textContent.includes("Saved") && !saving.querySelector(".spinner"), "Save confirmation missing");
  checkInViewport("saved-status");
  check(feedbackGeometry() === headerBeforeSave, "Saved confirmation shifted the header");
  checkSavedFade(saved);
  check(view.ShowUnchanged, "Missing saved preference");
  view.OtherConfigured = false;
  await home();
  check(el("recent-list").textContent.includes("metadata.txt") &&
    el("recent-list").textContent.includes("same.txt"), "Opted-in checks missing from preview");
  await openActivity();
  check(files() === "same.txt,new.txt,metadata.txt,conflict.txt", "Retained checks missing");
  check(el("activity-info").textContent.includes("4 of 4"), "Opted-in activity count");
  el("outcome-filter").value = "skipped";
  el("outcome-filter").onchange();
  check(files() === "same.txt,metadata.txt,conflict.txt", "Skipped filter");
  checkConflictHighlight(el("activity-list").lastElementChild, el("activity-list").children[1]);
  await openSettings("settings-activity");
  check(el("show-unchanged").checked, "Lost saved preference");
  await click("show-unchanged");
  await openActivity();
  check(files() === "conflict.txt" && el("activity-info").textContent.includes("1 of 2"),
    "Skipped filter should keep conflict skips and omit routine checks");
  el("outcome-filter").value = "";
  await openSettings("settings-bandwidth");
  checkEntry("settings", 1);
  check(el("upload-unlimited").checked && el("download-rate").value === "256", "Bandwidth settings");
  check(document.activeElement === el("settings-title"), "Bandwidth heading focus");
  check(document.documentElement.scrollWidth <= innerWidth, "Bandwidth overflow");
  await click("download-unlimited");
  check(el("download-rate").disabled && el("upload-unlimited").checked, "Unlimited limits are independent");
  await click("upload-unlimited");
  el("upload-rate").value = "64";
  await savePreference(el("bandwidth-save"), el("download-unlimited"));
  check(!el("error").textContent, el("error").textContent);
  check(change.Action === "bandwidth" && change.Limits.DownloadKiB === 0 && change.Limits.UploadKiB === 64, "Bandwidth directions");
  await openSettings("settings-schedule");
  el("seconds").value = "317";
  await click("interval-save");
  check(change.Action === "interval" && change.Seconds === 317, "Custom interval seconds");
  await openSettings("settings-schedule");
  check(!el("watch-settings").hidden, "Missing two-way watch settings");
  const watch = el("watch-toggle");
  check(watch.type === "checkbox" && !watch.checked && watch.labels.length, "Missing labeled watch checkbox");
  rejectChange = true;
  await savePreference(watch, el("login-toggle"));
  check(!watch.checked && el("error").textContent && !saved.textContent, "Rejected watch edit lost verified value");
  rejectChange = false;
  await openSettings("settings-schedule");
  el("watch-toggle").scrollIntoView({block: "center"});
  const watchTop = el("watch-toggle").getBoundingClientRect().top;
  const scroll = window.scrollY;
  await click("watch-toggle");
  check(change.Action === "watch-on" && watch.checked && view.WatchLocal, "Enable watching");
  check(window.scrollY === scroll && el("watch-toggle").getBoundingClientRect().top === watchTop,
    "Quick save shifted the schedule page");
  await new Promise(resolve => setTimeout(resolve, 350));
  check(!visible() && !saving.textContent, "Quick save left a delayed indicator");
  check(saved.textContent.includes("Saved"), "Quick save missing confirmation");
  await new Promise(resolve => setTimeout(resolve, 1400));
  check(!saved.textContent && window.scrollY === scroll, "Confirmation did not clear in place");
  await openSettings("settings-schedule");
  check(watch.checked, "Watch setting did not persist");
  watch.labels[0].click();
  await settle();
  check(change.Action === "watch-off" && !watch.checked && !view.WatchLocal, "Disable watching by label");
  view.TwoWay = false;
  await openSettings("settings-schedule");
  check(el("watch-settings").hidden, "Watching offered for download only");
  view.TwoWay = true;
  await openSettings("account-open");
  await click("reauthorize");
  check(change.Action === "reauthorize" && el("reauthorize-result").textContent.includes("restored"), "Restore account access");
  await click("disconnect");
  check(document.activeElement === el("account-cancel"), "Disconnect confirmation");
  await click("account-cancel");
  await home();
  await openSettings("settings-help");
  await click("export-diagnostics");
  check(el("diagnostics-result").textContent.includes("grove-diagnostics.json"), "Diagnostic export");
  await home();
  await click("now");
  check(change.Action === "sync", "Manual sync");
  view.Paused = true;
  await home();
  check(el("now").disabled && el("headline").textContent === "Sync paused", "Paused");
  checkInViewport("pause");
  await click("pause");
  check(change.Action === "resume", "Resume");
  view.Paused = false;
  const last = view.Sync.last_recorded;
  last.outcome = "failed";
  await home();
  check(!el("summary").textContent.includes("successful") && !el("attention").hidden, "Failed attempt");
  checkInViewport("now");
  for (const [reason, title] of [
    ["PRIVATE", "Sync failed"], ["sync_timeout", "Sync timed out"], ["drive_permission_denied", "Drive access denied"],
    ["local_permission_denied", "Local access denied"], ["authentication_required", "Google sign-in needed"],
  ]) {
    last.reason = reason;
    await home();
    check(el("headline").textContent === title && !el("status-message").textContent.includes("PRIVATE"), reason);
  }
  check(el("status-message").textContent.includes(el("reauthorize").textContent), "Sign-in recovery action");
  await click("check-account");
  check(!el("account").hidden, "Check account without disconnecting");
  last.outcome = "cancelled";
  last.reason = "cancelled";
  await home();
  check(el("headline").textContent === "Sync interrupted" && el("check-account").hidden, "Interrupted attempt");
  last.outcome = "failed";
  last.reason = "connection_failed";
  view.Sync.profile.recovery_pending = true;
  view.RecoveryPath = "reports/<pending>.txt";
  await home();
  check(el("headline").textContent === "Recovery pending" && el("now").textContent === "Recover and sync", "Uncertain write");
  check(el("status-details").textContent.includes(view.RecoveryPath) && el("status-message").textContent.includes("network"), "Recovery path and cause");
  view.Sync.profile.recovery_pending = false;
  await home();
  check(el("now").textContent === "Retry sync" && el("headline").textContent === "Connection failed", "Connection failure");
  check(change.Action === "resume", "Diagnostics triggered a change");
  await openSettings("settings-help");
  await click("export-diagnostics");
  check(el("diagnostics-result").textContent.includes("grove-diagnostics.json"), "Diagnostic export");
  await home();
  await click("now");
  check(change.Action === "sync", "Retry via scheduler");
  last.outcome = "completed";
  last.reason = "";
  await home();
  check(el("attention").hidden && el("now").textContent === "Sync now", "Recovered");
  view.Sync.profile.conflict_count = 1;
  el("now").focus();
  view.Sync.profile.recovery_pending = true;
  poll();
  await settle();
  check(document.activeElement === el("now"), "Recovery refresh preserves action focus");
  const firstAction = el("status").querySelector("button:not([hidden])");
  check(el("headline").textContent === "Recovery pending", "Recovery takes precedence over conflicts");
  check(firstAction.textContent === "Recover and sync" && !firstAction.disabled, "Recovery must be the first action");
  checkInViewport(firstAction.id);
  check(!el("conflicts-open").hidden, "Conflict review remains accessible");
  await click(firstAction.id);
  check(change.Action === "sync", "Recovery through the existing scheduler");
  view.Sync.profile.recovery_pending = false;
  view.Sync.profile.conflict_count = 1;
  await home();
  checkInViewport("conflicts-open");
  await click("conflicts-open");
  el("conflict-list").querySelector("button").click();
  check(document.activeElement === el("resolution-cancel"), "Conflict confirmation");
  await click("resolution-cancel");
  await click("conflicts-back");
  check(change.Action === "sync", "Canceled choices must not change state");
  view.Sync.profile = {population_complete: false};
  await home();
  check(!el("restore").hidden && el("now").disabled, "Restore action");
  view.Sync.profile = null;
  view.Sync.last_recorded = {phase: "syncing", updated_at: last.attempt_finished_at};
  await home();
  check(el("summary").textContent === "Checking files and changes" && el("transfers").hidden, "Scanning before planning");
  view.Sync.last_recorded.pending = {downloads: 9, uploads: 7};
  await home();
  check(el("counts").querySelector("dd").textContent === "9", "Pending transfers");
  await checkTransferBars();
  view.Stage = "service";
  await home();
  check(el("headline").textContent === "Setup incomplete", "Setup takes precedence over progress");
  check(!el("transfers").hidden && el("counts").querySelector("dd").textContent === "9", "Pending transfers during setup");
  view.Sync.last_recorded.pending = null;
  await home();
  check(el("summary").textContent === "Checking files and changes" && el("transfers").hidden, "Scanning during setup");
  view.Stage = "ready";
  view.Sync.last_recorded.pending = {downloads: 9, uploads: 7};
  await home();
  const mark = document.querySelector(".brand img");
  const arrows = document.querySelector(".sync-mark");
  const dark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  check(mark.currentSrc.endsWith(dark ? "/pines-dark.svg" : "/pines.svg"), "Pine contrast");
  check(arrows.getAnimations({subtree: true}).length === (reduced ? 0 : 2), "Arrow motion preference");
  check(arrows.getClientRects().length && !mark.getClientRects().length, "Sync arrows");
  view.Service = "";
  await home();
  check(mark.getClientRects().length && !arrows.getClientRects().length, "Restore paired pines");
  check(el("controls").hidden && el("transfers").hidden, "Stale progress");
  check(el("settings-open").hidden && !el("retry").hidden, "Unavailable service");
  checkInViewport("retry");
  await checkSettingsAccess();
  await click("preferences-open");
  await click("account-open");
  check(el("reauthorize").disabled, "Stopped service allowed authorization changes");
  await click("disconnect");
  check(!el("account-confirm").hidden && el("account-apply").textContent === "Confirm disconnect",
    "Stopped service lost confirmed disconnect");
  await click("account-cancel");
  await click("switch");
  check(!el("account-confirm").hidden && el("account-apply").textContent === "Disconnect and continue",
    "Stopped service lost confirmed account switch");
  await click("account-cancel");
  await home();
  view.Sync.owner = "inactive";
  view.Service = "failed";
  view.WatchLocal = true;
  await home();
  check(!el("watch-recover").hidden, "Missing watcher recovery");
  await click("watch-recover");
  check(change.Action === "watch-off", "Recover without watching");
  view.WatchLocal = false;
  for (const service of ["failed", "active"]) {
    view.Service = service;
    await home();
    check(el("headline").textContent === "Service unavailable", "Service ownership warning");
    check(el("controls").hidden && el("settings-open").hidden, "Unsafe service controls");
    check(!el("retry").hidden, "Missing retry for " + service + " service without an owner");
  }
  await click("retry");
  check(el("retry").hidden && !el("controls").hidden && !el("settings-open").hidden, "Service recovery");
  check(el("preferences-open").hidden, "Duplicate Settings entry after recovery");
  await openSettings("settings-schedule");
  check(!el("interval-save").disabled, "Settings remained disabled after restart");
  await home();
  view.MacSync = true;
  view.ManualLoad = true;
  view.Service = "inactive";
  await home();
  check(el("manual-load").textContent.includes("launchctl bootstrap") && el("retry").hidden, "Mac manual launch instructions");
  check(document.documentElement.scrollWidth <= innerWidth, "Launch command overflow");
  const previousAccount = view.AccountNumber;
  view.AccountNumber = 2;
  await home();
  check(el("manual-load").textContent.includes("com.torfstack.groved.desktop2.plist") &&
    el("account-label").textContent === "Account 2" && !el("account-label").hidden, "Mac second account identity");
  view.ManualLoad = false;
  view.Service = "active";
  await home();
  check(!el("manual-load"), "Stale bootstrap instructions");
  await openSettings("settings-schedule");
  check(el("login-toggle").getClientRects().length && el("watch-toggle").getClientRects().length, "Mac login and watch preferences");
  await click("watch-toggle");
  check(change.Action === "watch-on" && view.WatchLocal, "Mac watch enable");
  await click("watch-toggle");
  check(change.Action === "watch-off" && !view.WatchLocal, "Mac watch disable");
  if (!view.AtLogin) await click("login-toggle");
  check(view.AtLogin, "Mac login preference not enabled");
  view.Service = "inactive";
  window.dispatchEvent(new Event("grove-status"));
  await settle();
  check(!el("login-toggle").disabled && el("interval").disabled, "Mac login opt-out when stopped");
  await click("login-toggle");
  check(!view.AtLogin && change.Action === "login-off" && el("login-toggle").disabled, "Mac login preference after stop");
  view.Service = "active";
  await home();
  await openSettings("account-open");
  check(el("disconnect").getClientRects().length && el("reset-open").getClientRects().length &&
    el("other-account").textContent.includes("account 1"), "Mac account actions");
  await click("disconnect");
  await click("account-cancel");
  await click("reset-open");
  await click("reset-cancel");
  view.AccountNumber = previousAccount;
  view.MacSync = false;
  await home();
  await checkReset();
  view.Stage = "setup";
  await home();
  check(document.querySelector("nav").hidden && !el("signin").hidden, "Setup navigation");
  check(el("account-label").hidden, "Single account label visible during first run");
  checkInViewport("connect");
  await click("connect");
  check(!el("client-help").hidden && el("access-help").textContent.includes("read access"), "Manual client and read-only guidance");
  check(signIn.chooseFile && el("client-options").hidden, "Unconfigured build requires a client file");
  view.HasGoogleClient = true;
  window.dispatchEvent(new Event("grove-status"));
  await settle();
  check(el("client-help").hidden && !el("client-options").hidden, "Configured sign-in guidance");
  pendingSignIn = true;
  await click("connect");
  check(!signIn.chooseFile && !signIn.twoWay && el("connect").disabled, "Configured download authorization");
  await click("cancel-signin");
  check(!el("connect").disabled && el("cancel-signin").hidden, "Sign-in cancellation");
  pendingSignIn = false;
  await click("two-way");
  check(el("access-help").textContent.includes("Trash"), "Two-way deletion warning");
  check(document.documentElement.scrollWidth <= innerWidth, "Sign-in overflow");
  await click("connect");
  check(!signIn.chooseFile && signIn.twoWay, "Configured two-way retry");
  el("client-options").open = true;
  await click("choose-client");
  check(signIn.chooseFile, "Explicit developer client");
  view.SignedIn = true;
  await home();
  check(!el("setup").hidden, "Signed-in setup");
  document.querySelector('input[value="selected"]').click();
  await settle();
  el("folders").querySelector("input").click();
  await settle();
  el("folders").querySelector("button").click();
  await settle();
  const nested = el("folders").querySelector("input");
  check(nested.checked && nested.disabled, "Child inherits the selected parent");
  await click("destination");
  await click("start");
  const review = el("review-details").textContent;
  check(!el("review").hidden && review.includes("Projects") && !review.includes("Subfolder") &&
    review.includes("/fixture/Drive"), "Review the selected parent and destination");
  check(!el("confirm").hidden, "Missing full setup confirmation");
  await click("back");
  view.MacSync = true;
  await home();
  await click("start");
  check(!el("confirm").hidden && !el("review-details").textContent.includes("Start at login"), "Mac sync review");
  await click("back");
  view.MacSync = false;
  view.ReviewOnly = true;
  view.TwoWay = true;
  await home();
  check(!el("login").getClientRects().length, "Review offered login startup");
  await click("start");
  const summary = el("review-details").textContent;
  check(el("confirm").hidden && summary.includes("Two-way") && summary.includes("Projects") &&
    !summary.includes("Start at login"), "Review-only setup offered sync or lost direction");
  await click("back");
  check(!el("setup").hidden, "Cannot return from review");
}

async function checkReset() {
  await openSettings();
  await click("theme-dark");
  await click("account-open");
  await click("reset-open");
  const dialog = el("reset-review");
  check(dialog.open && document.activeElement === el("reset-cancel"), "Reset needs a safe default");
  check(dialog.textContent.includes(view.Destination) && dialog.textContent.includes("test@example.invalid"), "Missing reset identity");
  check(dialog.scrollWidth <= dialog.clientWidth, "Reset review overflow");
  checkInViewport("reset-cancel");
  checkInViewport("reset-apply");
  await click("reset-cancel");
  check(!dialog.open && !resets.length && el("theme-dark").checked, "Cancel changed the account");
  await click("reset-open");
  el("reset-apply").click();
  el("reset-apply").click();
  await settle();
  check(resets.length === 1 && el("error").textContent && !el("finish-reset").hidden, "Reset retry unavailable");
  check(el("finish-disconnect").hidden && el("retry").hidden && el("theme-dark").checked, "Unsafe partial reset");
  await click("finish-reset");
  check(resets.length === 2 && !el("signin").hidden && !el("two-way").checked && el("login").checked, "Fresh setup defaults");
  check(el("theme-system").checked && !window.localStorage.getItem("grove.theme"), "Theme survived reset");
}

async function checkNestedScope() {
  const previous = folderView;
  folderView = {Revision: "2", All: true, Selected: [], Folders: [
    {ID: "parent", Path: "Projects"}, {ID: "child", Path: "Projects/Active"},
    {ID: "other", Path: "Projects/Archive"},
  ]};
  const effects = () => new Map([...el("folder-changes").querySelectorAll("dt")]
    .map(label => [label.nextElementSibling.textContent, label.textContent]));
  await click("choose-folders");
  await click("whole");
  el("choices").querySelectorAll("input")[1].click();
  await click("folders-review");
  check(effects().get("Projects") === "Partially synced" && effects().get("Projects/Archive") === "Keep local copy only",
    "Nested selection excluded its parent");
  await click("folders-cancel");
  folderView.All = false;
  folderView.Selected = ["child"];
  await click("choose-folders");
  await click("whole");
  await click("folders-review");
  check(effects().get("Projects") === "Sync all contents" && effects().get("Projects/Archive") === "Newly included",
    "Expanding nested selection treated the parent as new");
  await click("folders-cancel");
  folderView = previous;
}

async function checkUnavailableSelection() {
  const prior = structuredClone(folderView);
  folderView.Selected = ["missing"];
  await click("choose-folders");
  check(el("folders-review").disabled && !el("whole").checked && el("folder-warning").textContent.includes("unavailable"),
    "Missing selection implicitly broadened or warning absent");
  el("choices").querySelector("input").click();
  await click("folders-review");
  check(el("folder-changes").textContent.includes("Keep local") && el("folders-save").textContent.includes("Replace"),
    "Unavailable selection replacement missing confirmation");
  folderView.Folders.push({ID: "missing", Path: "Back again"});
  el("folders-save").click();
  await settle();
  check(el("error").textContent && changes.length === 0, "Applied repair after folder reappeared");
  folderView.Folders.pop();
  await click("choose-folders");
  el("choices").querySelector("input").click();
  await click("folders-review");
  await click("folders-save");
  check(changes.length === 1 && change.FolderIDs?.join() === "a" && change.SelectionRevision === "1",
    "Did not save explicit replacement");
  changes.length = 0;
  folderView = prior;
}

async function checkSettingsDrafts() {
  changes.length = 0;
  await openSettings("settings-drive");
  await click("review-shortcuts");
  check(el("shortcut-list").textContent.includes("Scores") && changes.length === 0, "Shortcut review changed settings");
  document.querySelector(".shortcut-save").click();
  await settle();
  check(change.Action === "shortcut" && change.ShortcutKey === "choice" && change.KeepOffline, "Wrong shortcut selection");
  changes.length = 0;
  await checkNestedScope();
  await checkUnavailableSelection();
  await click("mode-toggle");
  check(changes.length === 0, "Direction changed before confirmation");
  await click("mode-cancel");
  view.TwoWay = false;
  poll();
  await settle();
  await click("mode-toggle");
  check(el("mode-review").textContent.includes("First"), "Upload review missing current selection");
  folderView.Selected = ["b"];
  el("mode-save").click();
  await settle();
  check(el("error").textContent && changes.length === 0, "Enabled uploads after scope changed");
  folderView.Selected = ["a"];
  view.TwoWay = true;
  poll();
  await settle();
  await click("choose-folders");
  const boxes = () => el("choices").querySelectorAll("input");
  view.ConnectionKey = "replacement";
  el("folders-review").click();
  await settle();
  check(el("error").textContent && !el("folders-save").getClientRects().length, "Reviewed another account’s folders");
  view.ConnectionKey = "fixture-connection";
  await click("choose-folders");
  boxes()[0].click();
  check(el("folders-review").disabled, "Empty selection offered review");
  boxes()[1].click();
  await click("folders-review");
  check(["First", "Second"].every(name => el("folder-changes").textContent.includes(name)), "Missing scope changes");
  await click("folders-cancel");
  check(changes.length === 0, "Cancel applied settings");
  const baseline = structuredClone(folderView);
  for (const mutate of [() => folderView.Folders.pop(), () => folderView.Folders[1].Path = "Moved",
    () => folderView.Selected = ["b"], () => folderView.All = true]) {
    await click("choose-folders");
    boxes()[1].click();
    mutate();
    el("folders-review").click();
    await settle();
    check(el("error").textContent && !el("folders-save").getClientRects().length, "Obsolete folder review offered Save");
    folderView = structuredClone(baseline);
  }
  await click("choose-folders");
  boxes()[1].click();
  await click("folders-review");
  folderView.Folders.pop();
  el("folders-save").click();
  await settle();
  check(el("error").textContent && changes.length === 0, "Applied expired folder review");
  folderView = baseline;
  await click("choose-folders");
  await click("whole");
  await click("folders-review");
  check(el("folder-changes").textContent.includes("Entire root"), "Whole root not explicit");
  el("folders-save").focus();
  el("folders-save").click();
  el("folders-save").click();
  await settle();
  check(changes.length === 1 && change.Action === "folders" && change.FolderIDs === null && change.SelectionRevision === "1", "Duplicate or invalid folder save");
  check(document.activeElement === el("choose-folders"), "Folder save lost keyboard focus");
  await click("mode-toggle");
  el("mode-save").focus();
  await click("mode-save");
  check(document.activeElement === el("mode-toggle"), "Direction save lost keyboard focus");
  changes.length = 0;
  await openSettings("settings-activity");
  await click("ignore-open");
  await click("ignore-preview");
  check(!el("ignore-save").disabled, "Preview unavailable");
  el("ignore-rules").value = "*.tmp";
  el("ignore-rules").oninput();
  el("ignore-save").click();
  check(changes.length === 0 && el("ignore-save").disabled, "Expired preview applied");
  await click("ignore-preview");
  let release;
  delayed = new Promise(resolve => { release = resolve; });
  el("ignore-save").click();
  await settle();
  el("ignore-rules").value = "*.bak";
  el("ignore-rules").oninput();
  delayed = undefined;
  release(structuredClone(view));
  await settle();
  check(changes.length === 0, "Edited preview applied during verification");
  rejectChange = true;
  el("show-unchanged").click();
  check(el("show-unchanged").closest("[inert]") && !el("show-unchanged").disabled &&
    el("save-status").textContent, "No pending feedback");
  await settle();
  rejectChange = false;
  check(!el("show-unchanged").checked && el("error").textContent && !el("save-status").textContent,
    "Rejected preference stayed enabled or pending");
  await click("ignore-open");
  await click("ignore-preview");
  el("ignore-save").focus();
  await click("ignore-save");
  check(document.activeElement === el("ignore-open"), "Ignore save lost keyboard focus");
  changes.length = 0;
  await openSettings("settings-schedule");
  el("interval").value = "900";
  el("interval").onchange();
  check(el("seconds").value === "900", "Common interval");
  el("seconds").value = "180";
  view.Service = "inactive";
  poll();
  await settle();
  el("interval-save").click();
  check(el("interval-save").disabled && changes.length === 0, "Service stopped mid-edit");
  view.Service = "active";
  poll();
  await settle();
  rejectChange = true;
  const login = el("login-toggle");
  check(login.type === "checkbox" && login.labels.length && login.checked, "Missing labeled login checkbox");
  await savePreference(login, el("watch-toggle"));
  check(el("error").textContent.includes("Cannot save") && view.AtLogin &&
    login.checked, "Rejected login edit lost verified value");
  rejectChange = false;
  await click("login-toggle");
  check(!el("settings-schedule-panel").hidden && !view.AtLogin &&
    !login.checked && change.Action === "login-off", "Did not verify login in place");
  await click("login-toggle");
  check(view.AtLogin && login.checked && change.Action === "login-on", "Enable login");
  await home();
  view.Sync.profile.conflict_count = 1;
  await home();
  await click("conflicts-open");
  el("conflict-list").querySelector("button").click();
  const original = view.ConnectionKey;
  view.ConnectionKey = "replacement";
  const prior = change;
  el("resolution-apply").click();
  await settle();
  check(change === prior && changes.at(-1).key === original && el("error").textContent, "Conflict resolved on another account");
  view.ConnectionKey = original;
  delete view.Sync.profile.conflict_count;
  view.Sync.profile.population_complete = false;
  await home();
  await click("restore");
  check(change.Action === "restore", "Restore missing connection");
  view.Sync.profile.population_complete = true;
  await home();
}
