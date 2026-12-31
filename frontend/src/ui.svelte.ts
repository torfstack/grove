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
}
export const ui = new Companion();
