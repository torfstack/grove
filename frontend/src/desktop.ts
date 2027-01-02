import { Call } from "/wails/runtime.js";

export interface Folder {
  ID: string;
  Path: string;
}
export interface Tree {
  RootID: string;
  Folders: Folder[] | null;
}
export interface Selection {
  All: boolean;
  Revision: string;
  Folders: Folder[] | null;
  Selected: string[] | null;
}
export interface Account {
  ConnectionKey: string;
  Email?: string;
  Destination?: string;
}
export interface Candidate {
  side: string;
  ordinal: number;
  size: number;
  modified_time?: string;
  selected?: boolean;
}
export interface Conflict {
  Detail: { path: string; id: string; candidates: Candidate[] };
  DrivePaths: string[] | null;
  Deletion: boolean;
  LocalAllowed: boolean;
  Pending: boolean;
}
export interface Activity {
  time: string;
  direction: string;
  outcome: string;
  reason?: string;
  path: string;
}
export interface TransferDirection {
  files: number;
  bytes: number;
  total: number;
  rate: number;
}
export interface Attempt {
  transfers?: { downloads: TransferDirection; uploads: TransferDirection };
  phase: string;
  outcome: string;
  reason?: string;
  updated_at: string;
  attempt_finished_at: string;
  next_attempt_at: string;
  remote_outcome?: string;
  manual?: boolean;
  pending?: { uploads: number; downloads: number };
  counts: { downloaded: number; uploaded: number; updated: number };
}
interface Start {
  TwoWay: boolean;
  RootID: string;
  Destination: string;
  FolderIDs: string[] | null;
  AtLogin: boolean;
}
interface Limits {
  UploadKiB: number;
  DownloadKiB: number;
}
export function displaySyncPath(path: string, direct = false) {
  return !direct && path.startsWith("Shared with me/") ? "My Drive/" + path : path;
}

export interface SkippedFile {
  direct?: boolean;
  path: string;
  reason: string;
}
export interface View {
  Shortcuts?: Shortcut[] | null;
  SkippedFiles: SkippedFile[] | null;
  Stage: string;
  Service: string;
  ConnectionKey: string;
  AccountNumber: number;
  OtherConfigured: boolean;
  Destination: string;
  HasGoogleClient: boolean;
  ReviewOnly?: boolean;
  MacSync?: boolean;
  ManualLoad?: boolean;
  SettingsUnavailable?: boolean;
  Limits?: Limits;
  TwoWay?: boolean;
  WatchLocal?: boolean;
  AtLogin?: boolean;
  ShowUnchanged: boolean;
  IntervalSeconds?: number;
  NeedsDownload: boolean;
  RecoveryPath: string;
  ConflictPaths: string[] | null;
  ResetKey: string;
  Draft?: Start;
  Paused: boolean;
  Queued: boolean;
  CanEdit: boolean;
  SignedIn: boolean;
  Message: string;
  Sync: {
    owner: string;
    profile_state: string;
    profile?: { population_complete: boolean; recovery_pending: boolean; conflict_count: number };
    last_recorded?: Attempt;
  };
}
interface Ignore {
  Rules: string;
  Revision: number;
  Paths: string[] | null;
}
export interface SharedItem {
  Key: string;
  Name: string;
  Owner: string;
  Reason: string;
  Folder: boolean;
  Editable: boolean;
  Downloadable: boolean;
  Choice?: Shortcut | null;
}
export interface SharedPreview {
  Destination: string;
  Count: number;
  Skipped: number;
  Bytes: number;
  Folder: boolean;
}
export interface Shortcut {
  Direct: boolean;
  Single: boolean;
  Primary: string;
  Retained: boolean;
  ConflictKey: string;
  ConflictPath: string;
  TwoWay: boolean;
  Ready: boolean;
  Key: string;
  Path: string;
  Enabled: boolean;
  Unavailable: boolean;
}

export interface Change {
  ShortcutKey?: string;
  SharedConflict?: string;
  SharedTrail?: string[];
  SharedPreview?: SharedPreview;
  KeepOffline?: boolean;
  Action:
    | "login-on"
    | "login-off"
    | "watch-on"
    | "watch-off"
    | "sync"
    | "pause"
    | "resume"
    | "interval"
    | "bandwidth"
    | "show-unchanged"
    | "hide-unchanged"
    | "two-way"
    | "download"
    | "keep-shared"
    | "shared-upload"
    | "shared-reviewed"
    | "shared-download"
    | "shortcut"
    | "folders"
    | "ignore"
    | "reauthorize"
    | "restore"
    | "resolve";
  Seconds?: number;
  SelectionRevision?: string;
  FolderIDs?: string[] | null;
  Limits?: Limits;
  Ignore?: Ignore;
  Resolution?: { ID: string; Side: string; Ordinal: number; Confirmed: true };
}

export interface Methods {
  Status: () => View;
  SignIn: (twoWay: boolean, chooseFile: boolean) => boolean;
  Browse: () => Tree;
  Destination: () => string;
  Start: (request: Start) => void;
  Retry: () => void;
  Account: () => Account;
  Disconnect: (account: Account | Record<string, never>, confirmed: true) => void;
  Reset: (account: Account, confirmed: true) => void;
  Change: (key: string, change: Change) => void;
  Ignore: (rules: string | null) => Ignore;
  Shortcuts: () => Shortcut[] | null;
  Folders: () => Selection;
  Activity: (key: string) => Activity[] | null;
  Conflicts: () => Conflict[];
  BrowseShared: (key: string, trail: string[]) => SharedItem[] | null;
  PreviewShared: (key: string, trail: string[]) => SharedPreview;
  OpenShared: (key: string, trail: string[]) => void;
  OpenSharedLocal: (key: string, choice: string) => void;
  OpenShortcut: (key: string, shortcut: string) => void;
  OpenFolder: (key: string) => void;
  OpenOtherAccount: () => void;
  ExportDiagnostics: () => string;
}

export function call<K extends keyof Methods>(method: K, ...args: Parameters<Methods[K]>) {
  return Call.ByName("main.Desktop." + method, ...args) as Promise<ReturnType<Methods[K]>> & { cancel(): void };
}
