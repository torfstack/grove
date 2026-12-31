import { flushSync } from "svelte";
import { ui, type Page, type Rows } from "./ui.svelte";
import { el } from "./dom";
import { renderFolders } from "./setup";

export function show(page: Page) {
  if (ui.page === page) {
    flushSync();
    return;
  }
  ui.revision++;
  flushSync(() => {
    ui.page = page;
  });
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
