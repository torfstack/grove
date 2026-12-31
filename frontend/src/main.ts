import { flushSync, mount } from "svelte";
import App from "./App.svelte";
import { bindTheme } from "./theme";
import { bindSetup } from "./setup";
import { bindSettings } from "./settings";
import { bindAccount } from "./account";
import { bindActivity } from "./activity";
import { bindConflicts } from "./conflicts";
import { startPolling } from "./status";

export { homeStatus, visibleActivity } from "./companion";

flushSync(() => mount(App, { target: document.body }));
bindTheme();
bindSetup();
bindSettings();
bindAccount();
bindActivity();
bindConflicts();
startPolling();
