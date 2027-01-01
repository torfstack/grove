import { flushSync } from "svelte";
import { ui, type Page, type Rows } from "./ui.svelte";
import { el } from "./dom";
import { renderFolders } from "./setup";

let entry: Animation | undefined;

function animateEntry(page: Page, forward: boolean) {
  entry?.cancel();
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  entry = el(page).animate([
    { opacity: 0, transform: forward ? "translateX(22px)" : "translateX(-22px)" },
    { opacity: 1, transform: "none" },
  ], { duration: 270, easing: "cubic-bezier(.2,.8,.2,1)" });
}

export function show(page: Page) {
  const previous = ui.page;
  if (ui.page === page) {
    flushSync();
    if (page === "settings") animateEntry(page, !!ui.section);
    return;
  }
  ui.revision++;
  flushSync(() => {
    ui.page = page;
  });
  if (previous && (page === "shared" || page === "account" || page === "settings" || page === "status")) {
    animateEntry(page, page === "shared" || page === "account" || (page === "settings" && previous === "status"));
  }
  window.scrollTo(0, 0);
  el(page).querySelector("h1")?.focus({ preventScroll: true });
}

export function details(id: string, rows: Rows) {
  ui.details[id] = rows;
}

export async function action(
  progress: string,
  operation: () => Promise<unknown>,
  location: typeof ui.progressLocation = "header",
) {
  if (ui.busy) return;
  ui.busy = true;
  ui.revision++;
  ui.error = "";
  ui.clearSaved();
  ui.progressLocation = location;
  ui.progress = progress;
  try {
    await operation();
  } catch (error) {
    ui.error = error instanceof Error ? error.message : String(error);
  } finally {
    ui.busy = false;
    ui.progress = "";
    renderFolders();
  }
}
