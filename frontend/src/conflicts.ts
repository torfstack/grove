import { ui } from "./ui.svelte";
import { el } from "./dom";
import { call } from "./desktop";
import { action, details, show } from "./navigation";
import { status } from "./status";
import type { Conflict, Candidate } from "./desktop";

export function bindConflicts() {
  el("conflicts-back").onclick = () => action("", status);
  el("conflicts-open").onclick = () =>
    action("Reading conflicts…", async () => {
      const view = await call("Status");
      if (!view.ConnectionKey || ui.view?.ConnectionKey !== view.ConnectionKey) return status();
      const reviews = await call("Conflicts");
      if ((await call("Status")).ConnectionKey !== view.ConnectionKey) return status();
      const profile = view.Sync.profile;
      const ready =
        view.TwoWay &&
        !view.Paused &&
        view.Service === "active" &&
        view.Sync.owner === "active" &&
        profile?.population_complete &&
        !profile.recovery_pending;
      el("conflicts-help").textContent = !reviews.length
        ? "No conflicts remain."
        : ready
          ? "Choose a version to review its effect before confirming."
          : "Review only. Resume two-way sync and finish any pending recovery before choosing a version.";
      ui.review = {
        conflicts: reviews,
        ready: !!ready,
        choose: (review, candidate, label, button) =>
          confirmResolution(view.ConnectionKey, review, candidate, label, button),
      };
      show("conflicts");
      el("conflicts-back").focus();
    });
}

function confirmResolution(
  key: string,
  review: Conflict,
  candidate: Candidate,
  label: string,
  choice: HTMLButtonElement,
) {
  const local = candidate.side === "local";
  const rows = [
    ["Path", review.Detail.path],
    ["Keep", label],
  ];
  for (const path of review.DrivePaths ?? []) rows.push(["Affected Drive item", path]);
  details("resolution-details", rows);
  el("resolution-effect").textContent = review.Deletion
    ? local
      ? "Move the listed Drive item and all its contents to Trash."
      : "Download the Drive version and restore the deleted items locally."
    : local
      ? "Replace the Drive file with your local version."
      : "Replace your local file with this Drive version. Choosing an older version can also overwrite the current Drive file.";
  el("resolution-cancel").onclick = () => {
    if (ui.busy) return;
    show("conflicts");
    choice.focus();
  };
  el("resolution-apply").onclick = () =>
    action("Checking versions and syncing…", async () => {
      try {
        await call("Change", key, {
          Action: "resolve",
          Resolution: {
            ID: review.Detail.id,
            Side: candidate.side,
            Ordinal: candidate.ordinal,
            Confirmed: true,
          },
        });
      } finally {
        el("resolution-apply").onclick = null;
        show("status");
        await status();
      }
    });
  show("confirm-resolution");
  el("resolution-cancel").focus();
}
