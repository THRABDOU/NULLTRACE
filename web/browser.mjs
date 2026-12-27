import { chromium } from "playwright-core";
import { preview } from "vite";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
const server = await preview({
  preview: { host: "127.0.0.1", port: 0, open: false },
});
const url = "http://127.0.0.1:" + server.httpServer.address().port;
let browser;
try {
  browser = await chromium.launch({
    executablePath: process.env.CHROME_PATH,
    headless: true,
    args: ["--disable-background-networking"],
  });
  const page = await browser.newPage({
    viewport: { width: 1440, height: 980 },
  });
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const button = (name) => page.getByRole("button", { name, exact: true });
  const see = (text) => page.getByText(text, { exact: true }).first().waitFor();
  await page.goto(url + "/?demo=1");
  await see("Allowed VLAN mismatch");
  assert.equal(await page.title(), "NULLTRACE — Network Diagnostic Engine");
  await see("Trace the unseen.");
  await page.evaluate(() => document.fonts.ready);
  const counters = page.locator("strong[data-digits]");
  async function checkCounters(expected) {
    assert.deepEqual(await counters.allTextContents(), expected);
    assert(
      await counters.evaluateAll(async (nodes) => {
        const loaded = await document.fonts.load(
          '600 44px "Oxanium"',
          "0123456789",
        );
        return (
          loaded.length > 0 &&
          nodes.every((node) => {
            const style = getComputedStyle(node);
            return (
              style.fontFamily.startsWith("Oxanium") &&
              style.fontWeight === "600" &&
              style.fontVariantNumeric.includes("tabular-nums") &&
              node.scrollWidth <= node.clientWidth + 1
            );
          })
        );
      }),
    );
  }
  await checkCounters(["7", "6", "2", "1"]);
  const widths = await counters.evaluateAll((nodes) =>
    nodes.map((n) => n.getBoundingClientRect().width),
  );
  assert.equal(new Set(widths).size, 1);
  await counters.evaluateAll((nodes) =>
    Promise.all(nodes.flatMap((n) => n.getAnimations().map((a) => a.finished))),
  );
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/overview.png" });
  await button("Pause ASCII animation").press("Enter");
  await button("Play ASCII animation").waitFor();
  const screen = page.locator("canvas");
  const pixels = () => screen.evaluate((el) => el.toDataURL());
  // Clear residual light from the moving frame before comparing static forms.
  await button("Previous ASCII form").click();
  await button("Next ASCII form").click();
  const still = await pixels();
  await screen.hover();
  assert((await pixels()) === still, "paused artwork changed");
  for (const [i, form] of ["Trefoil", "Wave field", "Gyroscope"].entries()) {
    await button("Next ASCII form").press("Enter");
    await see("0" + (((i + 1) % 3) + 1) + " / " + form);
    if (process.env.SHOTS)
      await screen.screenshot({ path: "../.cache/form" + i + ".png" });
    assert.equal((await pixels()) === still, i === 2, form);
  }
  await button("Play ASCII animation").press("Enter");
  await page.waitForFunction(
    (previous) => document.querySelector("canvas").toDataURL() !== previous,
    still,
  );
  // The empty corner isolates the pointer trail from the central gyroscope.
  const cornerMatches = (lit) => {
    const ctx = document.querySelector("canvas").getContext("2d");
    // Check visible glyphs by alpha, ignoring transparent RGB noise.
    return (
      ctx
        .getImageData(72, 16, 48, 48)
        .data.some((v, i) => i % 4 === 3 && v > 100) === lit
    );
  };
  await page.waitForFunction(cornerMatches, false);
  await screen.hover({ position: { x: 48, y: 20 } });
  await page.waitForFunction(cornerMatches, true);
  await page.mouse.move(1, 1);
  await page.waitForFunction(cornerMatches, false);
  await button("Next ASCII form").click();
  await see("02 / Trefoil");
  await button("Previous ASCII form").click();
  await button("Pause ASCII animation").click();
  for (const width of [320, 390, 680, 768, 961, 1180, 1440]) {
    await page.setViewportSize({ width, height: 980 });
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      "overflow at " + width,
    );
  }
  await button("Inspect CORE-01").focus();
  assert.equal(await page.locator('g[data-lit="true"]').count(), 2);

  await page
    .getByRole("button", { name: /Allowed VLAN mismatch/ })
    .press("Enter");
  await see("Finding evidence");
  await see("Only here · 20, 30");
  await see("DIST-01 Gi0/2 allows VLANs 20, 30. SW-01 Gi0/1 omits them.");
  await see("What to check next");
  await see("SW-01 · Trunk state and VLAN fields");
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/finding.png" });
  await button("Jump to evidence ↓").press("Enter");
  const output = page.getByRole("region", {
    name: "DIST-01 show cdp neighbors output",
  });
  const line = await output.locator("mark").innerText();
  assert.match(line, /^3\s*SW-01\s+Gi0\/2\s+Gi0\/1/);
  if (process.env.SHOTS) await page.screenshot({ path: "../.cache/lines.png" });
  await see("Gi0/2 reported SW-01 Gi0/1 as its neighbor.");
  await see("Gi0/2 · trunk · Native VLAN 1 · Allowed VLANs 10, 20, 30");
  await page.keyboard.press("Escape");
  await button("Inspect CORE-01").press("Enter");
  await page.getByRole("dialog").waitFor();
  await page.keyboard.press("Escape");
  await button("Browse labs").click();
  await see("Training labs");
  if (process.env.SHOTS) await page.screenshot({ path: "../.cache/labs.png" });
  await page.getByRole("button", { name: /Untagged traffic/ }).click();
  await button("Inspect command output").click();
  await page
    .getByRole("region", { name: "sw-b show interfaces trunk output" })
    .waitFor();
  await page.keyboard.press("Escape");
  assert.equal(
    await page.getByText(/LAB CHALLENGE|Reveal answer|^Hint$/).count(),
    0,
  );
  await button("Export report").click();
  assert.equal(await page.getByText(/100% loss/).count(), 0);
  await page.keyboard.press("Escape");
  await page.getByLabel("Site", { exact: true }).selectOption("arcade");
  await button("Start guided tour").press("Enter");
  await see("Read the audit first");
  await button("Next · Inventory").click();
  await button("Back").click();
  for (const view of ["Inventory", "Topology", "Findings"])
    await button("Next · " + view).click();
  await page.getByText(/SW-01 Gi0\/1 lists only/).waitFor();
  await page.getByRole("button", { name: /Native VLAN mismatch/ }).click();
  await see(
    "CORE-01 Gi0/3 uses native VLAN 10. DIST-02 Gi0/1 uses native VLAN 1.",
  );
  await page.keyboard.press("Escape");
  await page
    .getByRole("button", { name: /One-sided neighbor evidence/ })
    .click();
  await page.getByText(/neighbor table ended/).waitFor();
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: /Documented VLAN exception/ }).click();
  await see("Approved exception · Lab isolation");
  await page.keyboard.press("Escape");
  await button("Next · Snapshots").click();
  await button("Next · Jobs").click();
  await button("Finish tour").click();
  await button("Start guided tour").waitFor();
  async function download(label) {
    const event = page.waitForEvent("download");
    await button(label).click();
    const result = await event;
    assert.match(result.suggestedFilename(), /\.html$/);
    const html = await readFile(await result.path(), "utf8");
    assert(!/<script|<button|<input|<form|Bearer /i.test(html));
    return html;
  }
  async function previewTeam(source) {
    await button("Team View").click();
    const dialog = page.getByRole("dialog", { name: "Team View" });
    await dialog.getByText("Local preview · Sharing off").waitFor();
    assert(await dialog.evaluate((el) => el.scrollWidth <= el.clientWidth));
    const html = await download("Save redacted HTML");
    assert(html.includes(source));
    assert.match(html, /Node 01/);
    assert.match(html, /Native VLAN/);
    assert(
      !/CORE-|DIST-|SW-0|Arcade|Gi0|192\.0\.2|Lab isolation|show interfaces|observation_id|<svg/i.test(
        html,
      ),
    );
    await page.keyboard.press("Escape");
    await dialog.waitFor({ state: "hidden" });
  }
  await button("Overview").click();
  await previewTeam("Audit topology");
  await button("Export report").click();
  await page
    .getByText(/5 unanswered/)
    .first()
    .waitFor();
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/report-preview.png" });
  const audit = await download("Download");
  for (const expected of [
    "Synthetic example",
    "192.0.2.21",
    "100% loss",
    "DIST-01",
    "show interfaces trunk",
    "What to check next",
  ])
    assert(audit.includes(expected), expected);
  await page.keyboard.press("Escape");
  await button("Snapshots").click();
  await button("Compare").click();
  await see("Gi0/2");
  await checkCounters(["2", "2", "0", "0"]);
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/snapshots.png", fullPage: true });
  const delta = await download("Download comparison");
  for (const expected of [
    "1 of 3 interfaces changed",
    "10, 20, 30",
    "capture-1",
    "capture-0",
    "Operational significance",
    "SW-01 Gi0/1",
    "omits newly added VLAN IDs 20, 30",
  ])
    assert(delta.includes(expected), expected);
  const offline = await browser.newContext({ offline: true });
  const print = await offline.newPage();
  await print.emulateMedia({ media: "print" });
  for (const [html, text] of [
    [audit, "What to check next"],
    [delta, "Operational significance"],
  ]) {
    await print.setContent(html);
    await print
      .getByText(text, { exact: false })
      .first()
      .waitFor({ timeout: 5000 });
    assert.equal(await print.locator("details:not([open])").count(), 0);
    const pdf = await print.pdf({ format: "A4" });
    assert.equal(pdf.subarray(0, 5).toString(), "%PDF-");
  }
  await offline.close();
  await page.emulateMedia({ reducedMotion: "reduce" });
  await button("Overview").click();
  await button("Play ASCII animation").waitFor();
  await checkCounters(["7", "6", "2", "1"]);
  assert(
    await counters.evaluateAll((nodes) =>
      nodes.every(
        (n) =>
          getComputedStyle(n).animationName === "none" &&
          getComputedStyle(n, "::after").animationName === "none",
      ),
    ),
  );
  await page.setViewportSize({ width: 390, height: 844 });
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/phone.png", fullPage: true });
  await button("Start guided tour").click();
  await page.getByRole("button", { name: /Allowed VLAN mismatch/ }).click();
  assert(
    await page
      .getByRole("dialog")
      .evaluate((el) => el.scrollWidth <= el.clientWidth),
  );
  if (process.env.SHOTS)
    await page.screenshot({ path: "../.cache/mobile-detail.png" });
  await page.keyboard.press("Escape");
  await button("End tour").click();
  for (const id of [
    "matching",
    "mismatch",
    "native-mismatch",
    "equivalent",
    "exception",
    "one-sided",
    "conflict",
    "unknown-link",
    "missing-neighbors",
    "incomplete",
    "unsupported",
  ]) {
    await page.getByLabel("Site", { exact: true }).selectOption(id);
    await button("Inspect command output").click();
    await see("Command output");
    assert(
      await page
        .getByRole("dialog")
        .evaluate((el) => el.scrollWidth <= el.clientWidth),
      id,
    );
    await page.keyboard.press("Escape");
    await button("Export report").waitFor();
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      id,
    );
  }
  await page.getByLabel("Site", { exact: true }).selectOption("arcade");
  await see("Allowed VLAN mismatch");
  for (const name of [
    "Overview",
    "Topology",
    "Findings",
    "Inventory",
    "Jobs",
    "Snapshots",
  ]) {
    await button(name).click();
    assert(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
      name,
    );
  }
  await button("Compare").click();
  await see("Gi0/2");
  assert(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
    "Mobile diff",
  );
  if (process.env.SHOTS)
    await page.screenshot({
      path: "../.cache/mobile-diff.png",
      fullPage: true,
    });
  await page.getByLabel("Site", { exact: true }).selectOption("empty");
  await see("Two captures are needed. Available snapshots · 0");
  await button("Inventory").click();
  await page.getByText(/This synthetic site has no devices/).waitFor();
  await button("GNS3").click();
  await button("Compare Arcade Lab").click();
  await page.getByText(/5 observed cables/).waitFor();
  await previewTeam("GNS3 wiring");
  await button("Inspect DIST-01").press("Enter");
  assert.equal(
    await page
      .getByRole("combobox", { name: "Node", exact: true })
      .inputValue(),
    "DIST-01",
  );
  assert.match(await download("Save review"), /Native VLAN mismatch/);
  await page.getByLabel("Demo project").selectOption("pair");
  await page.getByLabel("Synthetic audit").selectOption("mismatch");
  await page.getByText(/Allowed VLAN sets differ/).waitFor();
  assert(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
    "Mobile GNS3",
  );
  const topology = {
    nodes: [
      {
        node_id: "n",
        name: "Router",
        node_type: "qemu",
        status: "started",
        properties: { image: "private" },
      },
    ],
    links: [],
  };
  const upload = async (data) =>
    page.getByLabel("GNS3 project file").setInputFiles({
      name: "lab.gns3",
      mimeType: "application/json",
      buffer: Buffer.from(JSON.stringify(data)),
    });
  await upload({ name: "Imported lab", topology });
  await see("Runtime unknown");
  await button("Team View").click();
  const wiringOnly = await download("Save redacted HTML");
  assert(
    wiringOnly.includes("Planned cables") &&
      wiringOnly.includes("No audit is attached"),
  );
  assert(!/Imported lab|Router|private|Confirmed/.test(wiringOnly));
  await page.keyboard.press("Escape");
  await upload({});
  await page.getByRole("alert").waitFor();
  await see("Imported lab");
  await page.getByLabel("Recent wiring").selectOption("0");
  await page.getByRole("heading", { name: "Two-switch lab" }).waitFor();
  await button("Enlarge").click();
  await button("Fit map").click();
  await button("Clear history").click();
  for (const [key, size, count] of [
    ["vlan", 7, 5],
    ["router", 7, 6],
    ["lan", 3, 2],
    ["ospf", 7, 7],
  ]) {
    await page.getByLabel("Demo project").selectOption(key);
    await see("GNS3 example · " + size + " nodes · " + count + " cables");
    assert.equal(
      await page.getByRole("button", { name: /^Inspect / }).count(),
      size,
    );
    assert.equal(
      await page.getByText("Planned", { exact: true }).count(),
      count,
    );
  }
  let reads = 0;
  const projectID = "aaaaaaaa-1234-4567-89ab-0123456789ab";
  let release;
  const pending = new Promise((resolve) => {
    release = resolve;
  });
  const snapshots = ["last", "tie", "early"].map((id, i) => ({
    id,
    device_id: "switch",
    observed_at: i === 2 ? "2026-01-01T00:00:00Z" : "2026-01-02T00:00:00Z",
    source_kind: "synthetic_fixture",
    complete: i !== 2,
    schema: "trunks-v2",
    parser_version: "1",
    interfaces: null,
  }));
  const devices = [];
  let emptySite = true;
  let state = "canceled",
    cancelCount = 0;
  let attempts = 0,
    missing = true;
  await page.route("**/api/v1/**", async (route) => {
    const req = route.request();
    assert.equal(req.headers().authorization, "Bearer " + "a".repeat(64));
    const path = new URL(req.url()).pathname.slice(8);
    if (path === "gns3/projects")
      return route.fulfill({
        json: [{ name: "Open lab", project_id: projectID, status: "opened" }],
      });
    if (path === "gns3/projects/" + projectID)
      return route.fulfill({
        json: {
          nodes: [
            { ...topology.nodes[0], status: reads++ ? "stopped" : "started" },
          ],
          links: [],
        },
      });
    if (path === "sites") {
      await pending;
      if (!attempts++)
        return route.fulfill({ status: 403, json: { error: "private" } });
      if (req.method() === "POST") {
        assert.deepEqual(req.postDataJSON(), {
          name: "Test site",
          scopes: ["192.0.2.0/24"],
        });
        return route.fulfill({
          status: 201,
          json: { id: "s", name: "Test site" },
        });
      }
      return route.fulfill({ json: [] });
    }
    if (emptySite && path.startsWith("sites/s/"))
      return route.fulfill({ json: [] });
    if (path === "sites/s/snapshots") return route.fulfill({ json: snapshots });
    if (path === "sites/s/snapshots/compare") {
      assert.deepEqual(req.postDataJSON(), { from: "early", to: "last" });
      return route.fulfill({
        json: {
          from: snapshots[2],
          to: snapshots[0],
          comparable: false,
          changes: [],
        },
      });
    }
    if (path === "jobs/run")
      return route.fulfill({
        json: {
          id: "run",
          site_id: "s",
          status: state,
          cancel_requested: false,
        },
      });
    if (path === "jobs/run/cancel") {
      assert.equal(req.method(), "POST");
      cancelCount++;

      return route.fulfill({ status: 202, json: { cancel_requested: true } });
    }
    if (path === "sites/s/jobs")
      return route.fulfill({
        json: [
          {
            id: "run",
            kind: "audit",
            status: state,
            created_at: "2026-01-03",
            source_kind: "synthetic_fixture",
          },
          {
            id: "tcp",
            kind: "discovery",
            status: "partial",
            created_at: "2026-01-02",
            source_kind: "live_tcp",
          },
          {
            id: "j",
            kind: "collection",
            status: "partial",
            created_at: "2026-01-01",
            source_kind: "live_ssh",
          },
        ],
      });
    if (path === "jobs/tcp")
      return route.fulfill({
        json: {
          id: "tcp",
          site_id: "s",
          discovery: {
            checks: [
              {
                target: { address: "192.0.2.4", port: 22 },
                observed_at: "2025-03-01T12:00:00Z",
                status: "unreachable_by_probe",
              },
            ],
            limitations: [],
          },
        },
      });
    if (path === "jobs/j/report" && !missing)
      return route.fulfill({
        json: {
          id: "j",
          site_id: "s",
          report: {
            source_kind: "live_ssh",
            graph: { links: [], nodes: [] },
            findings: [],
            devices: [],
            limitations: ["<script>unsafe</script>"],
          },
        },
      });
    if (path === "jobs/j/report")
      return route.fulfill({ status: 404, json: { error: "private" } });
    if (path === "sites/s/devices" && req.method() === "POST") {
      assert.equal(req.headers()["x-netdoctor-csrf"], "1");
      assert.equal(req.postDataJSON().vendor, "unverified");
      devices.push(req.postDataJSON());
      return route.fulfill({ status: 201, json: {} });
    }
    if (path === "sites/s/devices") return route.fulfill({ json: devices });
    return route.fulfill({ json: [] });
  });
  await page.goto(url);
  if (process.env.SHOTS) await page.screenshot({ path: "../.cache/login.png" });
  await page.getByLabel("API token").fill("a".repeat(64));
  await button("Connect").press("Enter");
  await see("Loading sites…");
  release();
  await page.getByRole("alert").waitFor();
  assert(!(await page.locator("body").innerText()).includes("private"));
  await button("Retry").click();
  await see("Set up your first site");
  assert(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
  await button("Add site").press("Enter");
  await page.getByRole("dialog").waitFor();
  await page.keyboard.press("Escape");
  assert(
    await button("Add site").evaluate((el) => document.activeElement === el),
    "Restore focus after closing the drawer",
  );
  await button("Add site").press("Enter");
  await page.getByLabel("Site name").fill("Test site");
  await page.getByLabel(/Authorized scopes/).fill("192.0.2.0/24");
  await button("Create site").press("Enter");
  await button("Open inventory →").press("Enter");
  await page.getByText(/No devices in this site yet/).waitFor();
  await button("GNS3").click();
  await button("List projects").click();
  await page.getByLabel("Controller project").selectOption(projectID);
  await see("started");
  await button("Refresh wiring").click();
  await see("stopped");
  assert.equal(reads, 2);
  emptySite = false;
  await button("Overview").click();
  // Returning from GNS3 mounts a fresh workspace. Finish the failed read
  // before enabling the active job and its automatic polling on retry.
  await button("Retry report").waitFor();
  state = "running";
  missing = false;
  await button("Retry report").click();
  await see("Partial evidence");
  await page.getByText(/Partial evidence cannot confirm a pass/).waitFor();
  await button("Refresh data").click();
  await see("Partial evidence");
  await button("Jobs").click();
  await page.getByRole("button", { name: /audit.*running/ }).press("Enter");
  await button("Request cancellation").press("Enter");
  await page.getByText(/Cancellation requested. Waiting/).waitFor();
  assert.equal(await button("Request cancellation").count(), 0);
  state = "canceled";
  await page
    .getByRole("dialog")
    .getByText(/Job canceled/)
    .waitFor();
  assert.equal(cancelCount, 1);
  assert.equal(await button("Request cancellation").count(), 0);
  await page.keyboard.press("Escape");
  await button("Snapshots").click();
  await button("Compare").press("Enter");
  await see("Comparison unavailable");
  await see("The earlier capture is incomplete.");
  await page.getByText("Capture IDs and provenance").click();
  await page
    .getByText(/No source observations/)
    .first()
    .waitFor();
  await button("Overview").click();
  await button("Export report").click();
  await page.getByText(/No ICMP ping result/).waitFor();
  await button("Add recorded ping").click();
  for (const [name, value] of Object.entries({
    source: "192.0.2.2",
    target: "192.0.2.4",
    sent: "4",
    received: "1",
    time: "2025-03-01T12:00:00",
    timeout: "1000",
  }))
    await page.locator('input[name="' + name + '"]').fill(value);
  await button("Attach recorded result").click();
  await button("Include saved TCP checks").click();
  await page.getByText(/did not establish a TCP/).waitFor();
  assert(
    await page
      .getByRole("dialog")
      .evaluate((el) => el.scrollWidth <= el.clientWidth),
  );
  const saved = await download("Download");
  for (const expected of [
    "75% loss",
    "Operator supplied",
    "unreachable_by_probe",
    "&lt;script&gt;unsafe",
  ])
    assert(saved.includes(expected), expected);
  await page.keyboard.press("Escape");
  assert.equal(await page.getByText("Demo mode", { exact: false }).count(), 0);
  await button("Inventory").click();
  await page.getByText(/No devices in this site yet/).waitFor();
  await button("Add device").click();
  await page.getByLabel("Device ID").fill("test");
  await page.getByLabel("IP address").fill("192.0.2.5");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Add device" })
    .click();
  await page.getByRole("dialog").waitFor({ state: "hidden" });
  await page.getByText(/192.0.2.5 · port/).waitFor();
  await page.getByLabel("Search inventory").fill("missing");
  await button("Clear search").press("Enter");
  assert(
    await page
      .getByLabel("Search inventory")
      .evaluate((el) => el === document.activeElement),
  );
  assert.equal(await page.getByLabel("Search inventory").inputValue(), "");
  await page.getByText(/192.0.2.5 · port/).waitFor();
  assert.deepEqual(errors, []);
  console.log("Browser checks passed");
} finally {
  await browser?.close();
  await server.close();
}
