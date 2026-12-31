import { Events, System } from "/wails/runtime.js";
import { el } from "./dom";
import { ui } from "./ui.svelte";

const themeKey = "grove.theme";
const darkScheme = window.matchMedia("(prefers-color-scheme: dark)");
let nativeDark = false;
let theme = "system";
function applyTheme() {
  const dark = theme === "dark" || (theme === "system" && (nativeDark || darkScheme.matches));
  document.documentElement.dataset.theme = dark ? "dark" : "light";
  document.querySelector<HTMLImageElement>(".brand img")!.src = dark ? "/pines-dark.svg" : "/pines.svg";
}

function loadTheme() {
  try {
    const saved = window.localStorage.getItem(themeKey);
    theme = saved === "light" || saved === "dark" ? saved : "system";
  } catch {
    theme = "system";
  }
  el(`theme-${theme}`).checked = true;
  applyTheme();
}

// Some WebKitGTK sessions expose the desktop preference only through the portal.
let themeRequest = 0;
async function refreshTheme() {
  const request = ++themeRequest;
  const dark = await System.IsDarkMode().catch(() => false);
  if (request !== themeRequest) return;
  nativeDark = dark;
  applyTheme();
}
export function bindTheme() {
  el("appearance").onchange = (event) => {
    theme = (event.target as HTMLInputElement).value;
    applyTheme();
    ui.clearSaved();
    try {
      window.localStorage.setItem(themeKey, theme);
      el("theme-notice").textContent = "";
      ui.confirmSave();
    } catch {
      el("theme-notice").textContent = "Couldn’t save the theme. It will apply until you close this window.";
    }
  };
  window.addEventListener("storage", (event) => {
    if (event.key === themeKey || event.key === null) loadTheme();
  });
  darkScheme.addEventListener("change", applyTheme);
  loadTheme();

  Events.On("grove-theme-changed", refreshTheme);
  refreshTheme();
}

export function resetTheme() {
  el("theme-system").checked = true;
  theme = "system";
  applyTheme();
  try {
    window.localStorage.removeItem(themeKey);
    return true;
  } catch {
    return false;
  }
}
