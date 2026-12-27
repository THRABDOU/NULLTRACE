import { SharingProvider, standaloneSharing } from "./Sharing";
import { TeamPreview } from "./TeamPreview";
import { teamSnapshot } from "./team";
import { useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  Building2,
  FlaskConical,
  ChevronDown,
  Download,
  History,
  LayoutDashboard,
  Network,
  Plug,
  Power,
  RefreshCw,
  Server,
  ShieldAlert,
  Layers,
  TriangleAlert,
  CircleHelp,
  Cable,
  Play,
  Plus,
} from "lucide-react";
import "@fontsource-variable/space-grotesk";
import "@fontsource/ibm-plex-mono/latin-400.css";
import "@fontsource/oxanium/latin-600.css";
import { Counter } from "./Counter";
import {
  client,
  SessionExpired,
  readable,
  active,
  date,
  explain,
  type Site,
  type Api,
  type Catalog,
  type Saved,
} from "./model";
import { LabWorkspace } from "./LabWorkspace";
import { Drawer, Findings, Topology } from "./Evidence";
import { Scene } from "./Scene";
import { Guide } from "./Guide";
import { Inventory, Jobs, Submit } from "./Work";
import { Snapshots } from "./Snapshots";
import { EngineeringReport } from "./Report";
import type { Lab } from "./demo";
import { SampleContext, Capture } from "./Capture";
import s from "./style.module.css";

const query = new URLSearchParams(location.search);
const demo = query.get("demo") === "1";
const desktop = demo ? query.get("desktop") : null;

const demoSharing = desktop ? standaloneSharing(desktop) : undefined;

async function demoControl(action: "ping" | "exit") {
  const response = await fetch("/demo/" + action, {
    method: "POST",
    headers: { "X-Nulltrace-Demo": desktop! },
    redirect: "error",
    signal: AbortSignal.timeout(5000),
  });
  if (response.status !== 204) throw Error("Demo unavailable");
}
const nav = {
  Overview: LayoutDashboard,
  Inventory: Server,
  Topology: Network,
  Findings: ShieldAlert,
  Snapshots: Layers,
  Jobs: History,
};
type Tab = keyof typeof nav;
const brand = (
  <div className={s.brand}>
    <svg viewBox="0 0 40 40" fill="none" aria-hidden="true">
      <path d="M0 24H8V6L32 34V16H40" stroke="currentColor" strokeWidth="4" />
      <path d="M8 35V29M32 11V5" stroke="#148aff" strokeWidth="4" />
    </svg>
    <span>
      NULLTRACE<small>Trace the unseen.</small>
    </span>
  </div>
);
const sessionKey = "nulltrace.browser";
const resumeKey = "nulltrace.reconnect";
function tabSession(value?: string, key = sessionKey) {
  try {
    if (value === "") sessionStorage.removeItem(key);
    else if (value) sessionStorage.setItem(key, value);
    return sessionStorage.getItem(key) || "";
  } catch {
    return "";
  } // Private browsing can disable storage.
}

async function startDashboard() {
  let session = "";
  let message = "";
  if (location.pathname === "/launch") {
    const code = location.hash.slice(1);
    history.replaceState(null, "", demo ? "/?demo=1" : "/");
    if (!demo) {
      try {
        if (!/^[a-f0-9]{64}$/.test(code)) throw Error();
        const result = await client(code).json<{ session: string }>(
          "session",
          undefined,
          {},
        );
        session = result.session;
        tabSession("", resumeKey);
        tabSession(session);
      } catch {
        message =
          "This sign-in link expired or was already used. Relaunch NULLTRACE to sign in again.";
      }
    }
  } else if (!demo) session = tabSession();
  createRoot(document.getElementById("root")!).render(
    <App initial={session} message={message} />,
  );
}

