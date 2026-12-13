import { it, expect } from "vitest";
import { loadLab, sites } from "./demo";
import { sampleKey } from "./Capture";

it("keeps all eleven CLI scenarios independent of Arcade Lab", () => {
  expect(sites.length).toBe(13);
  expect(new Set(sites.map((s) => s.id)).size).toBe(13);
  expect(loadLab("empty").report).toBeUndefined();
  for (const site of sites.slice(1, -1)) {
    const lab = loadLab(site.id);
    expect(site.name).toBeTruthy();
    expect(lab.ping).toBeUndefined();
    expect(lab.diff).toBeUndefined();
    expect(lab.catalog.jobs[0].id).toBe("demo-" + site.id);
    expect(lab.report?.source_kind).toBe("synthetic_fixture");
  }
});
it("resolves every numbered finding and link reference to a nonblank sample row", () => {
  for (const { id } of sites) {
    const { report, rows } = loadLab(id);
    if (!report) continue;
    const observations = report.devices.flatMap((d) => [
      d.trunks,
      d.neighbor_observation,
    ]);
    for (const item of [
      ...(report.graph.links ?? []),
      ...(report.findings ?? []),
    ]) {
      for (const ref of item.evidence ?? []) {
        const record = observations.find((o) => o.id === ref.observation_id)!;
        expect(
          rows[sampleKey(record)][ref.line - 1]?.trim(),
          id + " " + item.id,
        ).toBeTruthy();
      }
    }
  }
});
it("preserves blank rows, highlighted CDP endpoints and different historical VLAN lists", () => {
  const arcade = loadLab("arcade");
  const device = arcade.report!.devices[1];
  expect(arcade.rows[sampleKey(device.neighbor_observation)][2]).toMatch(
    /SW-01\s+Gi0\/2\s+Gi0\/1/,
  );
  const [current, old] = arcade.catalog.snapshots.map(
    (v) => arcade.rows[sampleKey(v.evidence![0])][7],
  );
  expect(current).toMatch(/10,20,30$/);
  expect(old).toMatch(/ 10$/);
  const missing = loadLab("mismatch");
  const lines = missing.rows[sampleKey(missing.report!.devices[1].trunks)];
  expect(lines[2]).toBe("");
  expect(lines[4]).toMatch(/10,20$/);
});
