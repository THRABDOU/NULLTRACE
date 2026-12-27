import { expect, it } from "vitest";
import { report, loadLab } from "./demo";
import { reviewWiring, sampleProject, suggest } from "./gns3";
import { teamSnapshot } from "./team";

it("projects audit results without identifiers, evidence or free text", () => {
  const source = structuredClone(report);
  const marker = "private-192.0.2.8";
  source.source_kind = marker;
  source.graph.nodes[0] = marker;
  source.graph.links[0].a.device_id = marker;
  source.graph.links[0].a.interface = marker;
  source.findings[0].summary = marker;
  source.findings[0].recommendation = marker;
  source.findings[0].outcome = marker;
  source.findings.push({ ...source.findings[0], rule_id: marker });
  const snapshot = teamSnapshot(source);
  expect(snapshot.connections[0].a).toBe(1);
  expect(snapshot.partial).toBe(true);
  const checks = snapshot.connections.flatMap((c) => c.checks);
  expect(checks).toHaveLength(report.findings.length);
  expect(checks.some((c) => c.outcome === "UNKNOWN")).toBe(true);
  expect(JSON.stringify(snapshot)).not.toMatch(
    /private|CORE-|DIST-|192\.0|Gi0|Lab isolation|show interfaces|observation|source_kind/,
  );
});
it("never invents a known endpoint for an unlisted neighbor", () => {
  const snapshot = teamSnapshot(loadLab("unknown-link").report);
  expect(snapshot.connections.some((c) => !c.a || !c.b)).toBe(true);
  expect(snapshot.connections.some((c) => c.observed)).toBe(false);
});
it("keeps synthetic wiring separate from confirmed audit matches", () => {
  const lab = sampleProject();
  lab.name = "internal project";
  lab.links[0].suspended = true;
  const planned = teamSnapshot(undefined, {
    lab,
    rows: reviewWiring(lab.links, new Map()).rows,
  });
  expect(planned.evidence).toBe("Wiring only");
  expect(
    planned.connections.every((c) => !c.observed && !c.checks.length),
  ).toBe(true);
  const map = suggest(
    lab.nodes,
    report.devices.map((d) => d.id),
  );
  const snapshot = teamSnapshot(report, {
    lab,
    rows: reviewWiring(lab.links, map, report).rows,
  });
  expect(snapshot.connections[0].suspended).toBe(true);
  expect(snapshot.connections.filter((c) => c.observed)).toHaveLength(5);
  expect(
    snapshot.connections.filter((c) => !c.observed).flatMap((c) => c.checks),
  ).toHaveLength(0);
  expect(JSON.stringify(snapshot)).not.toMatch(
    /internal project|CORE-|DIST-|Gi0|qemu/,
  );
});
