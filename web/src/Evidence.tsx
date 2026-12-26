import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import {
  ArrowUpRight,
  ChevronRight,
  Maximize2,
  Network,
  ShieldAlert,
  TriangleAlert,
  CircleHelp,
  CircleCheck,
  ShieldCheck,
  X,
} from "lucide-react";
import {
  name,
  pair,
  type Ref,
  type Link,
  type Report,
  type Finding,
} from "./model";
import s from "./style.module.css";
import { utc } from "./measurements";
import { Capture } from "./Capture";
import {
  device,
  endpoint,
  explainFinding,
  linkMeaning,
  ranges,
} from "./diagnosis";

export function Drawer({
  wide,
  title,
  close,
  children,
}: {
  wide?: boolean;
  title: string;
  close: () => void;
  children: ReactNode;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = ref.current!;
    el.showModal();
    return () => el.close();
  }, []);
  return (
    <dialog
      className={wide ? s.wide : undefined}
      aria-label={title}
      ref={ref}
      onCancel={close}
    >
      <header>
        <h2>{title}</h2>
        <button aria-label="Close" onClick={close}>
          <X />
        </button>
      </header>
      {children}
    </dialog>
  );
}

function Sources({
  refs,
  report,
  edge,
}: {
  refs: Ref[];
  report: Report;
  edge?: Link;
}) {
  const observations = (report.devices ?? []).flatMap((d) => [
    d.trunks,
    d.neighbor_observation,
  ]);
  const groups = new Map<string, number[]>();
  for (const ref of refs ?? []) {
    const lines = groups.get(ref.observation_id) ?? [];
    lines.push(ref.line);
    groups.set(ref.observation_id, lines);
  }
  return (
    <>
      <h3>Evidence</h3>
      {!groups.size ? (
        <p>No evidence references available.</p>
      ) : (
        <>
          <p>
            Line numbers count rows in each command’s output, starting at 1.
            Headings and blank lines count. The command itself is excluded.
          </p>
          {[...groups].map(([id, lines]) => {
            const o = observations.find((v) => v?.id === id);
            if (!o)
              return (
                <article key={id}>
                  Observation unavailable · {id} · lines {ranges(lines)}
                </article>
              );
            const local =
              edge && [edge.a, edge.b].find((e) => e.device_id === o.device_id);
            const peer = edge && local && (local === edge.a ? edge.b : edge.a);
            const port =
              local &&
              device(report, local)?.interfaces?.find(
                (p) => p.name === local.interface,
              );
            const purpose =
              o.command === "show cdp neighbors"
                ? "Neighbor and port identity"
                : o.command === "show interfaces trunk"
                  ? "Trunk state and VLAN fields"
                  : "Device observation";
            return (
              <article className={s.source} key={id}>
                <strong>
                  {o.device_id} · {purpose}
                </strong>
                {o.command === "show interfaces trunk" && port && (
                  <p>
                    {port.name} · {port.mode} · Native VLAN{" "}
                    {port.native_vlan || "unavailable"} · Allowed VLANs{" "}
                    {port.allowed_vlans
                      ? ranges(port.allowed_vlans)
                      : "unavailable"}
                  </p>
                )}
                {o.command === "show cdp neighbors" &&
                  local &&
                  peer &&
                  edge?.status === "confirmed" && (
                    <p>
                      {local.interface} reported {endpoint(peer)} as its
                      neighbor.
                    </p>
                  )}
                <Capture record={o} lines={lines} />
                <small>
                  {o.completeness} ·{" "}
                  {o.observed_at && !o.observed_at.startsWith("0001-")
                    ? utc(o.observed_at)
                    : "Time unavailable"}
                </small>
                {o.reason && <p>{o.reason}</p>}
                <details>
                  <summary>Source ID and parser</summary>
                  <code>
                    {id} · {o.parser_version}
                  </code>
                </details>
              </article>
            );
          })}
        </>
      )}
    </>
  );
}

