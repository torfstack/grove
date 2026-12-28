
async function exercisePackage() {
  const wait = async condition => {
    while (busy || !condition()) {
      if (el("error").textContent) throw new Error(el("error").textContent);
      await new Promise(resolve => setTimeout(resolve, 300));
    }
  };
  const visible = node => node && node.getClientRects().length && !node.disabled;
  const click = async id => {
    await wait(() => visible(el(id)));
    el(id).click();
  };
  await wait(() => fresh || visible(el("settings-open")));
  if (fresh) {
    document.querySelector('input[value="selected"]').click();
    document.querySelector('input[aria-label="Sync chosen"]').click();
    destination = el("destination-path").textContent = "/home/grovefixture/local";
    renderFolders();
    await click("start");
    await click("confirm");
    await click("settings-open");
    await wait(() => visible(el("seconds")));
    el("seconds").value = "5";
    await click("interval-save");
    await click("status-open");
    await click("conflicts-open");
    const cloud = () => [...el("conflict-list").querySelectorAll("button")].find(b => b.textContent.startsWith("Drive version"));
    await wait(() => visible(cloud()));
    cloud().click();
    await click("resolution-apply");
  } else {
    await click("settings-open");
    await wait(() => visible(el("seconds")) && el("seconds").value === "5");
    el("seconds").value = "30";
    await click("interval-save");
  }
}
exercisePackage().catch(error => document.title = "Fixture failed " + error.message);
