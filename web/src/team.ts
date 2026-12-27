import type { Report, Finding } from "./model";
import type { LabProject, reviewWiring } from "./gns3";

type Check = {
  rule: "Allowed VLANs" | "Native VLAN";
  outcome: "PASS" | "FAIL" | "EXCEPTED" | "UNKNOWN";
};
type Connection = {
  a: number;
  b: number;
  observed: boolean;
  suspended: boolean;
  checks: Check[];
};
export type TeamSnapshot = {
  source: "GNS3 wiring" | "Audit topology";
  evidence: "Wiring only" | "Synthetic audit" | "Recorded audit";
  partial: boolean;
  nodes: number;
  connections: Connection[];
};

// Construct a new value from fixed labels, flags and numeric aliases. Never
// copy an input object, free text, original ID or port label into a preview.
function checksByLink(findings: Finding[]) {
  const byLink = new Map<string, Check[]>();
  for (const f of findings) {
    if (f.rule_id !== "VLAN-001" && f.rule_id !== "VLAN-002") continue;
    const list = byLink.get(f.link_id) ?? [];
    const outcome = f.outcome;
    list.push({
      rule: f.rule_id === "VLAN-001" ? "Allowed VLANs" : "Native VLAN",
      outcome:
        outcome === "PASS" || outcome === "FAIL" || outcome === "EXCEPTED"
          ? outcome
          : "UNKNOWN",
    });
    byLink.set(f.link_id, list);
  }
  return byLink;
}
type Wiring = {
  lab: LabProject;
  rows: ReturnType<typeof reviewWiring>["rows"];
};
export function teamSnapshot(
  report: Report | undefined,
  wiring?: Wiring,
): TeamSnapshot {
  const ids = wiring
    ? wiring.lab.nodes.map((n) => n.id)
    : (report?.graph.nodes ?? []);
  const aliases = new Map(ids.map((id, i) => [id, i + 1]));
  const checks = checksByLink(report?.findings ?? []);
  const connections: Connection[] = wiring
    ? wiring.rows.map(({ w, link }) => ({
        a: aliases.get(w.a.id) ?? 0,
        b: aliases.get(w.b.id) ?? 0,
        observed: !!link,
        suspended: w.suspended === true,
        checks: link ? (checks.get(link.id) ?? []) : [],
      }))
    : (report?.graph.links ?? []).map((link) => ({
        a: aliases.get(link.a.device_id ?? "") ?? 0,
        b: aliases.get(link.b.device_id ?? "") ?? 0,
        observed: link.status === "confirmed",
        suspended: false,
        checks: checks.get(link.id) ?? [],
      }));
  return {
    source: wiring ? "GNS3 wiring" : "Audit topology",
    evidence: !report
      ? "Wiring only"
      : report.source_kind === "synthetic_fixture"
        ? "Synthetic audit"
        : "Recorded audit",
    partial: !!report && !report.complete,
    nodes: ids.length,
    connections,
  };
}