function App({ initial, message }: { initial: string; message: string }) {
  const [demoState, setDemoState] = useState<"open" | "stopped" | "lost">(
    "open",
  );
  useEffect(() => {
    if (!desktop || demoState !== "open") return;
    let active = true;
    const ping = () => {
      void demoControl("ping").catch(() => {
        if (active) setDemoState("lost");
      });
    };
    ping();
    const timer = window.setInterval(ping, 30000);
    window.addEventListener("pageshow", ping);
    return () => {
      active = false;
      clearInterval(timer);
      window.removeEventListener("pageshow", ping);
    };
  }, [demoState]);
  async function exitDemo() {
    try {
      await demoControl("exit");
      setDemoState("stopped");
    } catch {
      setDemoState("lost");
    }
  }
  const [gns3, openLab] = useState(demo && location.hash === "#gns3");
  const [token, connect] = useState(initial);
  const [paused, pause] = useState(() =>
    demo || initial || message ? "" : tabSession(undefined, resumeKey),
  );
  const [automatic, setAutomatic] = useState(Boolean(initial || paused));
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState(message);

  const api = useMemo(() => client(token), [token]);
  const [sites, set] = useState<Site[]>(),
    [site, choose] = useState("");
  const [tab, go] = useState<Tab>("Overview"),
    [error, fail] = useState(""),
    [adding, add] = useState(false);
  const [version, retry] = useState(0);
  useEffect(() => {
    if (!demo && !token) return;
    const c = new AbortController();
    fail("");
    const load = demo
      ? import("./demo").then((m) => m.sites)
      : api.list<Site>("sites", c.signal);
    load
      .then((data) => {
        if (!c.signal.aborted) {
          set(data);
          choose(data[0]?.id || "");
        }
      })
      .catch((e) => {
        if (!c.signal.aborted) {
          if (automatic && e instanceof SessionExpired) {
            tabSession("");
            connect("");
            fail(
              "Your local session ended. Relaunch NULLTRACE to sign in again.",
            );
          } else fail(explain(e));
        }
      });
    return () => c.abort();
  }, [api, version, automatic]);

  async function disconnect() {
    if (busy) return;
    setBusy(true);
    let grant = "";
    try {
      if (automatic) {
        const result = await api.json<{ reconnect: string }>(
          "session/disconnect",
          undefined,
          {},
        );
        grant = result.reconnect;
        tabSession(grant, resumeKey);
      } else if (sites) {
        const state = await api.json<{ session: string }>("team");
        if (state.session)
          await api.json("team", undefined, {
            action: "stop",
            session: state.session,
          });
        grant = token;
      }
    } catch {
      tabSession("", resumeKey);
      setNotice(
        "This tab disconnected, but the server could not confirm revocation. Restart NULLTRACE before sharing this computer.",
      );
    } finally {
      tabSession("");
      pause(grant);
      connect("");
      set(undefined);
      choose("");
      go("Overview");
      openLab(false);
      add(false);
      fail("");
      setBusy(false);
    }
  }

  async function reconnect() {
    if (busy) return;
    setBusy(true);
    fail("");
    try {
      if (automatic) {
        const result = await client(paused).json<{ session: string }>(
          "session",
          undefined,
          {},
        );
        tabSession("", resumeKey);
        tabSession(result.session);
        connect(result.session);
      } else connect(paused);
      pause("");
    } catch (e) {
      if (e instanceof SessionExpired) {
        tabSession("", resumeKey);
        pause("");
        fail("This session ended. Relaunch NULLTRACE to sign in again.");
      } else
        fail(
          "Could not reach NULLTRACE. Check that it is running and try again.",
        );
    } finally {
      setBusy(false);
    }
  }

  async function signOut() {
    if (busy) return;
    setBusy(true);
    tabSession("", resumeKey);
    tabSession("");
    pause("");
    if (automatic) {
      try {
        await client(paused).json("session/end", undefined, {});
      } catch {
        fail(
          "This tab forgot its credentials, but the server could not confirm sign-out. Restart NULLTRACE before sharing this computer.",
        );
        setBusy(false);
        return;
      }
    }
    location.replace("/");
  }

  if (demoState !== "open")
    return (
      <main className={s.login}>
        <section>
          {brand}
          <h1>
            {demoState === "stopped" ? "Demo stopped" : "Demo disconnected"}
          </h1>
          <p>
            {demoState === "stopped"
              ? "You can close this tab. Open the NULLTRACE executable again to start a new demo."
              : "The local demo is unavailable. Reopen the NULLTRACE executable to start again."}
          </p>
        </section>
      </main>
    );
  if (!token && !demo)
    return (
      <main className={s.login}>
        <section>
          <Scene />
          {brand}
          <h1>
            Local dashboard<span>_</span>
          </h1>
          {(error || notice) && <p role="alert">{error || notice}</p>}
          {paused ? (
            <>
              <p>
                Disconnected. Connect to return to your saved sites and reports.
              </p>
              <div className={s.reconnect}>
                <button
                  type="button"
                  className={s.primary}
                  onClick={reconnect}
                  disabled={busy}
                >
                  Connect
                </button>
                <button type="button" onClick={signOut} disabled={busy}>
                  Sign out
                </button>
              </div>
            </>
          ) : (
            <>
              <p>
                Start NULLTRACE on this computer to open a signed-in dashboard.
                For a manual connection, enter your API token below.
              </p>
              <Submit
                label="Connect"
                action={async (data) => {
                  setAutomatic(false);
                  setNotice("");
                  connect(String(data.get("token")));
                }}
              >
                <label>
                  API token
                  <input
                    type="password"
                    name="token"
                    autoComplete="off"
                    required
                    pattern="[a-fA-F0-9]{64}"
                    title="64 hexadecimal characters"
                  />
                </label>
              </Submit>
            </>
          )}
          <a href="?demo=1">Explore synthetic demo →</a>
        </section>
      </main>
    );
  return (
    <>
      <div className={s.bar}>
        <div>
          {brand}
          <nav>
            {(Object.keys(nav) as Tab[]).map((t) => {
              const Icon = nav[t];
              return (
                <button
                  key={t}
                  aria-current={!gns3 && t === tab ? "page" : undefined}
                  onClick={() => {
                    openLab(false);
                    go(t);
                  }}
                >
                  <Icon />
                  {t}
                </button>
              );
            })}
            <button
              aria-current={gns3 ? "page" : undefined}
              onClick={() => openLab(true)}
            >
              <FlaskConical />
              GNS3
            </button>
          </nav>
          <b>● {demo ? "Demo mode" : "Local API"}</b>
          {desktop ? (
            <button type="button" className={s.exitDemo} onClick={exitDemo}>
              <Power />
              Exit demo
            </button>
          ) : (
            <a
              href="/"
              onClick={(e) => {
                if (!demo) {
                  e.preventDefault();
                  void disconnect();
                }
              }}
            >
              <Plug />
              {demo ? "Connect" : "Disconnect"}
            </a>
          )}
        </div>
      </div>
      <main>
        <SharingProvider api={demo ? demoSharing : api}>
          <div hidden={!gns3}>
            <LabWorkspace
              visible={gns3}
              api={api}
              demo={demo}
              sites={sites ?? []}
            />
          </div>
          {gns3 ? null : error ? (
            <p role="alert">
              {error} <button onClick={() => retry(version + 1)}>Retry</button>
            </p>
          ) : !sites ? (
            <p role="status">Loading sites…</p>
          ) : (
            <>
              <div className={s.heading}>
                {tab !== "Overview" || !site ? (
                  <h1>{tab}</h1>
                ) : (
                  <small className={s.siteLabel}>Site</small>
                )}
                {site && (
                  <label className={s.site}>
                    <Building2 />
                    <select
                      aria-label="Site"
                      value={site}
                      onChange={(e) => choose(e.target.value)}
                    >
                      {sites.map((v) => (
                        <option key={v.id} value={v.id}>
                          {v.name}
                        </option>
                      ))}
                    </select>
                    <ChevronDown />
                  </label>
                )}
                {!demo && site && (
                  <button onClick={() => add(true)} aria-label="Add site">
                    <Plus />
                  </button>
                )}
              </div>
              {adding && (
                <Drawer title="Add site" close={() => add(false)}>
                  <Submit
                    label="Create site"
                    action={async (d) => {
                      const v = await api.json<Site>("sites", undefined, {
                        name: d.get("name"),
                        scopes: String(d.get("scopes"))
                          .trim()
                          .split(/[ ,\n]+/),
                      });
                      set([...sites, v]);
                      choose(v.id);
                      add(false);
                    }}
                  >
                    <label>
                      Site name
                      <input name="name" required maxLength={64} />
                    </label>
                    <label>
                      Authorized scopes (comma-separated CIDRs)
                      <input
                        name="scopes"
                        required
                        placeholder="192.0.2.0/24"
                      />
                    </label>
                  </Submit>
                </Drawer>
              )}
              {site ? (
                <Workspace
                  key={site}
                  {...{ api, site, tab, go, sites, choose }}
                />
              ) : (
                <section className={s.firstSite}>
                  <Building2 aria-hidden="true" />
                  <h2>Set up your first site</h2>
                  <p>
                    Give the site a name and specify the network ranges you’re
                    authorized to manage. You can then add devices to its
                    inventory. Creating a site contacts no devices.
                  </p>
                  <div>
                    <button className={s.primary} onClick={() => add(true)}>
                      <Plus />
                      Add site
                    </button>
                    <a
                      className={s.link}
                      href="?demo=1"
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      Explore synthetic demo in a new tab ↗
                    </a>
                  </div>
                </section>
              )}
            </>
          )}
        </SharingProvider>
      </main>
    </>
  );
}
function Workspace({
  sites,
  choose,
  api,
  site,
  tab,
  go,
}: {
  sites: Site[];
  choose: (id: string) => void;
  api: Api;
  site: string;
  tab: Tab;
  go: (t: Tab) => void;
}) {
  const [catalog, set] = useState<Catalog>(),
    [saved, show] = useState<Saved>();
  const [error, fail] = useState(""),
    [missing, warn] = useState("");
  const [version, bump] = useState(0),
    [selected, pick] = useState("");
  const [modal, open] = useState("");
  const [lab, setLab] = useState<Lab>();
  const refresh = () => bump((v) => v + 1);
  useEffect(() => {
    const c = new AbortController();
    const signal = c.signal;
    let timer: number | undefined;
    async function load() {
      try {
        fail("");
        const fixture = demo
          ? (await import("./demo")).loadLab(site)
          : undefined;
        const data = fixture?.catalog ?? (await api.catalog(site, signal));
        if (signal.aborted) return;
        setLab(fixture);
        set(data);
        if (data.jobs.some(active)) timer = window.setTimeout(load, 2500);
        const id = selected || data.jobs.find(readable)?.id;
        if (!id) {
          show(undefined);
          return;
        }
        try {
          const res = fixture
            ? { id, site_id: site, report: fixture.report }
            : await api.json<Saved>(
                "jobs/" + id + "/report?site=" + site + "&format=json",
                signal,
              );
          if (res.site_id !== site || res.id !== id || !res.report?.graph)
            throw Error("Report unavailable for this site.");
          if (!signal.aborted) {
            show({ ...res, report: res.report });
            warn("");
          }
        } catch (e) {
          if (!signal.aborted) {
            show(undefined);
            warn(explain(e));
          }
        }
      } catch (e) {
        if (!signal.aborted) fail(explain(e));
      }
    }
    show(undefined);
    warn("");
    load();
    return () => {
      c.abort();
      clearTimeout(timer);
    };
  }, [api, site, version, selected]);
  if (error)
    return (
      <p role="alert">
        {error} <button onClick={refresh}>Retry</button>
      </p>
    );
  if (!catalog) return <p role="status">Loading inventory and jobs…</p>;
  const { devices, jobs, snapshots } = catalog;
  const context = { api, site, demo, refresh };
  const report = saved?.report;
  const selectedJob = jobs.find((j) => j.id === saved?.id);
  const sources = jobs.filter(
    (j) => readable(j) && ["legacy", "collection"].includes(j.kind),
  );
  const running = jobs.find(active);
  const findings = report?.findings ?? [];
  const metrics = [
    { label: "Devices", n: devices.length, Icon: Server },
    {
      label: "Observed links",
      n: report?.graph.links?.length ?? (report ? 0 : "—"),
      Icon: Cable,
    },
    {
      label: "Failed checks",
      n: findings.length
        ? findings.filter((f) => f.outcome === "FAIL").length
        : "—",
      Icon: TriangleAlert,
    },
    {
      label: "Unknown",
      n: findings.length
        ? findings.filter((f) => f.outcome === "UNKNOWN").length
        : "—",
      Icon: CircleHelp,
    },
  ];
  const overview = tab === "Overview";
  const metadata = report && (
    <div className={s.meta}>
      {demo && site !== "arcade" && (overview || tab === "Findings") && (
        <button className={s.link} onClick={() => open("Command output")}>
          Inspect command output
        </button>
      )}
      <span>
        <History />
        {selected ? "Selected" : "Latest"} {selectedJob?.kind} ·{" "}
        {selectedJob && date(selectedJob.created_at)} ·{" "}
        {demo ? "Synthetic" : report.source_kind}
      </span>
      {selected && (
        <button className={s.link} onClick={() => pick("")}>
          Show latest
        </button>
      )}
      {(!report.complete || report.limitations?.length > 0) && (
        <details>
          <summary>
            {report.complete ? "Limitations" : "Partial evidence"}
          </summary>
          {report.limitations?.join(" ") ||
            "Incomplete results are inconclusive."}
        </details>
      )}
    </div>
  );
  return (
    <SampleContext.Provider value={lab?.rows}>
      <div className={s.actions}>
        {!demo && (
          <button aria-label="Refresh data" onClick={refresh}>
            <RefreshCw />
          </button>
        )}
        {!demo && sources.length > 0 && (
          <button disabled={!!running} onClick={() => open("Run audit")}>
            <Play />
            Run audit
          </button>
        )}
        {report && (overview || tab === "Topology") && (
          <TeamPreview
            scope={"site/" + site}
            snapshot={() => teamSnapshot(report)}
          />
        )}
        {saved && tab !== "Snapshots" && (
          <button className={s.primary} onClick={() => open("Export report")}>
            <Download />
            Export report
          </button>
        )}
      </div>
      {modal === "Training labs" && (
        <Drawer wide title={modal} close={() => open("")}>
          <p>
            Choose a synthetic investigation. Each lab runs offline with no
            device access.
          </p>
          <div className={s.labList}>
            {sites.map((v, i) => (
              <button
                key={v.id}
                aria-pressed={v.id === site}
                onClick={() => {
                  open("");
                  choose(v.id);
                  go("Overview");
                }}
              >
                <small>{String(i + 1).padStart(2, "0")}</small>
                <strong>{v.name}</strong>
                <span>
                  {v.description ??
                    (v.id === "arcade"
                      ? "Guided investigation with two snapshots and a sample ping."
                      : "An empty inventory with no saved audits.")}
                </span>
              </button>
            ))}
          </div>
        </Drawer>
      )}
      {modal === "Command output" && (
        <Drawer wide title={modal} close={() => open("")}>
          <p>
            Each command starts at line 1. Headings and blank lines count. These
            are synthetic training records.
          </p>
          {report?.devices.map((d) => (
            <article key={d.id}>
              <h3>{d.id}</h3>
              {[d.neighbor_observation, d.trunks].map((o) => (
                <div key={o.id}>
                  <Capture record={o} />
                  <small>
                    {o.completeness} {o.reason}
                  </small>
                </div>
              ))}
            </article>
          ))}
        </Drawer>
      )}
      {running && (
        <p role="status">
          {running.kind} · {running.status} · {running.id} · Polling every 2.5
          seconds
        </p>
      )}
      {(modal === "Run audit" || modal === "Export report") && (
        <Drawer
          wide={modal === "Export report"}
          title={modal}
          close={() => open("")}
        >
          {modal === "Run audit" ? (
            <Submit
              label="Run stored audit"
              action={async (d) => {
                await api.json("sites/" + site + "/audit", undefined, {
                  source_job: d.get("job"),
                });
                open("");
                pick("");
                refresh();
                go("Jobs");
              }}
            >
              <p>Recheck stored evidence only. No devices will be contacted.</p>
              <label>
                Source job
                <select name="job">
                  {sources.map((j) => (
                    <option key={j.id} value={j.id}>
                      {date(j.created_at)} · {j.id}
                    </option>
                  ))}
                </select>
              </label>
            </Submit>
          ) : (
            saved && (
              <EngineeringReport
                key={saved.id}
                saved={saved}
                api={api}
                jobs={jobs}
                demo={demo}
                example={lab?.ping}
              />
            )
          )}
        </Drawer>
      )}
      {overview && (
        <section className={s.hero}>
          <Scene />
          <div className={s.readout}>
            <h1>
              Network overview<span>_</span>
            </h1>
            <div className={s.metrics}>
              {metrics.map(({ label, n, Icon }) => (
                <div
                  key={label}
                  data-tone={
                    typeof n === "number" && n > 0
                      ? label === "Failed checks"
                        ? "FAIL"
                        : label === "Unknown"
                          ? "UNKNOWN"
                          : undefined
                      : undefined
                  }
                >
                  <Icon />
                  <Counter>{n}</Counter>
                  <small>{label}</small>
                </div>
              ))}
            </div>
            {metadata}
          </div>
        </section>
      )}{" "}
      <Guide
        tab={tab}
        go={go}
        example={demo && site === "arcade"}
        browse={demo ? () => open("Training labs") : undefined}
      />
      {tab === "Inventory" ? (
        <Inventory {...context} devices={devices} jobs={jobs} />
      ) : tab === "Snapshots" ? (
        <Snapshots
          {...context}
          snapshots={snapshots}
          saved={saved}
          demoDiff={lab?.diff}
        />
      ) : tab === "Jobs" ? (
        <section>
          <header>
            <h2>Investigations</h2>
          </header>
          <Jobs
            {...context}
            jobs={jobs}
            open={(id) => {
              pick(id);
              go("Overview");
            }}
          />
        </section>
      ) : (
        <>
          {missing ? (
            <p role="alert">
              {missing}{" "}
              {selected && (
                <button onClick={() => pick("")}>Show latest</button>
              )}{" "}
              <button onClick={refresh}>Retry report</button>
            </p>
          ) : !report ? (
            <p role="status">
              {selected || jobs.some(readable)
                ? "Loading report…"
                : "No saved audit evidence. Link and finding counts are unknown."}
              {!demo &&
                !selected &&
                !jobs.some(readable) &&
                !devices.length && (
                  <button className={s.link} onClick={() => go("Inventory")}>
                    Open inventory →
                  </button>
                )}
            </p>
          ) : (
            <>
              {!overview && metadata}
              <div className={overview ? s.grid : undefined}>
                {(overview || tab === "Topology") && (
                  <Topology
                    key={saved?.id}
                    report={report}
                    expand={overview ? () => go("Topology") : undefined}
                  />
                )}
                {(overview || tab === "Findings") && (
                  <Findings
                    key={"find-" + saved?.id}
                    report={report}
                    expand={overview ? () => go("Findings") : undefined}
                  />
                )}
              </div>
            </>
          )}
          {overview && (
            <section>
              <header>
                <h2>
                  <History />
                  Recent jobs
                </h2>
                <button className={s.link} onClick={() => go("Jobs")}>
                  All jobs →
                </button>
              </header>
              <Jobs
                {...context}
                jobs={jobs.slice(0, 3)}
                open={(id) => pick(id)}
              />
            </section>
          )}
        </>
      )}
    </SampleContext.Provider>
  );
}
void startDashboard();
