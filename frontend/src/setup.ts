import { ui } from "./ui.svelte";
import { el } from "./dom";
import { call } from "./desktop";
import { action, details, show } from "./navigation";
import { status } from "./status";
import type { Folder, Tree } from "./desktop";
import { modeLabel } from "./preferences";
import { updateActivityConnection } from "./activity";
import { invalidateRules } from "./settings";

let twoWay = false;
export function setDirection(enabled: boolean) {
  twoWay = enabled;
  el("direction").textContent = modeLabel(enabled);
}
export let tree: Tree | undefined;
let byID = new Map<string, Folder>();
let root = "";
let current = "";
let destination = "";
let selected = new Set<string>();
export let fresh = false;
let needsRoot = false;
const folders = () => tree?.Folders ?? [];
const path = (id: string) => byID.get(id)?.Path ?? "";
const label = (id: string) => ["My Drive", path(id)].filter(Boolean).join(" / ");
const partial = () =>
  document.querySelector<HTMLInputElement>('input[name="scope"]:checked')!.value === "selected";
const inRoot = (folder: Folder | undefined): folder is Folder =>
  Boolean(root && folder && (root === tree?.RootID || folder.Path.startsWith(path(root) + "/")));
const selectedFolders = () => [...selected].map((id) => byID.get(id)).filter(inRoot);
const effectiveSelection = (values = selectedFolders()) => {
  return values.filter((folder) => !values.some((parent) => folder.Path.startsWith(parent.Path + "/")));
};

export function renderFolders() {
  const chosen = selectedFolders();
  const effective = effectiveSelection(chosen);
  el("root").textContent = needsRoot
    ? "Choose a new sync root."
    : root
      ? "Sync root · " + label(root)
      : "Loading My Drive folders";
  el("current").textContent = current ? label(current) : "";
  el("up").disabled = !tree || current === tree.RootID;
  el("use-root").disabled = !current || current === root || !fresh;
  el("start").disabled = ui.busy || needsRoot || !fresh || !destination || (partial() && effective.length === 0);
  el("selection").textContent = partial() ? effective.length + " selected folders" : "";
  ui.browsed = !!tree;
  const prefix = path(current);
  const selective = partial();
  ui.folders = folders()
    .filter((folder) => folder.Path.split("/").slice(0, -1).join("/") === prefix)
    .map((folder) => {
      const inherited = chosen.some((ancestor) => folder.Path.startsWith(ancestor.Path + "/"));
      return {
        ...folder,
        selectable: selective && inRoot(folder),
        checked: inherited || selected.has(folder.ID),
        disabled: inherited || !fresh,
      };
    });
}

export function selectFolder(id: string, checked: boolean) {
  if (checked) selected.add(id);
  else selected.delete(id);
  renderFolders();
}

export function enterFolder(id: string) {
  current = id;
  renderFolders();
  el("up").focus();
}

export function setDestination(value: string) {
  destination = el("destination-path").textContent = value;
  renderFolders();
}

export async function loadFolders() {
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
  if (lostSelection)
    throw new Error("Some selected folders are no longer under the chosen root. Review the remaining selection.");
}
function explainAccess() {
  el("access-help").textContent = el("two-way").checked
    ? "Google grants read and write access to all of Drive. After the first download, deleting a synced file locally can move it to Drive’s Trash."
    : "Google grants read access to all of Drive. Grove downloads the folders you choose and won’t upload your edits.";
}
export function configureSignIn(configured: boolean) {
  explainAccess();
  el("client-help").hidden = configured;
  el("connect-help").textContent = configured
    ? "Sign in through your browser, then choose your Drive folders and an empty folder on this computer."
    : "This build needs a Google Desktop app client JSON. Choose the file to continue in your browser.";
  el("connect").textContent = configured ? "Sign in with Google" : "Choose client and sign in";
  el("connect").onclick = () => signIn(!configured);
  el("client-options").hidden = !configured;
}

