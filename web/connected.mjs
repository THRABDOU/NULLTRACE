// Invoked by TestConnectedDashboard with a temporary loopback server and token.
import assert from "node:assert/strict";
import { mkdir, readFile, writeFile } from "node:fs/promises";
import { text } from "node:stream/consumers";
import { chromium } from "playwright-core";

const [url, site, source] = process.argv.slice(2);
assert.match(site, /^[a-f0-9-]{36}$/);
assert.match(url, /^http:\/\/127\.0\.0\.1:[0-9]+$/);
const output = new URL("../.cache/connected-" + site + "/", import.meta.url);
const [token, code] = (await text(process.stdin)).split("\n");
const browser = await chromium.launch({
  executablePath: process.env.CHROME_PATH,
  headless: true,
});
try {
  const context = await browser.newContext();
  const page = await context.newPage();
  page.setDefaultTimeout(12000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const button = (name) => page.getByRole("button", { name, exact: true });
  const download = async (label, extension) => {
    const event = page.waitForEvent("download");
    await button(label).click();
    const file = await event;
    assert(file.suggestedFilename().endsWith(extension));
    const result = await readFile(await file.path(), "utf8");
    assert(
      !result.includes(token) &&
        !result.includes(code) &&
        !result.includes(session),
    );
    if (extension === ".html") assert(!/<script|<input|Bearer /i.test(result));
    return result;
  };
  await page.goto(url + "/launch#" + code);
  await page.getByLabel("Site", { exact: true }).waitFor();
  assert.equal(page.url(), url + "/");
  const session = await page.evaluate(() =>
    sessionStorage.getItem("nulltrace.browser"),
  );
  assert(session && session !== token && session !== code);
  await page.reload();
  await page.getByLabel("Site", { exact: true }).waitFor();
  const other = await page.context().newPage();
  await other.goto(url);
  await other.getByLabel("API token").waitFor();
  await other.goto(url + "/launch#" + code);
  await other.getByRole("alert").waitFor();
  await other.getByText("Explore synthetic demo →").click();
  await other.getByText("Allowed VLAN mismatch").first().waitFor();
  await other.close();
  await page.getByLabel("Site", { exact: true }).selectOption(site);
  await button("Snapshots").click();
  await page
    .locator("select")
    .filter({ hasText: "sw-b · 2 captures" })
    .selectOption({ label: "sw-b · 2 captures" });
  const response = page.waitForResponse((r) =>
    r.url().endsWith("/snapshots/compare"),
  );
  await button("Compare").click();
  const diff = await (await response).json();
  assert.equal(diff.comparable, true);
  assert.equal(
    Date.parse(diff.to.observed_at) - Date.parse(diff.from.observed_at),
    3600000,
  );
  assert.deepEqual(
    diff.changes.map((c) => c.removed_vlans),
    [[30]],
  );
  await page.getByText("− VLAN 30", { exact: true }).waitFor();
  const comparison = await download("Download comparison", ".html");
  for (const expected of [diff.from.id, diff.to.id, "30"])
    assert(comparison.includes(expected));
  await button("Findings").click();
  await page.getByRole("button", { name: /Allowed VLAN sets differ/ }).click();
  await button("Jump to evidence ↓").click();
  await page.keyboard.press("Escape");
  await button("Export report").click();
  const html = await download("Download", ".html");
  for (const expected of [source, "VLAN-001", "show interfaces trunk"])
    assert(html.includes(expected), expected);
  await page
    .locator("select")
    .filter({ hasText: "Original audit" })
    .selectOption("json");
  const raw = await download("Download", ".json");
  const audit = JSON.parse(raw);
  assert.equal(audit.id, source);
  assert.equal(audit.site_id, site);
  assert.equal(audit.report.assessment, "FAIL");
  assert.equal(audit.report.source_kind, "synthetic_fixture");
  await page.keyboard.press("Escape");
  await button("Run audit").click();
  await page.locator("select[name=job]").selectOption(source);
  const nextReport = page.waitForResponse(
    (r) =>
      r.url().includes("/jobs/") &&
      r.url().includes("/report?") &&
      !r.url().includes(source),
  );
  const queued = page.waitForResponse((r) => r.url().endsWith("/audit"));
  await button("Run stored audit").click();
  const { job_id } = await (await queued).json();
  assert(job_id && job_id !== source);
  const report = await (await nextReport).json();
  assert.equal(report.id, job_id);
  assert.equal(report.report.assessment, "FAIL");
  await button("GNS3").click();
  const nodes = ["sw-a", "sw-b"].map((name) => ({
    node_id: name,
    name,
    node_type: "qemu",
  }));
  const endpoints = nodes.map(({ node_id }) => ({
    node_id,
    adapter_number: 0,
    port_number: 1,
    label: { text: "Gi1/0/1" },
  }));
  await page.getByLabel("GNS3 project file").setInputFiles({
    name: "pair.gns3",
    mimeType: "application/json",
    buffer: Buffer.from(
      JSON.stringify({
        name: "Synthetic pair",
        topology: { nodes, links: [{ link_id: "wire", nodes: endpoints }] },
      }),
    ),
  });
  await page.getByLabel("Evidence site").selectOption(site);
  await page.getByLabel("Saved job").selectOption(source);
  await page.getByText(/Allowed VLAN sets differ/).waitFor();
  const review = await download("Save review", ".html");
  for (const expected of [source, "VLAN-001", "Synthetic pair", "Gi1/0/1"])
    assert(review.includes(expected), expected);
  if (process.env.SHOTS === "1") {
    await mkdir(output, { recursive: true, mode: 0o700 });
    for (const [name, content] of Object.entries({
      "comparison.html": comparison,
      "audit.html": html,
      "audit.json": raw,
    })) {
      await writeFile(new URL(name, output), content, {
        flag: "wx",
        mode: 0o600,
      });
    }
  }
  await page.getByText("Disconnect", { exact: true }).click();
  await button("Sign out").waitFor();
  assert.equal(await page.getByLabel("API token").count(), 0);
  assert.equal(
    await page.evaluate(() => sessionStorage.getItem("nulltrace.browser")),
    null,
  );
  await page.reload();
  await button("Connect").click();
  await page.getByLabel("Site", { exact: true }).waitFor();
  const fresh = await page.evaluate(() =>
    sessionStorage.getItem("nulltrace.browser"),
  );
  assert(fresh && fresh !== session);
  await page.getByText("Disconnect", { exact: true }).click();
  await button("Connect").click();
  await page.getByLabel("Site", { exact: true }).waitFor();
  await page.getByText("Disconnect", { exact: true }).click();
  const ended = page.waitForResponse(
    (r) => r.url() === url + "/api/v1/session/end",
  );
  await button("Sign out").click();
  assert.equal((await ended).status(), 200);
  await page.getByLabel("API token").waitFor();
  assert.equal(
    await page.evaluate(() => sessionStorage.getItem("nulltrace.reconnect")),
    null,
  );
  // Simulate an offline sign-out without leaving a real pending credential.
  await page.evaluate(() =>
    sessionStorage.setItem("nulltrace.reconnect", "a".repeat(64)),
  );
  await page.reload();
  await page.route("**/api/v1/session/end", (route) => route.abort(), {
    times: 1,
  });
  await button("Sign out").click();
  await page.getByText(/could not confirm sign-out/).waitFor();
  assert.equal(await page.getByRole("button", { name: "Sign out" }).count(), 0);
  await page.getByLabel("API token").waitFor();
  assert.equal(
    await page.evaluate(() => sessionStorage.getItem("nulltrace.reconnect")),
    null,
  );
  await page.getByLabel("API token").fill(token);
  await button("Connect").click();
  await page.getByLabel("Site", { exact: true }).waitFor();
  await page.getByText("Disconnect", { exact: true }).click();
  await button("Sign out").waitFor();
  await button("Connect").click();
  await page.getByLabel("Site", { exact: true }).waitFor();
  assert.deepEqual(errors, []);
} finally {
  await browser.close();
}
