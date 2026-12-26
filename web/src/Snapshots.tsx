import { useRef, useState } from "react";
import { ArrowRight, Download, GitCompare, Server } from "lucide-react";
import {
  type Api,
  type Snapshot,
  type Diff,
  type Port,
  type Saved,
  explain,
} from "./model";
import { ranges, endpoint, device } from "./diagnosis";
import { downloadDocument } from "./document";
import { utc } from "./measurements";
import { Capture } from "./Capture";
import { Counter } from "./Counter";
import s from "./style.module.css";

type Change = Diff["changes"][number];
export function incompatibilities(a: Snapshot, b: Snapshot) {
  const reasons = [];
  if (!a.complete) reasons.push("The earlier capture is incomplete.");
  if (!b.complete) reasons.push("The later capture is incomplete.");
  if (a.device_id !== b.device_id) reasons.push("Device identities differ.");
  if (a.schema !== b.schema)
    reasons.push("The captures describe different sets of fields.");
  if (a.source_kind !== b.source_kind) reasons.push("Evidence sources differ.");
  if (a.parser_version !== b.parser_version)
    reasons.push("Parser versions differ.");
  return reasons;
}
const label = (v: Snapshot) =>
  v.evidence?.find((o) => o.device_id)?.device_id || v.device_id;
const stamp = (v: Snapshot) =>
  utc(v.observed_at).replace(" UTC", "") +
  " · " +
  (v.baseline || (v.complete ? "Complete" : "Partial")) +
  " · " +
  v.id.slice(-6);

