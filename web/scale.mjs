// Offline interaction measurements against the production bundle.
import assert from "node:assert/strict";
import { chromium } from "playwright-core";
import { preview } from "vite";

const server = await preview({
  preview: { host: "127.0.0.1", port: 0, open: false },
});
const url = "http://127.0.0.1:" + server.httpServer.address().port;
let browser;
const median = (values) =>
  values
    .slice()
    .sort((a, b) => a - b)
    [Math.floor(values.length / 2)].toFixed(1);

// Capture the event before React handles it. Wait for the expected DOM change
// and two frames, excluding Playwright's time locating or scrolling to a control.
async function measure(page, event, action, kind, expected) {
  await page.evaluate(
    ({ event, kind, expected }) => {
      const test = () => {
        if (kind === "rows")
          return document.querySelectorAll("main article").length === expected;
        if (kind === "project")
          return document.querySelector("main h2")?.textContent === expected;
        return (
          document
            .querySelector("g[aria-pressed=true]")
            ?.getAttribute("aria-label") ===
          "Inspect SW-" + expected
        );
      };
      window.measurement = new Promise((resolve) => {
        document.addEventListener(
          event,
          () => {
            const start = performance.now();
            function check() {
              if (performance.now() - start > 10000) return;
              if (!test()) {
                requestAnimationFrame(check);
                return;
              }
              requestAnimationFrame(() => resolve(performance.now() - start));
            }
            requestAnimationFrame(check);
          },
          { capture: true, once: true },
        );
      });
    },
    { event, kind, expected },
  );
  await action();
  return page.evaluate(() =>
    Promise.race([
      window.measurement,
      new Promise((_, reject) =>
        setTimeout(() => reject(Error("Render timed out")), 10000),
      ),
    ]),
  );
}

async function inventory(count) {
  const page = await browser.newPage({
    viewport: { width: 1366, height: 658 },
  });
  const devices = Array.from({ length: count }, (_, i) => ({
    id: "SW-" + String(i).padStart(4, "0"),
    address: `198.18.${Math.floor(i / 254)}.${1 + (i % 254)}`,
    port: 22,
    vendor: "unverified",
  }));
  await page.route("**/api/v1/**", (route) => {
    const path = new URL(route.request().url());
    const offset = Number(path.searchParams.get("offset"));
    const rows = path.pathname.endsWith("/sites")
      ? [{ id: "scale", name: "Scale", scopes: ["198.18.0.0/15"] }]
      : path.pathname.endsWith("/devices")
        ? devices
        : [];
    return route.fulfill({ json: rows.slice(offset, offset + 100) });
  });
  await page.goto(url);
  await page.getByLabel("API token").fill("a".repeat(64));
  await page.getByRole("button", { name: "Connect", exact: true }).click();
  await page.getByRole("button", { name: "Inventory", exact: true }).click();
  const search = page.getByLabel("Search inventory");
  await search.waitFor();
  const filter = [],
    restore = [];

  for (let i = 0; i < 5; i++) {
    filter.push(
      await measure(
        page,
        "input",
        () => search.fill(devices.at(-1).id),
        "rows",
        1,
      ),
    );
    assert.equal(
      (await page.locator("main article strong").innerText()).trim(),
      devices.at(-1).id,
    );
    restore.push(
      await measure(page, "input", () => search.fill(""), "rows", count),
    );
  }
  console.log({
    devices: count,
    filterMs: median(filter),
    restoreMs: median(restore),
  });
  await page.close();
}

async function wiring(count) {
  const page = await browser.newPage({
    viewport: { width: 1366, height: 658 },
  });
  await page.goto(url + "/?demo=1#gns3");
  const input = page.getByLabel("GNS3 project file");
  await input.waitFor({ state: "attached" });
  const nodes = Array.from({ length: count }, (_, i) => ({
    node_id: String(i),
    name: "SW-" + i,
    node_type: "qemu",
    x: (i % 4) * 180,
    y: Math.floor(i / 4) * 100,
  }));
  const links = nodes.slice(1).map((node, i) => ({
    link_id: String(i),
    nodes: [nodes[i], node].map(({ node_id }, port_number) => ({
      node_id,
      adapter_number: 0,
      port_number,
    })),
  }));
  const imports = [],
    select = [];
  for (let i = 0; i < 5; i++) {
    const name = "Synthetic chain " + i;
    const buffer = Buffer.from(
      JSON.stringify({ name, topology: { nodes, links } }),
    );
    imports.push(
      await measure(
        page,
        "change",
        () =>
          input.setInputFiles({
            name: "chain.gns3",
            mimeType: "application/json",
            buffer,
          }),
        "project",
        name,
      ),
    );
    assert.equal(
      await page.getByRole("button", { name: /^Inspect / }).count(),
      count,
    );
    assert.equal(await page.locator("main article").count(), count - 1);
    select.push(
      await measure(
        page,
        "change",
        () =>
          page
            .getByLabel("Node", { exact: true })
            .selectOption(String(count - 1)),
        "node",
        count - 1,
      ),
    );
  }
  console.log({
    nodes: count,
    importMs: median(imports),
    selectMs: median(select),
  });
  await page.close();
}
try {
  browser = await chromium.launch({
    executablePath: process.env.CHROME_PATH,
    args: ["--disable-background-networking"],
  });
  console.log("Chromium", browser.version());
  for (const count of [16, 256, 1024]) await inventory(count);
  for (const count of [16, 64, 256]) await wiring(count);
} finally {
  await browser?.close();
  await server.close();
}
