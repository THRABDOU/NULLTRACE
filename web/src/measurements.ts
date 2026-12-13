import type { Check } from "./model";
export type Ping = {
  source: string;
  target: string;
  at: string;
  sent: number;
  received: number;
  timeout: number;
  synthetic: boolean;
};
export function utc(value?: string) {
  if (
    !value ||
    value.startsWith("0001-") ||
    !Number.isFinite(Date.parse(value))
  )
    return "Time unavailable";
  return new Date(value)
    .toISOString()
    .replace("T", " ")
    .replace(/(\.000)?Z$/, " UTC");
}
function address(value: string) {
  if (value.includes(":")) {
    if (!/^[\da-f:.]+$/i.test(value)) return false;
    try {
      return new URL("http://[" + value + "]/").hostname.length > 2;
    } catch {
      return false;
    }
  }
  return (
    value.split(".").length === 4 &&
    value
      .split(".")
      .every((v) => /^(0|[1-9]\d{0,2})$/.test(v) && Number(v) <= 255)
  );
}
export function validatePing(p: Ping) {
  if (
    !address(p.source) ||
    !address(p.target) ||
    p.source.includes(":") !== p.target.includes(":")
  )
    throw Error("Use two numeric IP addresses of the same family.");
  if (
    ![p.sent, p.received, p.timeout].every(Number.isInteger) ||
    p.sent < 1 ||
    p.sent > 100000 ||
    p.received < 0 ||
    p.received > p.sent ||
    p.timeout < 1 ||
    p.timeout > 60000
  )
    throw Error(
      "Check the counts and timeout. Replies cannot exceed requests.",
    );
  if (!Number.isFinite(Date.parse(p.at)) || Date.parse(p.at) > Date.now())
    throw Error("Enter the actual test time in UTC, no later than now.");
  return p;
}
export function pingVerdict(p: Ping) {
  const lost = p.sent - p.received;
  const loss = ((100 * lost) / p.sent).toFixed(3).replace(/\.?0+$/, "");
  return (
    p.received +
    " of " +
    p.sent +
    " ICMP echo requests received replies. " +
    lost +
    " unanswered (" +
    loss +
    "% loss)."
  );
}
export function tcpVerdict(c: Check) {
  switch (c.status) {
    case "reachable":
      return "The management host established a TCP connection. Service health and user traffic were not tested.";
    case "unreachable_by_probe":
      return "The management host did not establish a TCP connection. The record does not distinguish refusal, filtering, timeout or a path issue.";
    default:
      return "No conclusive TCP result was recorded. Do not count this as a failed connection.";
  }
}
