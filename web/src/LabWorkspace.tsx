import { TeamPreview } from "./TeamPreview";
import { teamSnapshot } from "./team";
import { useMemo, useRef, useState } from "react";
import {
  Cable,
  ChevronRight,
  Download,
  FileUp,
  History,
  ZoomIn,
  ZoomOut,
  Monitor,
  Network,
  Plug,
  RefreshCw,
  Router,
  Server,
  Unplug,
} from "lucide-react";
import {
  date,
  explain,
  readable,
  type Api,
  type Job,
  type Report,
  type Saved,
  type Site,
} from "./model";
import {
  reviewWiring,
  fileLimit,
  parseProject,
  portName,
  sampleProject,
  pairProject,
  suggest,
  type LabNode,
  type LabProject,
  type Mapping,
} from "./gns3";
import { downloadDocument } from "./document";
import projectsData from "./projectLabs.json";
import s from "./style.module.css";

type Project = { project_id: string; name: string; status: string };
const examples = new Map<string, LabProject>([
  ["arcade", sampleProject()],
  ["pair", pairProject()],
  ...Object.entries(projectsData).map(([id, project]): [string, LabProject] => [
    id,
    parseProject(project),
  ]),
]);
const firstProject =
  examples.get(new URLSearchParams(location.search).get("lab") ?? "") ??
  examples.get("arcade")!;
function origin(lab: LabProject): Source {
  return lab === examples.get("arcade") || lab === examples.get("pair")
    ? "Synthetic"
    : "GNS3 example";
}
type Source = "GNS3 example" | "Synthetic" | "Project file" | "Controller";
type Audit = { report: Report; label: string; job: string };
type Props = { visible: boolean; api: Api; demo: boolean; sites: Site[] };
function symbol(n: LabNode) {
  if (n.kind === "vpcs" || n.kind === "docker") return Monitor;
  if (n.kind === "ethernet_switch" || n.kind === "ethernet_hub") return Network;
  if (n.kind === "dynamips") return Router;
  return Server;
}
function layout(nodes: LabNode[]) {
  const xs = nodes.map((n) => n.x),
    ys = nodes.map((n) => n.y);
  const lowX = Math.min(...xs),
    lowY = Math.min(...ys);
  const width = Math.max(...xs) - lowX,
    height = Math.max(...ys) - lowY;
  const points = new Map<string, { x: number; y: number }>();
  for (const n of nodes) {
    const x = width ? 90 + (600 * (n.x - lowX)) / width : 390;
    let y = height ? 44 + (222 * (n.y - lowY)) / height : 155;
    while (
      [...points.values()].some(
        (p) => Math.abs(p.x - x) < 152 && Math.abs(p.y - y) < 80,
      )
    )
      y += 82;
    points.set(n.id, { x, y });
  }
  return {
    points,
    h: Math.max(310, ...[...points.values()].map((p) => p.y + 44)),
  };
}
function Diagram({
  lab,
  selected,
  pick,
}: {
  lab: LabProject;
  selected: string;
  pick: (id: string) => void;
}) {
  const { points, h } = useMemo(() => layout(lab.nodes), [lab.nodes]);
  const [zoom, setZoom] = useState(false);
  return (
    <div
      className={s.labMap}
      data-zoom={zoom}
      tabIndex={0}
      aria-label="Scrollable project topology"
    >
      <button className={s.mapZoom} onClick={() => setZoom(!zoom)}>
        {zoom ? (
          <>
            <ZoomOut /> Fit map
          </>
        ) : (
          <>
            <ZoomIn /> Enlarge
          </>
        )}
      </button>
      <svg role="group" aria-label="Imported wiring" viewBox={"0 0 780 " + h}>
        {lab.links.map((w) => {
          const a = points.get(w.a.id)!,
            b = points.get(w.b.id)!;
          return (
            <line
              key={w.id}
              x1={a.x}
              y1={a.y}
              x2={b.x}
              y2={b.y}
              stroke={
                w.a.id === selected || w.b.id === selected
                  ? "#39ceff"
                  : "#365570"
              }
              strokeWidth="2"
              strokeDasharray={w.suspended ? "5 5" : undefined}
            />
          );
        })}
        {lab.nodes.map((n) => {
          const p = points.get(n.id)!,
            Icon = symbol(n);
          return (
            <g
              key={n.id}
              role="button"
              tabIndex={0}
              aria-label={"Inspect " + n.name}
              aria-pressed={n.id === selected}
              onKeyDown={(e) => {
                if (e.key === "Enter" || e.key === " ") {
                  e.preventDefault();
                  pick(n.id);
                }
              }}
              onClick={() => pick(n.id)}
              transform={"translate(" + p.x + " " + p.y + ")"}
            >
              <title>{n.name}</title>
              <rect x="-71" y="-30" width="142" height="60" rx="5" />
              <Icon x="-60" y="-11" width="21" height="21" />
              <text x="-29" y="-3">
                {n.name.length > 12 ? n.name.slice(0, 11) + "…" : n.name}
              </text>
              <text x="-29" y="15">
                {n.kind.slice(0, 14)}
              </text>
            </g>
          );
        })}
      </svg>
    </div>
  );
}

