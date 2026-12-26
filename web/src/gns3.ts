import type { Report, Link } from "./model";

export type LabNode = {
  id: string;
  name: string;
  kind: string;
  x: number;
  y: number;
  status: string;
};
export type Port = { id: string; adapter: number; port: number; label: string };
export type Wire = { id: string; a: Port; b: Port; suspended: boolean };
export type LabProject = { name: string; nodes: LabNode[]; links: Wire[] };
export const fileLimit = 4 * 1024 * 1024;

function object(value: unknown) {
  if (!value || typeof value !== "object" || Array.isArray(value))
    throw Error("Expected a GNS3 project with a topology.");
  return value as Record<string, unknown>;
}
function text(value: unknown) {
  if (
    typeof value !== "string" ||
    !value.trim() ||
    value.length > 256 ||
    /[\u0000-\u001f]/.test(value)
  )
    throw Error("A project name, node, link or port label is invalid.");
  return value.trim();
}
function integer(value: unknown, min = 0) {
  if (
    typeof value !== "number" ||
    !Number.isInteger(value) ||
    value < min ||
    value > 1000000
  )
    throw Error("Invalid project coordinates or port numbers.");
  return value;
}
// Project files may contain private appliance settings. Keep only the display fields.
export function parseProject(input: unknown, live = false): LabProject {
  const root = object(input),
    t = object(root.topology);
  if (
    !Array.isArray(t.nodes) ||
    !Array.isArray(t.links) ||
    t.nodes.length > 256 ||
    t.links.length > 512
  )
    throw Error("Expected a topology with up to 256 nodes and 512 links.");
  const ids = new Set<string>(),
    wires = new Set<string>(),
    ports = new Set<string>();
  const nodes = t.nodes.map((item, i) => {
    const n = object(item),
      id = text(n.node_id);
    if (ids.has(id)) throw Error("Duplicate node identifier.");
    ids.add(id);
    const status =
      live &&
      typeof n.status === "string" &&
      ["started", "stopped", "suspended", "starting", "stopping"].includes(
        n.status,
      )
        ? n.status
        : "unknown";
    return {
      id,
      name: text(n.name),
      kind: text(n.node_type ?? "unknown"),
      x: integer(n.x ?? (i % 4) * 180, -1000000),
      y: integer(n.y ?? Math.floor(i / 4) * 130, -1000000),
      status,
    };
  });
  function endpoint(item: unknown): Port {
    const e = object(item),
      id = text(e.node_id);
    if (!ids.has(id))
      throw Error(
        "A link points to an unknown node. Refresh the project or export it again.",
      );
    const adapter = integer(e.adapter_number),
      port = integer(e.port_number);
    const key = JSON.stringify([id, adapter, port]);
    if (ports.has(key)) throw Error("A port belongs to more than one cable.");
    ports.add(key);
    const label = e.label ? object(e.label).text : undefined;
    return { id, adapter, port, label: label ? text(label) : "" };
  }
  const links = t.links.map((item) => {
    const l = object(item),
      id = text(l.link_id);
    if (wires.has(id) || !Array.isArray(l.nodes) || l.nodes.length !== 2)
      throw Error("Each link needs a unique ID and two endpoints.");
    wires.add(id);
    if (l.suspend !== undefined && typeof l.suspend !== "boolean")
      throw Error("Invalid suspended link state.");
    return {
      id,
      a: endpoint(l.nodes[0]),
      b: endpoint(l.nodes[1]),
      suspended: l.suspend === true,
    };
  });
  return { name: text(root.name), nodes, links };
}
export function portName(p: Port) {
  return p.label || "Adapter " + p.adapter + " / port " + p.port;
}
export function sampleProject(): LabProject {
  const names = [
    "CORE-01",
    "DIST-01",
    "DIST-02",
    "SW-01",
    "SW-02",
    "SW-03",
    "SW-04",
  ];
  const coords = [
    [0, -180],
    [-200, 0],
    [200, 0],
    [-300, 180],
    [-100, 180],
    [100, 180],
    [300, 180],
  ];
  const nodes = names.map((name, i) => ({
    id: name,
    name,
    kind: "qemu",
    x: coords[i][0],
    y: coords[i][1],
    status: "unknown",
  }));
  const end = (id: string, port: number) => ({
    id,
    adapter: 0,
    port,
    label: "Gi0/" + port,
  });
  const links = names.slice(1).map((id, i) => ({
    id: "cable-" + i,
    a: end(names[Math.floor(i / 2)], 2 + (i % 2)),
    b: end(id, 1),
    suspended: false,
  }));
  return { name: "Arcade Lab", nodes, links };
}

