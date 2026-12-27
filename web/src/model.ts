export type Site = {
  id: string;
  name: string;
  scopes: string[];
  description?: string;
};
export type Device = {
  id: string;
  address: string;
  port: number;
  vendor: string;
  topology_name?: string;
};
export type Job = {
  id: string;
  status: string;
  kind: string;
  created_at: string;
  source_kind: string;
};
export type Snapshot = {
  id: string;
  device_id: string;
  observed_at: string;
  complete: boolean;
  source_kind: string;
  schema: string;
  parser_version: string;
  baseline?: string;
  evidence?: Observation[];
  interfaces: Port[] | null;
};
export type Port = {
  name: string;
  mode: string;
  native_vlan?: number;
  allowed_vlans: number[] | null;
  evidence?: Ref[];
};
export type Diff = {
  from: Snapshot;
  to: Snapshot;
  comparable: boolean;
  reason: string;
  changes: {
    name: string;
    added_vlans: number[];
    removed_vlans: number[];
    before: Port | null;
    after: Port | null;
  }[];
};
export type Ref = { observation_id: string; line: number };
export type End = {
  device_id?: string;
  observed_name?: string;
  interface: string;
};
export type Link = {
  id: string;
  a: End;
  b: End;
  status: string;
  evidence: Ref[];
};
export type Finding = {
  id: string;
  rule_id: string;
  rule_version: string;
  link_id: string;
  outcome: string;
  summary: string;
  severity: string;
  recommendation: string;
  evidence: Ref[];
  only_a?: readonly number[] | null;
  only_b?: readonly number[] | null;
  native_a?: number;
  native_b?: number;
  exception_reason?: string;
  object?: string;
};
export type Observation = {
  source?: string;
  id: string;
  device_id: string;
  command: string;
  observed_at: string;
  completeness: string;
  reason?: string;
  parser_version: string;
};
export type Report = {
  assessment?: string;
  description?: string;
  source_kind: string;
  complete: boolean;
  limitations: string[];
  devices: {
    id: string;
    interfaces: Port[] | null;
    trunks: Observation;
    neighbor_observation: Observation;
  }[];
  graph: { nodes: string[]; links: Link[] };
  findings: Finding[];
};
export type Check = {
  target: { address: string; port: number };
  status: string;
  observed_at: string;
};
export type Catalog = { devices: Device[]; jobs: Job[]; snapshots: Snapshot[] };
export type Saved = {
  id: string;
  site_id: string;
  report: Report;
  created_at?: string;
  status?: string;
};
export const active = (j: Job) => ["queued", "running"].includes(j.status);
export const readable = (j: Job) =>
  j.kind !== "discovery" && ["completed", "partial"].includes(j.status);
export const name = (e: End) =>
  e.device_id || "?" + (e.observed_name || "unknown");
export const pair = (l: Link) => name(l.a) + " ↔ " + name(l.b);
export const date = (v: string) =>
  new Date(v).toLocaleString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
export class SessionExpired extends Error {}
export function client(token: string) {
  async function request(path: string, signal?: AbortSignal, body?: unknown) {
    const res = await fetch("/api/v1/" + path, {
      method: body ? "POST" : "GET",
      mode: "same-origin",
      credentials: "omit",
      redirect: "error",
      signal: signal
        ? AbortSignal.any([signal, AbortSignal.timeout(15000)])
        : AbortSignal.timeout(15000),
      headers: {
        Authorization: "Bearer " + token,
        ...(body
          ? { "Content-Type": "application/json", "X-NetDoctor-CSRF": "1" }
          : {}),
      },
      body: JSON.stringify(body),
    });
    if (res.status === 401)
      throw new SessionExpired("Invalid token. Disconnect and reconnect.");
    if (!res.ok && path === "team") {
      if (res.status === 503)
        throw Error(
          "Check the LAN address, available port and trusted certificate for that address.",
        );
      if (res.status === 409)
        throw Error(
          "The session changed or is full. Check the current viewer list.",
        );
      throw Error("Cannot publish this preview. Check its size and evidence.");
    }
    if (!res.ok && path.startsWith("gns3/")) {
      if (res.status === 503)
        throw Error(
          "No controller configured. Set NULLTRACE_GNS3_URL and restart, or import a .gns3 file.",
        );
      if (res.status === 403)
        throw Error(
          "GNS3 refused access. Check the configured controller credentials and project permissions.",
        );
      throw Error(
        "Could not read the GNS3 project. Check the controller address, API version and open project.",
      );
    }
    if (!res.ok)
      throw Error(
        (
          {
            400: "Check the submitted fields and site scope.",
            403: "Request refused. Check origin and permissions.",
            404: "Scoped evidence unavailable.",
            409: "Conflict. Refresh the site and try again.",
          } as Record<number, string>
        )[res.status] || "Local API error " + res.status,
      );
    return res;
  }
  async function json<T>(
    path: string,
    signal?: AbortSignal,
    body?: unknown,
  ): Promise<T> {
    const r = await request(path, signal, body);
    if (!r.headers.get("content-type")?.includes("application/json"))
      throw Error(
        "Local API unavailable. Use the dashboard built into NULLTRACE.",
      );
    return r.json();
  }
  async function list<T>(path: string, signal: AbortSignal) {
    const items: T[] = [];
    for (let offset = 0; offset < 10000; offset += 100) {
      const page =
        (await json<T[] | null>(
          path + "?limit=100&offset=" + offset,
          signal,
        )) ?? [];
      items.push(...page);
      if (page.length < 100) return items;
    }
    throw Error("Too many records. Narrow the site history.");
  }
  return {
    json,
    request,
    list,
    async catalog(site: string, s: AbortSignal) {
      const prefix = "sites/" + site + "/";
      const [devices, jobs, snapshots] = await Promise.all([
        list<Device>(prefix + "devices", s),
        list<Job>(prefix + "jobs", s),
        list<Snapshot>(prefix + "snapshots", s),
      ]);
      return { devices, jobs, snapshots };
    },
  };
}
export type Api = ReturnType<typeof client>;
export function explain(e: unknown) {
  return e instanceof SessionExpired ||
    (e instanceof Error && e.constructor === Error)
    ? e.message
    : "Could not load local data. Check the server and retry.";
}
export function save(blob: Blob, file: string) {
  const a = document.createElement("a");
  a.download = file;
  a.href = URL.createObjectURL(blob);
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 30000);
}