export function resetSetup() {
  tree = undefined;
  byID.clear();
  root = current = destination = "";
  selected.clear();
  needsRoot = fresh = false;
  updateActivityConnection("");
  el("ignore-rules").value = "";
  invalidateRules();
  details("account-details", []);
  el("client-options").open = false;
  el("connect-title").textContent = "Connect Google Drive";
  el("destination-path").textContent = "Choose an empty folder.";
  document.querySelector<HTMLInputElement>('input[value="all"]')!.checked = true;
  document.querySelector<HTMLInputElement>('input[name="direction"]')!.checked = true;
  el("login").checked = true;
  setDirection(false);
}

const signIn = (chooseFile: boolean) =>
  action("Waiting for sign-in…", async () => {
    const requested = el("two-way").checked;
    el("two-way").closest("fieldset")!.disabled = true;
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
      el("two-way").closest("fieldset")!.disabled = false;
      cancel.onclick = null;
      if (!el("signin").hidden) el("connect").focus();
    }
  }, "message");
export function bindSetup() {
  el("two-way").closest("fieldset")!.onchange = explainAccess;
  el("choose-client").onclick = () => signIn(true);
  el("reconnect").onclick = () => show("signin");
  el("back-to-folders").onclick = () => show("setup");
  el("refresh-folders").onclick = () => action("Loading folders…", loadFolders);
  el("destination").onclick = () =>
    action("", async () => {
      const value = await call("Destination");
      if (value) setDestination(value);
    });
  el("up").onclick = () => {
    const parent = path(current).split("/").slice(0, -1).join("/");
    current = folders().find((folder) => folder.Path === parent)?.ID ?? tree!.RootID;
    renderFolders();
  };
  el("use-root").onclick = () => {
    root = current;
    needsRoot = false;
    selected = new Set(selectedFolders().map((folder) => folder.ID));
    renderFolders();
  };
  document.querySelectorAll<HTMLInputElement>('input[name="scope"]').forEach((input) => {
    input.onchange = renderFolders;
  });
  el("start").onclick = () => {
    details("review-details", [
      ["Sync direction", modeLabel(twoWay)],
      ["Drive root", label(root)],
      [
        "Folders",
        partial()
          ? effectiveSelection()
              .map((folder) => folder.Path)
              .join(", ")
          : "Entire root",
      ],
      ["Local destination", destination],
      ...(ui.view?.ReviewOnly || ui.view?.MacSync ? [] : [["Start at login", el("login").checked ? "On" : "Off"]]),
    ]);
    show("review");
    el("back").focus();
  };
  el("back").onclick = () => {
    show("setup");
    el("start").focus();
  };
  el("confirm").onclick = () =>
    action("Preparing sync… Keep Grove open during the initial two-way download.", async () => {
      try {
        await call("Start", {
          TwoWay: twoWay,
          RootID: root,
          Destination: destination,
          FolderIDs: partial() ? effectiveSelection().map((folder) => folder.ID) : null,
          AtLogin: !ui.view?.MacSync && el("login").checked,
        });
      } finally {
        await status();
      }
    }, "message");
  el("edit").onclick = () =>
    action("Loading folders…", async () => {
      const view = await call("Status");
      if (!view.Draft) return;
      setDirection(view.Draft.TwoWay);
      root = view.Draft.RootID;
      current = root;
      needsRoot = false;
      selected = new Set(view.Draft.FolderIDs ?? []);
      const scope = view.Draft.FolderIDs === null ? "all" : "selected";
      document.querySelector<HTMLInputElement>(`input[name="scope"][value="${scope}"]`)!.checked = true;
      destination = el("destination-path").textContent = view.Destination;
      el("login").checked = !!view.AtLogin;
      show("setup");
      await loadFolders();
    });
  el("retry").onclick = () =>
    action("Starting sync…", async () => {
      await call("Retry");
      await status();
    });
}