export function peerRecord(c: Change, to: Snapshot, saved?: Saved) {
  if (!saved || !c.after || saved.report.source_kind !== to.source_kind) return;
  const { report } = saved;
  const local = report.devices?.find((d) => d.id === label(to));
  const p = local?.interfaces?.find((p) => p.name === c.name);
  if (
    !local ||
    !p ||
    !local.trunks ||
    local.trunks.completeness !== "complete" ||
    local.trunks.observed_at !== to.observed_at ||
    !to.evidence?.some(
      (o) =>
        o.id === local.trunks.id &&
        o.parser_version === local.trunks.parser_version &&
        o.observed_at === to.observed_at,
    ) ||
    p.mode !== c.after.mode ||
    p.native_vlan !== c.after.native_vlan ||
    ranges(p.allowed_vlans) !== ranges(c.after.allowed_vlans)
  )
    return;
  const links = report.graph.links?.filter((l) =>
    [l.a, l.b].some((e) => e.device_id === local.id && e.interface === c.name),
  );
  if (links?.length !== 1 || links[0].status !== "confirmed") return;
  const link = links[0];
  const peer =
    link.a.device_id === local.id && link.a.interface === c.name
      ? link.b
      : link.a;
  const d = device(report, peer);
  const port = d?.interfaces?.find((p) => p.name === peer.interface);
  if (!port || !d || d.trunks?.completeness !== "complete") return;
  const missing = port.allowed_vlans
    ? c.added_vlans?.filter((v) => !port.allowed_vlans!.includes(v))
    : [];
  return (
    endpoint(peer) +
    " · " +
    utc(d.trunks.observed_at) +
    " · " +
    d.trunks.command +
    " · " +
    saved.id +
    ". Allowed VLANs " +
    (port.allowed_vlans ? ranges(port.allowed_vlans) : "unavailable") +
    ". Native VLAN " +
    (port.native_vlan || "unknown") +
    "." +
    (missing?.length
      ? " The peer list omits newly added VLAN IDs " + ranges(missing) + "."
      : "") +
    " This comparison does not establish the peer’s earlier state."
  );
}
function PortCard({
  port,
  capture,
  title,
}: {
  port: Port | null;
  capture: Snapshot;
  title: string;
}) {
  return (
    <article>
      <small>
        {title} · {utc(capture.observed_at)}
      </small>
      {!port ? (
        <p>Interface absent from this capture.</p>
      ) : (
        <>
          <dl>
            <dt>Mode</dt>
            <dd>{port.mode || "Unavailable"}</dd>
            <dt>Native VLAN</dt>
            <dd>{port.native_vlan || "Unavailable"}</dd>
            <dt>Allowed VLANs</dt>
            <dd>
              {port.allowed_vlans
                ? port.allowed_vlans.length
                  ? ranges(port.allowed_vlans)
                  : "None listed"
                : "Unavailable"}
            </dd>
          </dl>
          {port.evidence?.length ? (
            [...new Set(port.evidence.map((ref) => ref.observation_id))].map(
              (id) => {
                const record = capture.evidence?.find((o) => o.id === id);
                const lines = port
                  .evidence!.filter((r) => r.observation_id === id)
                  .map((r) => r.line);
                return record ? (
                  <Capture key={id} record={record} lines={lines} />
                ) : (
                  <small key={id}>
                    {id} · Output lines {ranges(lines)} · Text unavailable
                  </small>
                );
              },
            )
          ) : (
            <small>No source line recorded</small>
          )}
        </>
      )}
    </article>
  );
}
export function describeChange(c: Change) {
  const { before: a, after: b } = c;
  if (!a || !b)
    return [
      a
        ? "This interface no longer appears in the captured trunk records."
        : "This interface first appears in the later trunk records.",
      "A change in the observed set does not establish physical port creation or removal. Verify the port role and trunk state in the two records.",
    ];
  const text: string[] = [];
  if (a.mode !== b.mode)
    text.push(
      "Mode changed from " +
        a.mode +
        " to " +
        b.mode +
        ". Verify that both peers still use the intended port role.",
    );
  if (a.native_vlan !== b.native_vlan)
    text.push(
      "Native VLAN changed from " +
        (a.native_vlan || "unknown") +
        " to " +
        (b.native_vlan || "unknown") +
        ". Check peer tagging and the expected handling of untagged frames.",
    );
  if (c.added_vlans?.length)
    text.push(
      "Newly permitted VLAN IDs include " +
        ranges(c.added_vlans) +
        ". Forwarding requires compatible peer membership and an active path. Check whether the design calls for those VLANs on this trunk.",
    );
  if (c.removed_vlans?.length)
    text.push(
      "The later list excludes " +
        ranges(c.removed_vlans) +
        ". Traffic using these VLANs may lose this path. Verify whether the removal was planned and whether another path exists.",
    );
  return text;
}
function Result({
  diff,
  saved,
  site,
}: {
  diff: Diff;
  saved?: Saved;
  site: string;
}) {
  const doc = useRef<HTMLDivElement>(null);
  const { from, to, changes } = diff;
  const reasons = incompatibilities(from, to);
  const valid = diff.comparable && !reasons.length;
  const ports = new Set(
    [...(from.interfaces ?? []), ...(to.interfaces ?? [])].map((p) => p.name),
  );
  const sets = (key: "added_vlans" | "removed_vlans") =>
    new Set(
      changes.filter((c) => c.before && c.after).flatMap((c) => c[key] ?? []),
    ).size;
  return (
    <section className={s.compareResult}>
      <header>
        <h2>{valid ? "Comparison results" : "Comparison unavailable"}</h2>
        <button
          onClick={() =>
            downloadDocument(
              doc.current!,
              "nulltrace-snapshot-" + from.id + "-" + to.id,
            )
          }
        >
          <Download />
          Download comparison
        </button>
      </header>
      <div ref={doc} className={s.paper}>
        <small>
          NULLTRACE / SNAPSHOT COMPARISON / {from.source_kind} / {site}
        </small>
        <h2>
          {label(from)} ·{" "}
          {valid
            ? changes.length + " of " + ports.size + " interfaces changed"
            : "Unknown"}
        </h2>
        <p>
          {utc(from.observed_at)} → {utc(to.observed_at)}
        </p>
        {valid ? (
          <>
            <div className={s.stats}>
              <article>
                <small>Unchanged ports</small>
                <Counter>{ports.size - changes.length}</Counter>
              </article>
              <article>
                <small>VLANs added</small>
                <Counter>{sets("added_vlans")}</Counter>
              </article>
              <article>
                <small>VLANs removed</small>
                <Counter>{sets("removed_vlans")}</Counter>
              </article>
              <article>
                <small>Native ID changes</small>
                <Counter>
                  {
                    changes.filter(
                      (c) =>
                        c.before &&
                        c.after &&
                        c.before.native_vlan !== c.after.native_vlan,
                    ).length
                  }
                </Counter>
              </article>
            </div>
            <p>
              Counts use distinct VLAN IDs on ports seen in both captures. These
              snapshots show configuration differences only. They cannot
              establish when traffic changed or who made a change.
            </p>
            {!changes.length && (
              <p>
                No differences in captured interface mode, native VLAN or
                allowed VLAN membership.
              </p>
            )}
            {changes.map((c) => (
              <section className={s.change} key={c.name}>
                <h3>{c.name}</h3>
                <div className={s.chips}>
                  {!c.before || !c.after ? (
                    <b data-tone="UNKNOWN">
                      {c.before ? "No longer observed" : "Newly observed"}
                    </b>
                  ) : (
                    <>
                      {!!c.added_vlans?.length && (
                        <b>+ VLAN {ranges(c.added_vlans)}</b>
                      )}
                      {!!c.removed_vlans?.length && (
                        <b data-tone="FAIL">− VLAN {ranges(c.removed_vlans)}</b>
                      )}
                      {c.before.mode !== c.after.mode && (
                        <b data-tone="UNKNOWN">Mode changed</b>
                      )}
                      {c.before.native_vlan !== c.after.native_vlan && (
                        <b data-tone="UNKNOWN">Native VLAN changed</b>
                      )}
                    </>
                  )}
                </div>
                <div className={s.sideBySide} data-columns="">
                  <PortCard port={c.before} capture={from} title="Before" />
                  <PortCard port={c.after} capture={to} title="After" />
                </div>
                <h4>Peer evidence</h4>
                <p>
                  {peerRecord(c, to, saved) ??
                    "No confirmed peer observation in the selected audit could be matched to this later port record. The peer state remains unknown here."}
                </p>
                <h4>Operational significance</h4>
                {describeChange(c).map((t) => (
                  <p key={t}>{t}</p>
                ))}
              </section>
            ))}
          </>
        ) : (
          <div role="alert">
            {reasons.length ? (
              reasons.map((reason) => <p key={reason}>{reason}</p>)
            ) : (
              <p>{diff.reason}</p>
            )}
            <p>
              Choose two complete records for this device with matching source,
              schema and parser. No change verdict is available.
            </p>
          </div>
        )}
        <details>
          <summary>Capture IDs and provenance</summary>
          {[from, to].map((v) => (
            <article key={v.id}>
              <strong>
                {utc(v.observed_at)} · {v.complete ? "complete" : "partial"}
              </strong>
              <p>
                {v.source_kind} · {v.schema} · {v.parser_version}
              </p>
              <code>
                Device {v.device_id} · Snapshot {v.id}
              </code>
              {v.baseline && <p>Baseline · {v.baseline}</p>}
              {!v.evidence?.length && (
                <p>No source observations were saved for this capture.</p>
              )}
              {v.evidence?.map((o) => (
                <p key={o.id}>
                  {o.id} · {o.command} · {o.completeness} · {utc(o.observed_at)}{" "}
                  {o.reason}
                </p>
              ))}
            </article>
          ))}
        </details>
      </div>
    </section>
  );
}
export function Snapshots({
  demoDiff,
  saved,
  snapshots,
  api,
  site,
  demo,
}: {
  snapshots: Snapshot[];
  demoDiff?: Diff;
  saved?: Saved;
  api: Api;
  site: string;
  demo: boolean;
}) {
  const devices = new Map<string, Snapshot[]>();
  for (const v of snapshots) {
    const list = devices.get(v.device_id) ?? [];
    list.push(v);
    devices.set(v.device_id, list);
  }
  const [chosen, pick] = useState("");
  const id = devices.has(chosen)
    ? chosen
    : ([...devices].find(([, list]) => list.length >= 2)?.[0] ??
      snapshots[0]?.device_id);
  if (!snapshots.length)
    return (
      <section>
        <p>Two captures are needed. Available snapshots · 0</p>
      </section>
    );
  const list = devices.get(id)!;
  return (
    <>
      <section className={s.compare}>
        <header>
          <h2>
            <GitCompare />
            Compare snapshots
          </h2>
          <small>{list.length} captures · UTC</small>
        </header>
        <label>
          <span>
            <Server /> Device
          </span>
          <select value={id} onChange={(e) => pick(e.target.value)}>
            {[...devices].map(([key, items]) => (
              <option key={key} value={key}>
                {label(items[0])} · {items.length} captures
              </option>
            ))}
          </select>
        </label>
      </section>
      {list.length < 2 ? (
        <section>
          <p>
            Only one capture for {label(list[0])}. Choose another device or wait
            for a second capture.
          </p>
        </section>
      ) : (
        <Pair
          demoDiff={demoDiff}
          key={id}
          list={list}
          api={api}
          demo={demo}
          site={site}
          saved={saved}
        />
      )}
    </>
  );
}
function Pair({
  demoDiff,
  saved,
  list,
  api,
  demo,
  site,
}: {
  list: Snapshot[];
  demoDiff?: Diff;
  saved?: Saved;
  api: Api;
  demo: boolean;
  site: string;
}) {
  // The API orders each page by descending observation time.
  const [from, start] = useState(
      () =>
        list.find(
          (v) => Date.parse(v.observed_at) < Date.parse(list[0].observed_at),
        )?.id ?? list[1].id,
    ),
    [to, end] = useState(list[0].id);
  const [diff, set] = useState<Diff>(),
    [error, fail] = useState(""),
    [busy, wait] = useState(false);
  const a = list.find((v) => v.id === from),
    b = list.find((v) => v.id === to);
  const later = (x: Snapshot, y: Snapshot) =>
    Date.parse(x.observed_at) > Date.parse(y.observed_at);
  const ready = a && b && later(b, a);
  function reset() {
    set(undefined);
    fail("");
  }
  return (
    <>
      <section className={s.pair}>
        <fieldset disabled={busy}>
          <label>
            Before
            <select
              value={from}
              onChange={(e) => {
                const earlier = list.find((v) => v.id === e.target.value)!;
                start(earlier.id);
                if (!b || !later(b, earlier)) end(list[0].id);
                reset();
              }}
            >
              {list.map((v) => (
                <option key={v.id} value={v.id} disabled={!later(list[0], v)}>
                  {stamp(v)}
                </option>
              ))}
            </select>
          </label>
          <ArrowRight />
          <label>
            After
            <select
              value={to}
              onChange={(e) => {
                end(e.target.value);
                reset();
              }}
            >
              {list.map((v) => (
                <option key={v.id} value={v.id} disabled={!a || !later(v, a)}>
                  {stamp(v)}
                </option>
              ))}
            </select>
          </label>
          <button
            className={s.primary}
            disabled={!ready}
            onClick={async () => {
              wait(true);
              reset();
              try {
                const data = demo
                  ? demoDiff
                  : await api.json<Diff>(
                      "sites/" + site + "/snapshots/compare",
                      undefined,
                      { from, to },
                    );
                if (
                  !data ||
                  data.from.id !== from ||
                  data.to.id !== to ||
                  data.from.device_id !== a?.device_id ||
                  data.to.device_id !== b?.device_id
                )
                  throw Error(
                    "The returned captures do not match the selection.",
                  );
                set(data);
              } catch (e) {
                fail(explain(e));
              } finally {
                wait(false);
              }
            }}
          >
            {busy ? "Comparing…" : "Compare"}
          </button>
        </fieldset>
        {!ready && (
          <p role="alert">
            Choose captures with two distinct observation times, earlier first.
          </p>
        )}
        {error && <p role="alert">{error}</p>}
      </section>
      {diff && ready ? (
        <Result diff={diff} saved={saved} site={site} />
      ) : (
        <section>
          <p>
            Select Compare to review allowed VLANs, native IDs and port mode
            side by side. Only later captures are available in After.
          </p>
        </section>
      )}
    </>
  );
}
