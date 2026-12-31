type Field =
  | "seconds"
  | "whole"
  | "show-unchanged"
  | "two-way"
  | "login"
  | `${"upload" | "download"}-${"rate" | "unlimited"}`
  | "watch-toggle"
  | "login-toggle"
  | `theme-${string}`;
type Button =
  | "reset-open"
  | "disconnect"
  | "switch"
  | "ignore-save"
  | "folders-review"
  | "now"
  | "start"
  | "up"
  | "use-root"
  | "choose-client"
  | "connect"
  | "back-to-folders";
type ElementFor<ID> = ID extends Button
  ? HTMLButtonElement
  : ID extends "reset-review"
    ? HTMLDialogElement
    : ID extends "client-options" | "sync-details"
      ? HTMLDetailsElement
      : ID extends "ignore-rules"
        ? HTMLTextAreaElement
        : ID extends "interval" | "outcome-filter" | "direction-filter"
          ? HTMLSelectElement
          : ID extends Field
            ? HTMLInputElement
            : HTMLElement;

export function el<ID extends string>(id: ID) {
  const node = document.getElementById(id);
  if (!node) throw new Error("Missing desktop control: " + id);
  return node as ElementFor<ID>;
}

export function controlElement(id: string) {
  const node = el(id);
  if (node instanceof HTMLButtonElement || node instanceof HTMLInputElement || node instanceof HTMLSelectElement)
    return node;
  throw new Error("Expected form control: " + id);
}
