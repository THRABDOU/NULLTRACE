// Synthetic fixture. Loaded only after explicitly opting into demo mode.
import type { Catalog, Report, Diff, Port, Snapshot } from "./model";
import training from "./training.json";
import { ranges } from "./diagnosis";
import { sampleKey, type Samples } from "./Capture";
import type { Ping } from "./measurements";

const scenarios: Record<keyof typeof training.reports, [string, string]> = {
  matching: ["Control pair", "Matching allowed VLANs with limited forwarding."],
  mismatch: ["Missing VLAN", "Different allowed VLAN lists on a trunk."],
  "native-mismatch": [
    "Untagged traffic",
    "Different native VLANs on the same link.",
  ],
  equivalent: [
    "Equivalent ranges",
    "The same VLANs expressed with different ranges.",
  ],
  exception: [
    "Policy exception",
    "An approved difference between trunk endpoints.",
  ],
  "one-sided": ["Silent peer", "Neighbor evidence from one switch only."],
  conflict: ["Port dispute", "Conflicting remote port records."],
  "unknown-link": [
    "Unlisted neighbor",
    "A CDP neighbor outside the inventory.",
  ],
  "missing-neighbors": [
    "Blank map",
    "Trunk records without neighbor captures.",
  ],
  incomplete: ["Cut-off capture", "A partial trunk table from SW-B."],
  unsupported: ["Command rejected", "An unsupported trunk command on SW-B."],
};
export const sites = [
  { id: "arcade", name: "Arcade Lab", scopes: ["192.0.2.0/24"] },
  ...Object.entries(scenarios).map(([id, [name, description]]) => ({
    id,
    name,
    description,
    scopes: ["192.0.2.0/29"],
  })),
  { id: "empty", name: "Empty Lab", scopes: [] },
];
const nodes = [
  "CORE-01",
  "DIST-01",
  "DIST-02",
  "SW-01",
  "SW-02",
  "SW-03",
  "SW-04",
];
const now = "2026-04-18T14:32:08Z";
const source_kind = "synthetic_fixture";
const obs = (id: string, n: boolean) => ({
  id: id + (n ? "-cdp" : "-vlan"),
  device_id: id,
  command: n ? "show cdp neighbors" : "show interfaces trunk",
  observed_at: now,
  parser_version: "demo-1",
  completeness: n && id === "SW-03" ? "partial" : "complete",
  reason:
    n && id === "SW-03"
      ? "The neighbor table ended before the uplink entry."
      : undefined,
});
const links = nodes.slice(1).map((id, i) => {
  const parent = nodes[Math.floor(i / 2)];
  return {
    id: "link" + i,
    a: { device_id: parent, interface: "Gi0/" + (2 + (i % 2)) },
    b: { device_id: id, interface: "Gi0/1" },
    status: i === 4 ? "one_sided" : "confirmed",
    evidence: [
      {
        observation_id: parent + "-cdp",
        line: (parent === "CORE-01" ? 2 : 3) + (i % 2),
      },
      ...(i === 4 ? [] : [{ observation_id: id + "-cdp", line: 2 }]),
    ],
  };
});
const issues = [
  [
    "Allowed VLAN mismatch",
    "VLAN-001",
    "FAIL",
    2,
    "Review the intended trunk VLAN set on both ends.",
    { only_a: [20, 30] },
  ],
  [
    "Native VLAN mismatch",
    "VLAN-002",
    "FAIL",
    1,
    "Verify native VLAN policy at both endpoints.",
    { native_a: 10, native_b: 1 },
  ],
  [
    "One-sided neighbor evidence",
    "VLAN-001",
    "UNKNOWN",
    4,
    "Collect reciprocal neighbor evidence.",
    {},
  ],
  [
    "Documented VLAN exception",
    "VLAN-001",
    "EXCEPTED",
    5,
    "Review the exception at the next audit.",
    { exception_reason: "Lab isolation", only_b: [40] },
  ],
  ["Allowed VLANs match", "VLAN-001", "PASS", 0, "No action required.", {}],
  [
    "Native VLANs match",
    "VLAN-002",
    "PASS",
    3,
    "No action required.",
    { native_a: 1, native_b: 1 },
  ],
] as const;
export const report: Report = {
  assessment: "FAIL",
  source_kind,
  complete: false,
  limitations: ["SW-03 has incomplete neighbor evidence."],
  devices: nodes.map((id) => ({
    id,
    interfaces: links.flatMap((link, i) => {
      const side =
        link.a.device_id === id
          ? "a"
          : link.b.device_id === id
            ? "b"
            : undefined;
      if (!side) return [];
      return [
        {
          name: link[side].interface,
          mode: "trunk",
          allowed_vlans:
            i === 2 && side === "a"
              ? [10, 20, 30]
              : i === 5 && side === "b"
                ? [10, 40]
                : [10],
          native_vlan: i === 1 && side === "a" ? 10 : 1,
        },
      ];
    }),
    trunks: obs(id, false),
    neighbor_observation: obs(id, true),
  })),
  graph: { nodes, links },
  findings: issues.map(
    ([summary, rule_id, outcome, i, recommendation, extra]) => ({
      id: rule_id + i,
      summary,
      rule_id,
      rule_version: "1",
      outcome,
      severity: outcome === "FAIL" ? "high" : "info",
      link_id: links[i].id,
      recommendation,
      ...extra,
      evidence:
        outcome === "UNKNOWN"
          ? links[i].evidence
          : [
              ...links[i].evidence,
              ...[links[i].a, links[i].b].flatMap((end) => {
                const observation_id = end.device_id + "-vlan";
                const position = links.filter(
                  (l) =>
                    l.a.device_id === end.device_id ||
                    l.b.device_id === end.device_id,
                );
                const row = position.indexOf(links[i]) + 2;
                return rule_id === "VLAN-002"
                  ? [{ observation_id, line: row }]
                  : [
                      { observation_id, line: row },
                      { observation_id, line: row + position.length + 2 },
                    ];
              }),
            ],
    }),
  ),
};
export const catalog: Catalog = {
  devices: nodes.map((id, i) => ({
    id,
    address: "192.0.2." + (10 + i),
    port: 22,
    vendor: "cisco-ios",
  })),
  jobs: [
    {
      id: "demo-audit",
      kind: "audit",
      status: "partial",
      created_at: now,
      source_kind,
    },
  ],
  snapshots: [now, "2026-04-17T12:00:00Z"].map((observed_at, i) => ({
    source_kind,
    schema: "trunks-v2",
    parser_version: "demo-1",
    evidence: [{ ...obs("DIST-01", false), observed_at }],
    interfaces: report.devices[1].interfaces!.map((p, index) => ({
      ...p,
      allowed_vlans: i && p.name === "Gi0/2" ? [10] : p.allowed_vlans,
      evidence: [index + 2, index + 7].map((line) => ({
        observation_id: "DIST-01-vlan",
        line,
      })),
    })),
    id: "capture-" + i,
    device_id: "DIST-01",
    observed_at,
    complete: true,
  })),
};
export const diff: Diff = {
  from: catalog.snapshots[1],
  to: catalog.snapshots[0],
  comparable: true,
  reason:
    "Synthetic comparison. Observation times do not establish change time.",
  changes: [
    {
      name: "Gi0/2",
      added_vlans: [20, 30],
      removed_vlans: [],
      before: catalog.snapshots[1].interfaces!.find((p) => p.name === "Gi0/2")!,
      after: catalog.snapshots[0].interfaces!.find((p) => p.name === "Gi0/2")!,
    },
  ],
};
export const pingExample = {
  source: "192.0.2.21",
  target: "192.0.2.30",
  at: "2026-04-18T14:31:50Z",
  sent: 5,
  received: 0,
  timeout: 1000,
  synthetic: true,
};

