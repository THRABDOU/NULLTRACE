import { name, type End, type Finding, type Link, type Report } from "./model";

export function ranges(values?: readonly number[] | null) {
  if (!values?.length) return "—";
  const sorted = [...new Set(values)].sort((a, b) => a - b);
  const result: string[] = [];
  for (let i = 0; i < sorted.length; i++) {
    const first = sorted[i];
    while (sorted[i + 1] === sorted[i] + 1) i++;
    result.push(first === sorted[i] ? String(first) : first + "–" + sorted[i]);
  }
  return result.join(", ");
}
export const endpoint = (e: End) => name(e) + " " + e.interface;
export function device(report: Report, e: End) {
  return e.device_id
    ? report.devices?.find((d) => d.id === e.device_id)
    : undefined;
}
export function linkMeaning(link: Link) {
  switch (link.status) {
    case "confirmed":
      return "Both neighbors identify each other on these ports. This confirms the observed adjacency only.";
    case "one_sided":
      return "Only one device reported this connection. The reverse direction is unconfirmed.";
    case "conflicting":
      return "Neighbor records disagree about the peers on these ports. Verify the device and port identities.";
    default:
      return "One or more endpoints could not be resolved to inventory. Check the observed names against verified inventory.";
  }
}
export function explainFinding(f: Finding, link?: Link) {
  const allowed = f.rule_id === "VLAN-001";
  const native = f.rule_id === "VLAN-002";
  const fallback = {
    result: f.summary,
    impact: "The report does not establish a root cause.",
    checks: [
      f.recommendation ||
        "Review the source observations before drawing a conclusion.",
    ],
  };
  if (!link || (!allowed && !native)) return fallback;
  const a = endpoint(link.a),
    b = endpoint(link.b);
  if (f.outcome === "UNKNOWN")
    return {
      result: link.status === "confirmed" ? f.summary : linkMeaning(link),
      impact:
        "There is no reliable verdict on " +
        (allowed ? "the allowed VLAN lists" : "the native VLANs") +
        ". Missing evidence alone does not indicate a broken link.",
      checks: [
        link.status === "confirmed"
          ? "Check which port is missing a complete trunk record or a supported VLAN field."
          : "Match the local and remote port IDs in both CDP neighbor tables. Check for a partial capture or an unresolved device name.",
        "Review a complete, authorized capture from both switches. Recheck the rule once the port pair and trunk state are verified.",
      ],
    };
  if (f.outcome === "PASS")
    return {
      result: allowed
        ? "Both endpoints have the same allowed VLAN list."
        : "Both endpoints report the same native VLAN.",
      impact: allowed
        ? "Matching lists can still omit a required VLAN. This check does not test forwarding."
        : "The native IDs agree. The check does not test tagging policy or end-to-end reachability.",
      checks: [
        allowed
          ? "Compare the shared list with the VLANs required by the design."
          : "Check the shared ID against the intended native VLAN for this trunk.",
        "If symptoms persist, review the affected VLAN’s active and forwarding state along the full path.",
      ],
    };
  if (!["FAIL", "EXCEPTED"].includes(f.outcome)) return fallback;
  const differences = [
    [f.only_a, a, b],
    [f.only_b, b, a],
  ] as const;
  const result = allowed
    ? differences
        .flatMap(([ids, here, there]) =>
          ids?.length
            ? [
                here +
                  " allows VLAN" +
                  (ids.length > 1 ? "s " : " ") +
                  ranges(ids) +
                  ". " +
                  there +
                  " omits " +
                  (ids.length > 1 ? "them." : "it."),
              ]
            : [],
        )
        .join(" ")
    : f.native_a && f.native_b
      ? a +
        " uses native VLAN " +
        f.native_a +
        ". " +
        b +
        " uses native VLAN " +
        f.native_b +
        "."
      : "";
  if (!result) return fallback;
  const exception = f.outcome === "EXCEPTED";
  return {
    result,
    impact: allowed
      ? "Traffic in a VLAN missing from one end may fail to cross this trunk. An intentional restriction or another forwarding path may explain why users see no outage."
      : "If the ports send native traffic untagged, the peer may place it in a different VLAN. Tagged traffic can still work. Check tagging policy before attributing a symptom to this mismatch.",
    checks: exception
      ? [
          "Check that the documented exception still applies to these exact ports and VLANs.",
          "Review the exception owner and expiry against the current design before escalating.",
        ]
      : [
          allowed
            ? "Check the design and affected endpoints. Which of the differing VLANs should traverse this link? Neither side is automatically correct."
            : "Check the intended native ID and whether each side tags native traffic.",
          allowed
            ? "On both ports, compare the allowed list with the active and spanning-tree forwarding lists for those VLANs. This report checks only the allowed list."
            : "Compare the native VLAN fields in both trunk records. Check whether affected traffic is untagged on this path.",
          "Compare earlier snapshots with the incident window. If a change is needed, use your change process and verify with fresh evidence afterward.",
        ],
  };
}
