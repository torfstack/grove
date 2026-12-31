import "../../frontend/src/main";
import { ui } from "../../frontend/src/ui.svelte";
import { call } from "../../frontend/src/desktop";
import { fresh, setDestination } from "../../frontend/src/setup";
import { el } from "../../frontend/src/dom";

async function exercisePackage() {
  const wait = async (condition: () => boolean) => {
    while (ui.busy || !condition()) {
      if (el("error").textContent) throw new Error(el("error").textContent);
      await new Promise((resolve) => setTimeout(resolve, 300));
    }
  };
  const visible = (node?: HTMLElement) => !!node?.getClientRects().length && !node.matches(":disabled");
  const click = async (id: string) => {
    await wait(() => visible(el(id)));
    el(id).click();
  };
  await wait(() => fresh || visible(el("settings-open")));
  if (fresh) {
    document.querySelector<HTMLInputElement>('input[value="selected"]')!.click();
    await wait(() => !!document.querySelector('input[aria-label="Sync chosen"]'));
    document.querySelector<HTMLInputElement>('input[aria-label="Sync chosen"]')!.click();
    setDestination("/home/grovefixture/local");
    await click("start");
    await click("confirm");
    await click("settings-open");
    await click("settings-schedule");
    await wait(() => visible(el("seconds")));
    el("seconds").value = "5";
    await click("interval-save");
    await wait(() => !el("status").hidden || visible(el("section-back")));
    if (el("status").hidden) {
      await click("section-back");
      await click("settings-back");
    }
    await click("conflicts-open");
    const cloud = () =>
      [...el("conflict-list").querySelectorAll("button")].find((b) => b.textContent?.startsWith("Drive version"));
    await wait(() => visible(cloud()));
    cloud()!.click();
    await click("resolution-apply");
    await wait(() => !el("resolution-apply").onclick);
    if (el("error").textContent || (await call("Status")).Sync.profile?.conflict_count !== 0) {
      throw new Error("Conflict resolution did not complete");
    }
    await click("settings-open");
    await click("settings-schedule");
    await wait(() => visible(el("seconds")));
    el("seconds").value = "15";
    await click("interval-save");
  } else {
    await click("settings-open");
    await click("settings-schedule");
    if (el("seconds").value === "30") {
      if (ui.view?.Destination !== "/home/grovefixture/local") throw new Error("Unexpected reset fixture");
      await click("section-back");
      await click("account-open");
      await click("reset-open");
      await click("reset-apply");
      await wait(() => visible(el("connect")));
      document.title = "Grove reset complete";
      return;
    }
    await wait(() => visible(el("seconds")) && el("seconds").value === "15");
    el("seconds").value = "30";
    await click("interval-save");
  }
}
exercisePackage().catch((error) => (document.title = "Fixture failed " + error.message));
