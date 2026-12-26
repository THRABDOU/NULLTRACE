import { expect, it } from "vitest";
import { loadLab } from "./demo";
import {
  compare,
  reviewWiring,
  pairProject,
  parseProject,
  sampleProject,
  suggest,
} from "./gns3";
import training from "./training.json";

const node = {
  node_id: "a",
  name: "switch",
  status: "started",
  x: -20,
  properties: { image: "private" },
};
const endpoint = { node_id: "a", adapter_number: 0, port_number: 1 };
const cable = {
  link_id: "1",
  suspend: true,
  nodes: [endpoint, { ...endpoint, node_id: "b" }],
};
const project = {
  name: "Lab",
  topology: { nodes: [node, { ...node, node_id: "b" }], links: [cable] },
};
it("limits file metadata and ignores stale runtime state", () => {
  const lab = parseProject(project);
  expect(JSON.stringify(lab)).not.toContain("private");
  expect(lab.nodes[0]).toMatchObject({ x: -20, status: "unknown" });
  expect(parseProject(project, true).nodes[0].status).toBe("started");
  expect(lab.links[0].suspended).toBe(true);
  expect(suggest(lab.nodes, ["switch"]).size).toBe(0);
});
it("rejects malformed wiring", () => {
  for (const topology of [
    { nodes: [node, node], links: [] },
    { nodes: [node], links: [cable] },
    { ...project.topology, links: [cable, { ...cable, link_id: "2" }] },
    { nodes: Array(257).fill(node), links: [] },
  ]) {
    expect(() => parseProject({ ...project, topology })).toThrow();
  }
});
it("requires confirmed peers and labeled ports in both directions", () => {
  const { nodes, links } = sampleProject(),
    map = suggest(
      nodes,
      nodes.map((n) => n.name),
    ),
    r = loadLab("arcade").report!;
  const w = links[0];
  expect(links.filter((l) => compare(l, map, r).link)).toHaveLength(5);
  expect(compare({ ...w, b: w.a, a: w.b }, map, r).state).toBe("Observed");
  expect(compare({ ...w, a: { ...w.a, label: "" } }, map, r).state).toBe(
    "Ports unknown",
  );
  expect(compare({ ...w, a: { ...w.a, label: "Gi0/9" } }, map, r).state).toBe(
    "Check ports",
  );
  expect(compare(w, new Map(), r).state).toBe("Unmapped");
});
it.each(Object.keys(training.reports))(
  "compares the two-switch wiring with %s",
  (id) => {
    const { nodes, links } = pairProject(),
      r = loadLab(id).report!;
    const result = compare(
      links[0],
      suggest(
        nodes,
        r.devices.map((d) => d.id),
      ),
      r,
    );
    const state = ["missing-neighbors", "unknown-link"].includes(id)
      ? "Unobserved"
      : ["conflict", "one-sided"].includes(id)
        ? "Unconfirmed"
        : "Observed";
    expect(result.state).toBe(state);
  },
);

it("prevents duplicate confirmations and identifies extra observations", () => {
  const lab = pairProject(),
    report = loadLab("matching").report!,
    map = suggest(lab.nodes, ["sw-a", "sw-b"]);
  const w = lab.links[0];
  const { rows } = reviewWiring([w, { ...w, id: "other" }], map, report);
  expect(rows.every((r) => !r.link && r.state === "Ambiguous ports")).toBe(
    true,
  );
  expect(reviewWiring([], map, report).extra).toHaveLength(1);
  expect(reviewWiring([], new Map(), report).extra).toHaveLength(0);
});