function trunkRows(ports: Port[]) {
  return [
    "Port     Mode   Encap   Status     Native VLAN",
    ...ports.map(
      (p) => p.name.padEnd(9) + "on     802.1q  trunking   " + p.native_vlan,
    ),
    "",
    "Port     VLANs allowed on trunk",
    ...ports.map(
      (p) =>
        p.name.padEnd(9) +
        ranges(p.allowed_vlans).replaceAll(" ", "").replaceAll("–", "-"),
    ),
  ];
}
// Arcade has no raw device data. Build a labeled teaching table from its
// simulated port records, with distinct rows for each historical capture.
const arcadeRows: Samples = {};
for (const d of report.devices) {
  const neighbors = links.filter((l) =>
    l.evidence.some((r) => r.observation_id === d.neighbor_observation.id),
  );
  arcadeRows[sampleKey(d.neighbor_observation)] = [
    "Device ID    Local Intrfce    Port ID",
    ...neighbors.map((l) => {
      const [local, peer] = l.a.device_id === d.id ? [l.a, l.b] : [l.b, l.a];
      return (
        peer.device_id.padEnd(13) + local.interface.padEnd(17) + peer.interface
      );
    }),
  ];
  arcadeRows[sampleKey(d.trunks)] = trunkRows(d.interfaces!);
}
for (const v of catalog.snapshots)
  arcadeRows[sampleKey(v.evidence![0])] = trunkRows(v.interfaces!);

export type Lab = {
  catalog: Catalog;
  report?: Report;
  ping?: Ping;
  rows: Samples;
  diff?: Diff;
};
export function loadLab(id: string): Lab {
  if (id === "arcade")
    return { catalog, report, ping: pingExample, rows: arcadeRows, diff };
  if (!Object.hasOwn(scenarios, id))
    return { catalog: { devices: [], snapshots: [], jobs: [] }, rows: {} };
  const key = id as keyof typeof scenarios;
  const data: Report = training.reports[key];
  const rows: Samples = {};
  const outputs: Record<string, string[]> = training.outputs;
  const snapshots: Snapshot[] = data.devices.map((d) => {
    for (const o of [d.trunks, d.neighbor_observation]) {
      if (o.source) rows[sampleKey(o)] = outputs[o.source];
    }
    return {
      id: key + "-" + d.id,
      device_id: d.id,
      source_kind: data.source_kind,
      schema: "trunks-v2",
      parser_version: d.trunks.parser_version,
      observed_at: d.trunks.observed_at,
      complete:
        d.trunks.completeness === "complete" &&
        d.neighbor_observation.completeness === "complete",
      interfaces: d.interfaces,
      evidence: [d.trunks, d.neighbor_observation],
    };
  });
  return {
    rows,
    report: data,
    catalog: {
      devices: data.devices.map((d, i) => ({
        id: d.id,
        address: "192.0.2." + (i + 1),
        port: 22,
        vendor: "cisco-ios",
      })),
      jobs: [
        {
          id: "demo-" + id,
          kind: "audit",
          status: data.complete ? "completed" : "partial",
          created_at: snapshots[0].observed_at,
          source_kind: data.source_kind,
        },
      ],
      snapshots,
    },
  };
}
