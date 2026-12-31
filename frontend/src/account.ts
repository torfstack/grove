import { ui } from "./ui.svelte";
import { el } from "./dom";
import { call } from "./desktop";
import { action, details, show } from "./navigation";
import { status } from "./status";
import type { Account } from "./desktop";
import { observedPreferences, settingsAccess } from "./preferences";
import { updateSettingsAccess } from "./settings";
import { resetTheme } from "./theme";
import { resetSetup } from "./setup";

export function disconnect(account: Account | Record<string, never>, switching: boolean) {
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
  }, "message");
}

export function resetGrove(account: Account) {
  return action("Resetting Grove…", async () => {
    try {
      await call("Reset", account, true);
    } catch (error) {
      await status();
      throw error;
    }
    resetSetup();
    const saved = resetTheme();
    await status();
    if (!saved) ui.error = "Grove reset, but the saved theme couldn’t be cleared.";
  }, "message");
}

function reviewReset(account: Account) {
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
  el("reset-cancel").focus({ preventScroll: true });
  el("reset-body").scrollTop = 0;
}

const reauthorize = (key: string) =>
  action("Waiting for Google sign-in…", async () => {
    el("account-confirm").hidden = true;
    el("reauthorize-result").textContent = "";
    const request = call("Change", key, { Action: "reauthorize" });
    const cancel = el("cancel-reauthorize");
    let cancelled = false;
    cancel.hidden = false;
    cancel.onclick = () => {
      cancelled = true;
      request.cancel();
    };
    try {
      await request;
      el("reauthorize-result").textContent =
        "Google access restored. Use Sync now or wait for the next scheduled sync.";
    } catch (error) {
      if (!cancelled) throw error;
    } finally {
      cancel.onclick = null;
      cancel.hidden = true;
    }
  }, "message");
export function bindAccount() {
  el("other-account").onclick = () => action("Opening account…", () => call("OpenOtherAccount"));
  el("finish-disconnect").onclick = () => disconnect({}, false);
  el("check-account").onclick = () => openAccount(false);
}

export function openAccount(fromSettings: boolean) {
  return action("Checking Google account…", async () => {
    const account = await call("Account");
    const view = observedPreferences(await call("Status"), ui.view);
    if (
      ui.view?.ConnectionKey !== view.ConnectionKey ||
      account.ConnectionKey !== view.ConnectionKey ||
      !settingsAccess(view).inspect
    ) {
      await status();
      return;
    }
    ui.view = view;
    ui.accountFromSettings = fromSettings;
    el("reauthorize").onclick = () => reauthorize(view.ConnectionKey);
    if (fromSettings) ui.section = "account";
    updateSettingsAccess(view);
    details("account-details", [
      [
        "Connected account",
        account.Email || "Google account unavailable. Verify the local folder before disconnecting.",
      ],
      ["Local destination", account.Destination],
    ]);
    el("reauthorize-result").textContent = "";
    show("account");
    const confirm = el("account-confirm");
    confirm.hidden = true;
    const ask = (switching: boolean) => {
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
  }, "account");
}
