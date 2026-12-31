import type { Activity, Candidate, Conflict, Folder, View } from "./desktop";
import type { homeStatus } from "./companion";

export type Page =
  | "signin"
  | "setup"
  | "review"
  | "status"
  | "activity"
  | "settings"
  | "account"
  | "conflicts"
  | "confirm-resolution";
export type Rows = (string | number | undefined)[][];
export interface FolderRow extends Folder {
  selectable: boolean;
  checked: boolean;
  disabled: boolean;
}
export interface Review {
  conflicts: Conflict[];
  ready: boolean;
  choose: (review: Conflict, candidate: Candidate, label: string, button: HTMLButtonElement) => void;
}

class Companion {
  page = $state<Page>();
  section = $state("");
  accountFromSettings = $state(false);
  view = $state.raw<View>();
  home = $state.raw<ReturnType<typeof homeStatus>>();
  message = $state("");
  progress = $state("");
  progressLocation = $state<"header" | "account" | "message">("header");
  checkingAccount = $derived(this.progressLocation === "account" && !!this.progress);
  saved = $state(false);
  private savedTimer?: number;

  error = $state("");
  saving = $state(false);
  showSaving = $state(false);
  details = $state<Record<string, Rows>>({});
  review = $state.raw<Review>();
  choices = $state.raw<Array<Folder & { checked: boolean }>>([]);
  ignorePaths = $state.raw<string[]>([]);
  folders = $state.raw<FolderRow[]>([]);
  browsed = $state(false);
  recent = $state.raw<Activity[]>([]);
  now = $state(0);
  recentInfo = $state("");
  connection = $state("");
  history = $state.raw<Activity[]>([]);
  activityInfo = $state("");
  busy = false;
  revision = 0;

  clearSaved() {
    window.clearTimeout(this.savedTimer);
    this.saved = false;
  }

  confirmSave() {
    this.clearSaved();
    this.saved = true;
    this.savedTimer = window.setTimeout(() => this.saved = false, 1600);
  }
}
export const ui = new Companion();