function Detail({ link }: { link: Link }) {
  return (
    <article>
      <strong>{link.status.replaceAll("_", " ")}</strong>
      <p>{linkMeaning(link)}</p>
      {[link.a, link.b].map((e, i) => (
        <code key={i}>
          {endpoint(e)}
          <br />
        </code>
      ))}
    </article>
  );
}

export function Diagnosis({
  report,
  f,
  edge,
}: {
  report: Report;
  f: Finding;
  edge?: Link;
}) {
  const { result, impact, checks } = explainFinding(f, edge);
  const sources = useRef<HTMLDivElement>(null);
  const allowed = f.rule_id === "VLAN-001";
  const native = f.rule_id === "VLAN-002";
  return (
    <div className={s.diagnosis}>
      <b data-tone={f.outcome}>{f.outcome}</b>{" "}
      <small>
        {f.rule_id} v{f.rule_version} · {f.severity}
      </small>
      <button
        className={s.link}
        onClick={() => {
          sources.current?.focus();
          sources.current?.scrollIntoView({ block: "start" });
        }}
      >
        Jump to evidence ↓
      </button>
      <h3>
        {native
          ? "Native VLAN comparison"
          : allowed
            ? "Allowed VLAN comparison"
            : f.summary}
      </h3>
      <p className={s.verdict}>{result}</p>
      {f.outcome === "EXCEPTED" && (
        <p>Approved exception · {f.exception_reason || "Reason unavailable"}</p>
      )}
      {edge && (
        <>
          <div className={s.ports} data-columns="">
            {[edge.a, edge.b].map((e, i) => {
              const d = device(report, e);
              const port = d?.interfaces?.find((p) => p.name === e.interface);
              const only = i === 0 ? f.only_a : f.only_b;
              const vlan =
                (i === 0 ? f.native_a : f.native_b) ?? port?.native_vlan;
              return (
                <article key={i}>
                  <strong>{name(e)}</strong>
                  <code>{e.interface}</code>
                  {allowed && (
                    <>
                      <small>Allowed VLANs</small>
                      <strong>
                        {port?.allowed_vlans
                          ? port.allowed_vlans.length
                            ? ranges(port.allowed_vlans)
                            : "None listed"
                          : "Unavailable"}
                      </strong>
                      {!!only?.length && f.outcome !== "UNKNOWN" && (
                        <em>Only here · {ranges(only)}</em>
                      )}
                    </>
                  )}
                  {native && (
                    <>
                      <small>Native VLAN</small>
                      <strong>{vlan || "Unavailable"}</strong>
                    </>
                  )}
                  {d &&
                    [d.trunks, d.neighbor_observation].map((o) =>
                      o && o.completeness !== "complete" ? (
                        <em key={o.id}>
                          {o.command} · {o.completeness}. {o.reason}
                        </em>
                      ) : null,
                    )}
                </article>
              );
            })}
          </div>
          <p>
            {edge.status === "confirmed"
              ? "Both ports reported each other as neighbors."
              : result === linkMeaning(edge)
                ? null
                : linkMeaning(edge)}
          </p>
        </>
      )}
      <h3>What this means</h3>
      <p>{impact}</p>
      <h3>What to check next</h3>
      <ol>
        {checks.map((c) => (
          <li key={c}>{c}</li>
        ))}
      </ol>
      <details>
        <summary>Original rule and recommendation</summary>
        <p>{f.summary}</p>
        <p>{f.recommendation || "No recommendation recorded."}</p>
      </details>
      <div ref={sources} tabIndex={-1}>
        <Sources report={report} refs={f.evidence} edge={edge} />
      </div>
    </div>
  );
}

