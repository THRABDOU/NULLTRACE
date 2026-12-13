import { expect, it } from "vitest";
import { validatePing, pingVerdict, utc, tcpVerdict } from "./measurements";
import { report, diff, pingExample } from "./demo";
import { describeChange, incompatibilities, peerRecord } from "./Snapshots";

it("distinguishes zero, partial and total loss without inventing a cause", () => {
  expect(pingVerdict(pingExample)).toContain("100% loss");
  expect(pingVerdict({ ...pingExample, received: 5 })).toContain("0% loss");
  expect(pingVerdict({ ...pingExample, received: 1, sent: 3 })).toContain(
    "66.667% loss",
  );
  expect(
    pingVerdict({ ...pingExample, received: 99999, sent: 100000 }),
  ).toContain("0.001% loss");
  expect(utc("0001-01-01T00:00:00Z")).toBe("Time unavailable");
});
it("rejects invalid or impossible ping records", () => {
  const p = { ...pingExample, at: "2024-01-01T00:00:00Z" };
  for (const change of [
    { target: "test.invalid" },
    { source: "::1" },
    { received: 6 },
    { sent: 0 },
    { timeout: 0 },
    { at: "2999-01-01T00:00:00Z" },
  ])
    expect(() => validatePing({ ...p, ...change })).toThrow();
  expect(
    validatePing({ ...p, source: "2001:db8::1", target: "2001:db8::2" }).sent,
  ).toBe(5);
});
it("does not turn canceled TCP evidence into a failure", () => {
  expect(
    tcpVerdict({
      target: { address: "192.0.2.1", port: 22 },
      status: "unverified",
      observed_at: "",
    }),
  ).toContain("No conclusive");
});
it("explains incompatible records and missing ports separately", () => {
  expect(
    incompatibilities(diff.from, {
      ...diff.to,
      complete: false,
      parser_version: "test",
    }),
  ).toHaveLength(2);
  const c = diff.changes[0];
  expect(describeChange({ ...c, before: null }).join(" ")).toContain(
    "first appears",
  );
  expect(
    describeChange({
      ...c,
      after: { ...c.after!, mode: "access", native_vlan: 2 },
      removed_vlans: [10],
    }),
  ).toHaveLength(4);
});
it("joins matching peer evidence only when the local snapshot is corroborated", () => {
  const saved = { id: "demo", site_id: "arcade", report };
  expect(peerRecord(diff.changes[0], diff.to, saved)).toContain("SW-01 Gi0/1");
  expect(peerRecord(diff.changes[0], diff.from, saved)).toBeUndefined();
  expect(
    peerRecord(diff.changes[0], { ...diff.to, source_kind: "live_ssh" }, saved),
  ).toBeUndefined();
  expect(
    peerRecord(diff.changes[0], { ...diff.to, evidence: [] }, saved),
  ).toBeUndefined();
});
