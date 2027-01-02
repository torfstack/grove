(async () => {
  const { Events } = await import("/wails/runtime.js");
  const visible = id => document.getElementById(id)?.getClientRects().length;
  async function waitFor(id, text = "") {
    while (!visible(id) || !document.getElementById(id).textContent.includes(text)) {
      await new Promise(resolve => setTimeout(resolve, 50));
    }
  }
  async function click(id) {
    await waitFor(id);
    document.getElementById(id).click();
  }
  await waitFor("recent-list", "Coast.jpg");
  await click("recent-view-all");
  await waitFor("activity-list", "Proposal.pdf");
  await click("status-open");
  await click("settings-open");
  await waitFor("settings-title", "Settings");
  await click("settings-back");
  await waitFor("recent-list", "Coast.jpg");
  await Events.Emit("preview-passed");
})();