const colors: Record<string, string> = {
  confirmed: "#34bcff",
  one_sided: "#ffbd61",
  conflicting: "#ff645b",
  unknown_endpoint: "#a1b9ca",
};
type Props = { report: Report; expand?: () => void };
export function Topology({ report, expand }: Props) {
  const [selected, select] = useState<Link>();
  const [trace, highlight] = useState("");
  const [node, setNode] = useState("");
  const links = report.graph.links ?? [],
    nodes = report.graph.nodes ?? [];
  const related = links.filter((l) =>
    [l.a.device_id, l.b.device_id].includes(node),
  );
  const places = new Map<string, number[]>();
  const tree =
    nodes.length === 7 &&
    links.length === 6 &&
    links.every(
      (l, i) =>
        l.a.device_id === nodes[Math.floor(i / 2)] &&
        l.b.device_id === nodes[i + 1],
    );
  nodes.forEach((id, i) => {
    const angle = (i * 2 * Math.PI) / nodes.length - Math.PI / 2;
    places.set(
      id,
      tree
        ? [
            [340, 42],
            [189, 147],
            [491, 147],
            [104, 255],
            [274, 255],
            [406, 255],
            [576, 255],
          ][i]
        : nodes.length === 1
          ? [340, 145]
          : [340 + 240 * Math.cos(angle), 147 + 111 * Math.sin(angle)],
    );
  });
  const visual =
    nodes.length > 0 &&
    nodes.length <= 8 &&
    nodes.every((id) => id.length <= 12) &&
    links.every((l) => places.has(name(l.a)) && places.has(name(l.b)));
  const rows = (items: Link[]) =>
    items.map((l) => (
      <button className={s.row} key={l.id} onClick={() => select(l)}>
        <strong>{pair(l)}</strong>
        <small>{l.status.replaceAll("_", " ")}</small>
        <ChevronRight />
      </button>
    ));
  return (
    <section>
      <header>
        <h2>
          <Network />
          Observed topology
        </h2>
        {expand && (
          <button aria-label="Expand topology" onClick={expand}>
            <Maximize2 />
          </button>
        )}
      </header>
      {visual ? (
        <div className={s.graph}>
          <svg viewBox="0 0 680 318" aria-label="Observed devices and links">
            {links.map((l) => {
              const [x, y] = places.get(name(l.a))!,
                [a, b] = places.get(name(l.b))!;
              const path = tree
                ? "M" +
                  x +
                  " " +
                  (y + 20) +
                  " V" +
                  (y + 70) +
                  " H" +
                  a +
                  " V" +
                  b
                : "M" + x + " " + y + " L" + a + " " + b;
              return (
                <g
                  key={l.id}
                  data-lit={
                    trace !== "" && [name(l.a), name(l.b)].includes(trace)
                  }
                  onClick={() => select(l)}
                >
                  <title>{pair(l)}</title>
                  <path d={path} stroke="transparent" strokeWidth="16" />
                  <path
                    d={path}
                    stroke={colors[l.status]}
                    strokeWidth="2"
                    strokeDasharray={
                      l.status === "confirmed" ? undefined : "7 6"
                    }
                  />
                </g>
              );
            })}
            {nodes.map((id, i) => {
              const [x, y] = places.get(id)!;

              const color = links.some(
                (l) => l.status !== "confirmed" && name(l.b) === id,
              )
                ? "#ffbd61"
                : i < 3
                  ? "#67e5ff"
                  : "#43abff";
              return (
                <g
                  key={id}
                  role="button"
                  aria-label={"Inspect " + id}
                  onPointerEnter={() => highlight(id)}
                  onPointerLeave={() => highlight("")}
                  onFocus={() => highlight(id)}
                  onBlur={() => highlight("")}
                  tabIndex={0}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" || e.key === " ") {
                      e.preventDefault();
                      setNode(id);
                    }
                  }}
                  onClick={() => setNode(id)}
                  transform={"translate(" + x + " " + y + ")"}
                >
                  <g
                    className={s.chassis}
                    stroke={color}
                    strokeWidth="1.4"
                    fill="#061323"
                  >
                    <path d="M-29 -4l10 -14h38l10 14v19h-58Z" />
                    <path d="M-29 -4h58v19h-58Z" fill="#0a2844" />
                    <path d="M-15 -10h30M-11 -13h22" opacity=".6" />
                    {Array.from({ length: 6 }, (_, j) => (
                      <rect
                        key={j}
                        x={-24 + j * 7}
                        y="2"
                        width="4"
                        height="6"
                        fill={color}
                        stroke="none"
                      />
                    ))}
                    <circle cx="22" cy="5" r="2" fill={color} />
                  </g>
                  <text y="43" textAnchor="middle">
                    {id}
                  </text>
                </g>
              );
            })}
          </svg>
        </div>
      ) : (
        <p>{nodes.length ? nodes.join(" · ") : "No known devices."}</p>
      )}
      {!links.length && <p>No links observed. Connectivity is unknown.</p>}
      <footer>
        {Object.entries(colors).map(([status, c]) => (
          <span key={status}>
            <svg width="22" height="10">
              <path
                d="M0 5 H22"
                stroke={c}
                strokeWidth="2"
                strokeDasharray={status === "confirmed" ? undefined : "5 3"}
              />
            </svg>
            {status.replaceAll("_", " ")}
          </span>
        ))}
      </footer>
      {(!expand || !visual) && rows(links)}
      {(node || selected) && (
        <Drawer
          title={selected ? "Link evidence" : node}
          close={() => {
            select(undefined);
            setNode("");
          }}
        >
          {selected ? (
            <>
              <Detail link={selected} />
              <Sources
                report={report}
                refs={selected.evidence}
                edge={selected}
              />
            </>
          ) : related.length ? (
            rows(related)
          ) : (
            <p>No observed links</p>
          )}
        </Drawer>
      )}
    </section>
  );
}
export function Findings({ report, expand }: Props) {
  const [current, set] = useState<Finding>();
  const [filter, choose] = useState("All");
  const link = (f: Finding) =>
    report.graph.links?.find((l) => l.id === f.link_id);
  const items = (report.findings ?? []).filter(
    (f) => filter === "All" || filter === f.outcome,
  );
  const edge = current && link(current);
  return (
    <section>
      <header>
        <h2>
          <ShieldAlert />
          Audit findings
        </h2>
        {expand ? (
          <button className={s.link} onClick={expand}>
            View all <ArrowUpRight />
          </button>
        ) : (
          <select
            aria-label="Filter outcome"
            value={filter}
            onChange={(e) => choose(e.target.value)}
          >
            {["All", "FAIL", "UNKNOWN", "EXCEPTED", "PASS"].map((x) => (
              <option key={x}>{x}</option>
            ))}
          </select>
        )}
      </header>
      {!items.length && (
        <p role="status">
          {report.findings?.length
            ? "No findings match this filter."
            : report.complete
              ? "This audit recorded no findings."
              : "No findings were recorded. Partial evidence cannot confirm a pass."}
        </p>
      )}
      {items.slice(0, expand ? 4 : undefined).map((f) => {
        const l = link(f);
        const Icon =
          f.outcome === "PASS"
            ? CircleCheck
            : f.outcome === "UNKNOWN"
              ? CircleHelp
              : f.outcome === "EXCEPTED"
                ? ShieldCheck
                : TriangleAlert;
        return (
          <button className={s.row} key={f.id} onClick={() => set(f)}>
            <i data-tone={f.outcome}>
              <Icon />
            </i>
            <div>
              <strong>{f.summary}</strong>
              <small>
                {l
                  ? endpoint(l.a) + " ↔ " + endpoint(l.b)
                  : f.object || f.rule_id}
              </small>
              {!expand && l && (
                <span className={s.synopsis}>
                  {explainFinding(f, l).result}
                </span>
              )}
            </div>
            <b data-tone={f.outcome}>{f.outcome}</b>
            <ChevronRight />
          </button>
        );
      })}
      {current && (
        <Drawer title="Finding evidence" close={() => set(undefined)}>
          <Diagnosis report={report} f={current} edge={edge} />
        </Drawer>
      )}
    </section>
  );
}