export function LabWorkspace({ visible, api, demo, sites }: Props) {
  const input = useRef<HTMLInputElement>(null);
  const [lab, setLab] = useState<LabProject | undefined>(() =>
    demo ? firstProject : undefined,
  );
  const [source, setSource] = useState<Source>(
    demo ? origin(firstProject) : "Project file",
  );
  const [projects, setProjects] = useState<Project[]>();
  const [project, setProject] = useState<Project>();
  const [selected, pick] = useState("");
  const [busy, wait] = useState(false),
    [error, fail] = useState("");
  const [site, setSite] = useState(""),
    [jobs, setJobs] = useState<Job[]>([]);
  const [audit, setAudit] = useState<Audit>();
  const [map, setMap] = useState<Mapping>(new Map());
  const [when, setWhen] = useState(() => new Date().toISOString());
  const [history, remember] = useState<
    { lab: LabProject; source: Source; when: string; project?: Project }[]
  >([]);
  async function run(action: () => Promise<void>) {
    if (busy) return;
    wait(true);
    fail("");
    try {
      await action();
    } catch (e) {
      fail(explain(e));
    } finally {
      wait(false);
    }
  }
  function clearEvidence() {
    setAudit(undefined);
    setMap(new Map());
    setJobs([]);
    setSite("");
  }
  function load(
    next: LabProject,
    kind: Source,
    remote?: Project,
    timestamp = new Date().toISOString(),
  ) {
    if (lab)
      remember((items) =>
        [
          { lab, source, when, project },
          ...items.filter(
            (item) => item.when !== timestamp && item.when !== when,
          ),
        ].slice(0, 5),
      );
    setLab(next);
    setSource(kind);
    setProject(remote);
    pick(next.nodes[0]?.id ?? "");
    setWhen(timestamp);
    clearEvidence();
  }
  async function importFile(file: File) {
    if (file.size > fileLimit)
      throw Error("Choose an uncompressed .gns3 project smaller than 4 MiB.");
    let raw: unknown;
    try {
      raw = JSON.parse(await file.text());
    } catch {
      throw Error(
        "Open the project’s .gns3 JSON file. Extract portable archives first.",
      );
    }
    load(parseProject(raw), "Project file");
  }
  async function list() {
    const rows = await api.json<Project[]>("gns3/projects");
    setProjects(rows);
  }
  async function fetchProject(p: Project) {
    const topology = await api.json(
      "gns3/projects/" + encodeURIComponent(p.project_id),
    );
    load(parseProject({ name: p.name, topology }, true), "Controller", p);
  }
  function attach(report: Report, label: string, job: string) {
    if (!lab || !report.graph || !Array.isArray(report.devices))
      throw Error("Missing report evidence.");
    setMap(
      suggest(
        lab.nodes,
        report.devices.map((d) => d.id),
      ),
    );
    setAudit({ report, label, job });
  }
  async function chooseSite(id: string) {
    clearEvidence();
    setSite(id);
    if (!id) return;
    if (demo) {
      const fixture = (await import("./demo")).loadLab(id);
      if (!fixture.report)
        throw Error("This lab has no saved audit. Choose another site.");
      attach(fixture.report, sites.find((v) => v.id === id)!.name, "synthetic");
    } else {
      const rows = await api.list<Job>(
        "sites/" + id + "/jobs",
        new AbortController().signal,
      );
      setJobs(rows.filter(readable));
    }
  }
  async function chooseJob(id: string) {
    setAudit(undefined);
    setMap(new Map());
    if (!id) return;
    const item = await api.json<Saved>(
      "jobs/" + id + "/report?site=" + site + "&format=json",
    );
    if (item.site_id !== site || item.id !== id || !item.report)
      throw Error("Audit does not match the selected job and site.");
    attach(item.report, sites.find((v) => v.id === site)!.name, id);
  }
  const chosen = lab?.nodes.find((n) => n.id === selected) ?? lab?.nodes[0];
  const names = new Map(lab?.nodes.map((n) => [n.id, n.name]));
  const { rows, extra } = useMemo(
    () => reviewWiring(lab?.links ?? [], map, audit?.report),
    [lab, map, audit],
  );
  const review = useRef<HTMLDivElement>(null);
  if (!visible) return null;
  return (
    <div className={s.lab}>
      <div className={s.labTools}>
        <h1>GNS3 labs</h1>
        <input
          type="file"
          ref={input}
          hidden
          accept=".gns3,.json"
          aria-label="GNS3 project file"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) void run(() => importFile(file));
          }}
        />
        {demo ? (
          <select
            className={s.labPicker}
            aria-label="Demo project"
            disabled={busy}
            value={[...examples].find(([, v]) => v === lab)?.[0] ?? ""}
            onChange={(e) => {
              const next = examples.get(e.target.value);
              if (next) {
                fail("");
                load(next, origin(next));
              }
            }}
          >
            <option disabled value="">
              Choose a demo project
            </option>
            {(["Synthetic", "GNS3 example"] as const).map((type) => (
              <optgroup
                key={type}
                label={
                  type === "Synthetic" ? "Synthetic audits" : "GNS3 projects"
                }
              >
                {[...examples]
                  .filter(([, v]) => origin(v) === type)
                  .map(([id, v]) => (
                    <option key={id} value={id}>
                      {v.name}
                    </option>
                  ))}
              </optgroup>
            ))}
          </select>
        ) : (
          <button disabled={busy} onClick={() => run(list)}>
            <Plug />
            List projects
          </button>
        )}
        {lab && !busy && (
          <TeamPreview
            scope={"lab/" + (project?.project_id ?? when) + "/" + site}
            snapshot={() => teamSnapshot(audit?.report, { lab, rows })}
          />
        )}
        <button
          className={s.primary}
          disabled={busy}
          onClick={() => input.current?.click()}
        >
          <FileUp />
          Import .gns3
        </button>
      </div>
      {busy && <p role="status">Loading lab data…</p>}
      {error && <p role="alert">{error}</p>}
      {projects && (
        <section className={s.labTools}>
          <label>
            Controller project
            <select
              disabled={busy}
              value={project?.project_id ?? ""}
              onChange={(e) => {
                const p = projects.find((p) => p.project_id === e.target.value);
                if (p) void run(() => fetchProject(p));
              }}
            >
              <option value="" disabled>
                Choose an open project
              </option>
              {projects.map((p) => (
                <option
                  key={p.project_id}
                  value={p.project_id}
                  disabled={p.status === "closed"}
                >
                  {p.name} · {p.status || "unknown"}
                </option>
              ))}
            </select>
          </label>
          {project && (
            <button
              disabled={busy}
              onClick={() => run(() => fetchProject(project))}
            >
              <RefreshCw />
              Refresh wiring
            </button>
          )}
          {!projects.length && (
            <p>No projects returned. Check your controller permissions.</p>
          )}
        </section>
      )}
      {!lab ? (
        <section className={s.firstSite}>
          <Network />
          <h2>Bring your lab into NULLTRACE</h2>
          <p>
            Import an uncompressed .gns3 project to inspect the wiring locally.
            To use a controller, set NULLTRACE_GNS3_URL before starting
            NULLTRACE and choose List projects.
          </p>
          <p>
            Projects stay in this tab. No devices are started, changed or
            contacted.
          </p>
          <a
            className={s.link}
            href="?demo=1#gns3"
            target="_blank"
            rel="noopener noreferrer"
          >
            Explore the sample lab ↗
          </a>
        </section>
      ) : (
        <>
          <section>
            <header>
              <h2>
                <Network />
                {lab.name}
              </h2>
              <small className={s.labMeta}>
                {source} · {lab.nodes.length} nodes · {lab.links.length} cables
              </small>{" "}
              {history.length > 0 && (
                <div className={s.labHistory}>
                  <label>
                    <History />
                    <select
                      aria-label="Recent wiring"
                      disabled={busy}
                      value=""
                      onChange={(e) => {
                        const item = history[Number(e.target.value)];
                        if (item) {
                          fail("");
                          load(item.lab, item.source, item.project, item.when);
                        }
                      }}
                    >
                      <option value="" disabled>
                        History ({history.length})
                      </option>
                      {history.map((item, i) => (
                        <option key={i} value={i}>
                          {item.lab.name} · {date(item.when)} · {item.source}
                        </option>
                      ))}
                    </select>
                  </label>
                  <button
                    className={s.link}
                    disabled={busy}
                    onClick={() => remember([])}
                  >
                    Clear history
                  </button>
                </div>
              )}
              {demo &&
                !audit &&
                source === "Synthetic" &&
                lab.name === "Arcade Lab" && (
                  <button
                    disabled={busy}
                    onClick={() => run(() => chooseSite("arcade"))}
                  >
                    Compare Arcade Lab
                  </button>
                )}
            </header>
            {chosen ? (
              <div className={s.labGrid}>
                <Diagram lab={lab} selected={chosen.id} pick={pick} />
                <div className={s.labPanel}>
                  <label>
                    <small>NODE INSPECTOR</small>
                    <select
                      aria-label="Node"
                      value={chosen.id}
                      onChange={(e) => pick(e.target.value)}
                    >
                      {lab.nodes.map((n) => (
                        <option key={n.id} value={n.id}>
                          {n.name}
                        </option>
                      ))}
                    </select>
                  </label>
                  <div className={s.labFacts}>
                    <b>{chosen.kind}</b>
                    <small>
                      {source === "Controller"
                        ? chosen.status
                        : "Runtime unknown"}
                    </small>
                  </div>
                  {audit && (
                    <label>
                      Audit device
                      <select
                        value={map.get(chosen.id) ?? ""}
                        onChange={(e) => {
                          const next = new Map(map);
                          if (e.target.value)
                            next.set(chosen.id, e.target.value);
                          else next.delete(chosen.id);
                          setMap(next);
                        }}
                      >
                        <option value="">Unmapped</option>
                        {audit.report.devices.map((d) => (
                          <option
                            key={d.id}
                            disabled={
                              map.get(chosen.id) !== d.id &&
                              [...map.values()].includes(d.id)
                            }
                          >
                            {d.id}
                          </option>
                        ))}
                      </select>
                    </label>
                  )}
                  <small>ATTACHED PORTS</small>
                  {lab.links
                    .filter((w) => [w.a.id, w.b.id].includes(chosen.id))
                    .map((w) => {
                      const [here, peer] =
                        w.a.id === chosen.id ? [w.a, w.b] : [w.b, w.a];
                      return (
                        <button key={w.id} onClick={() => pick(peer.id)}>
                          <Cable />
                          <span>
                            {portName(here)}
                            <small>
                              {names.get(peer.id)} · {portName(peer)}
                              {w.suspended ? " · Suspended" : ""}
                            </small>
                          </span>
                          <ChevronRight />
                        </button>
                      );
                    })}
                  {!lab.links.some((w) =>
                    [w.a.id, w.b.id].includes(chosen.id),
                  ) && (
                    <p>
                      <Unplug /> No cables attached.
                    </p>
                  )}
                </div>
              </div>
            ) : (
              <p>This project has no nodes.</p>
            )}
          </section>
          <section>
            <header>
              <h2>
                <Cable />
                Wiring and evidence
              </h2>
              <button
                className={s.link}
                onClick={() =>
                  downloadDocument(review.current!, "nulltrace-lab")
                }
              >
                <Download />
                Save review
              </button>
            </header>
            <div className={s.labTools}>
              <label>
                {demo ? "Synthetic audit" : "Evidence site"}
                <select
                  value={site}
                  disabled={busy}
                  onChange={(e) => run(() => chooseSite(e.target.value))}
                >
                  <option value="">Wiring only</option>
                  {sites
                    .filter(
                      (v) =>
                        !demo ||
                        (v.id !== "empty" &&
                          (source !== "Synthetic" ||
                            (v.id === "arcade") ===
                              (lab === examples.get("arcade")))),
                    )
                    .map((v) => (
                      <option value={v.id} key={v.id}>
                        {v.name}
                      </option>
                    ))}
                </select>
              </label>
              {!demo && site && jobs.length > 0 && (
                <label>
                  Saved job
                  <select
                    disabled={busy}
                    value={audit?.job ?? ""}
                    onChange={(e) => run(() => chooseJob(e.target.value))}
                  >
                    <option value="">Choose a saved audit</option>
                    {jobs.map((j) => (
                      <option key={j.id} value={j.id}>
                        {date(j.created_at)} · {j.kind} · {j.id.slice(0, 8)}
                      </option>
                    ))}
                  </select>
                </label>
              )}
              {!demo && !busy && site && !jobs.length && (
                <p>No readable audits for this site.</p>
              )}
            </div>
            <div className={s.labReview} ref={review}>
              <small>
                {source} · {lab.name} · {date(when)}
              </small>
              {audit ? (
                <>
                  <p>
                    {audit.label} · {audit.job} · {audit.report.source_kind} ·{" "}
                    {map.size} mapped nodes ·{" "}
                    {rows.filter((r) => r.link).length} observed{" "}
                    {rows.filter((r) => r.link).length === 1
                      ? "cable"
                      : "cables"}
                  </p>
                  <p>
                    Exact names are mapped automatically. Check device mappings
                    in the inspector. Only reciprocal observations with matching
                    port labels show findings.
                  </p>
                </>
              ) : (
                <p>
                  Wiring only. Select an audit to compare observed ports and
                  VLAN findings.
                </p>
              )}
              {rows.length > 0 && (
                <div className={s.cableHead}>
                  <span>Endpoint A</span>
                  <span>Endpoint B</span>
                  <span>{audit ? "Evidence" : "Wiring"}</span>
                </div>
              )}
              {rows.map(({ w, state, link }) => (
                <article key={w.id}>
                  <div>
                    <strong>
                      {names.get(w.a.id)} · {portName(w.a)}
                    </strong>
                    {map.get(w.a.id) !== names.get(w.a.id) && (
                      <small>{map.get(w.a.id)}</small>
                    )}
                  </div>
                  <div>
                    <strong>
                      {names.get(w.b.id)} · {portName(w.b)}
                    </strong>
                    {map.get(w.b.id) !== names.get(w.b.id) && (
                      <small>{map.get(w.b.id)}</small>
                    )}
                  </div>
                  <b data-idle={!audit && !w.suspended} data-verified={!!link}>
                    {audit
                      ? (w.suspended ? "Suspended · " : "") + state
                      : w.suspended
                        ? "Suspended"
                        : "Planned"}
                  </b>
                  {link &&
                    audit?.report.findings
                      ?.filter((f) => f.link_id === link.id)
                      .map((f) => (
                        <small key={f.id}>
                          <b data-tone={f.outcome}>{f.outcome}</b> · {f.rule_id}{" "}
                          · {f.summary}
                        </small>
                      ))}
                </article>
              ))}
              {!rows.length && <p>No cables in the imported project.</p>}
              {extra.length > 0 && (
                <>
                  <h3>Other confirmed connections in the audit</h3>
                  <p>
                    These observations between mapped devices have no matching
                    pair of project port labels.
                  </p>
                  {extra.map((l) => (
                    <article key={l.id}>
                      <strong>
                        {l.a.device_id} · {l.a.interface}
                      </strong>
                      <strong>
                        {l.b.device_id} · {l.b.interface}
                      </strong>
                      <b>Review</b>
                    </article>
                  ))}
                </>
              )}
            </div>
          </section>
          <p>
            Read-only · Changing wiring clears mappings. The last five views
            stay in this tab until you disconnect or reload. Save a review to
            keep a copy.
          </p>
        </>
      )}
    </div>
  );
}
