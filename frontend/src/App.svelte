<script lang="ts">
  import { ui } from "./ui.svelte";
  import Header from "./Header.svelte";
  import SignIn from "./SignIn.svelte";
  import Setup from "./Setup.svelte";
  import SharedBrowser from "./SharedBrowser.svelte";
  import Home from "./Home.svelte";
  import Account from "./Account.svelte";
  import Activity from "./Activity.svelte";
  import Conflicts from "./Conflicts.svelte";
  import Settings from "./Settings.svelte";
</script>

<Header />
<main>
  <p id="progress" role="status">{ui.progressLocation === "message" ? ui.progress : ""}</p>
  <p id="error" role="alert">{ui.error}</p>
  <SignIn />
  <Setup />
  <Home />
  <section id="shared" hidden={ui.page !== "shared"}>
    {#if ui.page === "shared" && ui.view?.ConnectionKey}
      {#key ui.view.ConnectionKey}
        <SharedBrowser view={ui.view} />
      {/key}
    {/if}
  </section>
  <Account />
  <Activity />
  <Conflicts />
  <Settings />
</main>