export type Mapping = Map<string, string>;
export function suggest(nodes: LabNode[], devices: string[]) {
  const matches = new Map<string, string>();
  for (const n of nodes)
    if (
      devices.includes(n.name) &&
      nodes.filter((v) => v.name === n.name).length === 1
    )
      matches.set(n.id, n.name);
  return matches;
}
const iface = (s: string) =>
  s
    .trim()
    .toLowerCase()
    .replace(/^gigabitethernet/, "gi")
    .replace(/^fastethernet/, "fa");
export function compare(
  w: Wire,
  map: Mapping,
  report?: Report,
): { state: string; link?: Link } {
  const a = map.get(w.a.id),
    b = map.get(w.b.id);
  if (!report) return { state: "No audit" };
  if (!a || !b || a === b) return { state: "Unmapped" };
  const oriented = (l: Link) =>
    l.a.device_id === a && l.b.device_id === b
      ? [l.a, l.b]
      : l.b.device_id === a && l.a.device_id === b
        ? [l.b, l.a]
        : null;
  const candidates = (report.graph.links ?? []).filter(oriented);
  if (!candidates.length) return { state: "Unobserved" };
  if (!w.a.label || !w.b.label) return { state: "Ports unknown" };
  const exact = candidates.filter((l) => {
    const [x, y] = oriented(l)!;
    return (
      iface(x.interface) === iface(w.a.label) &&
      iface(y.interface) === iface(w.b.label)
    );
  });
  if (!exact.length) return { state: "Check ports" };
  if (exact.length !== 1 || exact[0].status !== "confirmed")
    return { state: "Unconfirmed" };
  return { state: "Observed", link: exact[0] };
}

// Synthetic wiring shared by the eleven two-switch training audits.
export function pairProject() {
  const nodes = ["sw-a", "sw-b"].map((name, x) => ({
    name,
    node_id: name,
    x: x * 200,
    y: 0,
    node_type: "qemu",
  }));
  return parseProject({
    name: "Two-switch lab",
    topology: {
      nodes,
      links: [
        {
          link_id: "trunk",
          nodes: nodes.map(({ node_id }) => ({
            node_id,
            adapter_number: 0,
            port_number: 1,
            label: { text: "Gi1/0/1" },
          })),
        },
      ],
    },
  });
}

// A user-edited GNS3 port label can occur on multiple physical adapters.
// Never use one observation to verify multiple cables.
export function reviewWiring(wires: Wire[], map: Mapping, report?: Report) {
  const rows = wires.map((w) => ({ w, ...compare(w, map, report) }));
  const used = new Set<string>(),
    repeated = new Set<string>();
  for (const { link } of rows)
    if (link) {
      if (used.has(link.id)) repeated.add(link.id);
      used.add(link.id);
    }
  for (const row of rows)
    if (row.link && repeated.has(row.link.id)) {
      row.state = "Ambiguous ports";
      delete row.link;
    }
  const mapped = new Set(map.values());
  const extra = (report?.graph.links ?? []).filter(
    (l) =>
      l.status === "confirmed" &&
      l.a.device_id &&
      mapped.has(l.a.device_id) &&
      l.b.device_id &&
      mapped.has(l.b.device_id) &&
      !used.has(l.id),
  );
  return { rows, extra };
}
