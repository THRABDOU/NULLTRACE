import { it, expect } from "vitest";
import { ranges, explainFinding, device } from "./diagnosis";
import { report } from "./demo";
import mismatch from "../../docs/examples/synthetic-mismatch.json";
import incomplete from "../../docs/examples/synthetic-incomplete.json";
it("compresses VLAN ranges without changing input", () => {
  const ids = [4, 2, 3, 3, 10];
  expect(ranges(ids)).toBe("2–4, 10");
  expect(ids).toEqual([4, 2, 3, 3, 10]);
});
it("uses the actual Go report’s directional difference and port names", () => {
  const link = mismatch.graph.links[0];
  expect(explainFinding(mismatch.findings[0], link).result).toBe(
    "sw-a GigabitEthernet1/0/1 allows VLAN 30. sw-b GigabitEthernet1/0/1 omits it.",
  );
  expect(device(mismatch, link.a)?.interfaces?.[0].allowed_vlans).toEqual([
    10, 20, 30,
  ]);
  expect(explainFinding(mismatch.findings[1], link).impact).toContain(
    "reachability",
  );
});
it("preserves an inconclusive verdict when trunk records are incomplete", () => {
  const item = incomplete.findings[0];
  const info = explainFinding(item, incomplete.graph.links[0]);
  expect(info.result).toBe(item.summary);
  expect(info.impact).toContain("no reliable verdict");
});
it("never invents missing endpoints or mislabels an exception", () => {
  const exception = report.findings[3];
  expect(explainFinding(exception).result).toBe(exception.summary);
  expect(explainFinding(exception, report.graph.links[5]).result).toContain(
    "SW-04 Gi0/1 allows VLAN 40",
  );
});
