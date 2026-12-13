import { useRef, useState } from "react";
import { Download } from "lucide-react";
import { Diagnosis } from "./Evidence";
import { Capture } from "./Capture";
import { Submit } from "./Work";
import { type Api, type Saved, type Check, type Job, save } from "./model";
import {
  utc,
  validatePing,
  pingVerdict,
  tcpVerdict,
  type Ping,
} from "./measurements";
import { downloadDocument } from "./document";
import { endpoint, explainFinding, ranges } from "./diagnosis";
import s from "./style.module.css";

type TCP = { id: string; checks: Check[]; limitations: string[] };
function PingInput({ attach }: { attach: (value: Ping) => void }) {
  return (
    <Submit
      label="Attach recorded result"
      action={async (data) => {
        const val = (key: string) => String(data.get(key));
        const ping = validatePing({
          source: val("source"),
          target: val("target"),
          at: val("time") + "Z",
          sent: Number(val("sent")),
          received: Number(val("received")),
          timeout: Number(val("timeout")),
          synthetic: false,
        });
        attach(ping);
      }}
    >
      <p>
        Enter an existing authorized test. Nothing is sent. Use UTC and the
        timeout applied to each request.
      </p>
      <div className={s.inputGrid}>
        <label>
          Source IP
          <input name="source" maxLength={45} required />
        </label>
        <label>
          Destination IP
          <input name="target" maxLength={45} required />
        </label>
        <label>
          Test started (UTC)
          <input name="time" type="datetime-local" step="1" required />
        </label>
        <label>
          Timeout (ms)
          <input name="timeout" type="number" min={1} max={60000} required />
        </label>
        <label>
          Requests sent
          <input name="sent" type="number" min={1} max={100000} required />
        </label>
        <label>
          Replies received
          <input name="received" type="number" min={0} max={100000} required />
        </label>
      </div>
    </Submit>
  );
}

export function EngineeringReport({
  saved,
  api,
  jobs,
  demo,
  example,
}: {
  saved: Saved;
  api: Api;
  jobs: Job[];
  demo: boolean;
  example?: Ping;
}) {
  const doc = useRef<HTMLDivElement>(null);
  const [ping, attach] = useState(example);
  const [tcp, select] = useState<TCP>();
  const [editing, edit] = useState(false);
  const [format, choose] = useState("html");
  const { report } = saved;
  const findings = report.findings ?? [];
  const failures = findings.filter((f) => f.outcome === "FAIL");
  const links = report.graph.links ?? [];
  const index = new Map(links.map((l) => [l.id, l]));
  const discovery = jobs.filter(
    (j) =>
      j.kind === "discovery" &&
      ["completed", "partial", "canceled"].includes(j.status),
  );
  const synthetic = report.source_kind === "synthetic_fixture";
  const order = ["FAIL", "UNKNOWN", "EXCEPTED", "PASS"];
  const sorted = [...findings].sort(
    (a, b) => order.indexOf(a.outcome) - order.indexOf(b.outcome),
  );
  const filename = "nulltrace-" + saved.id;
  const job = jobs.find((j) => j.id === saved.id);
  return (
    <>
      <div className={s.reportTools}>
        <div className={s.toolLine}>
          <label>
            File format
            <select value={format} onChange={(e) => choose(e.target.value)}>
              <option value="html">Engineering report · HTML</option>
              <option value="json">Original audit · JSON</option>
            </select>
          </label>
          <button
            className={s.primary}
            onClick={() => {
              if (format === "html") downloadDocument(doc.current!, filename);
              else
                save(
                  new Blob([JSON.stringify(saved, null, 2)], {
                    type: "application/json",
                  }),
                  filename + ".json",
                );
            }}
          >
            <Download />
            Download
          </button>
        </div>
        <small>
          {format === "html"
            ? "Includes the evidence below. Open the downloaded file to print or save as PDF."
            : "Original audit only. Attached connectivity tests are excluded."}
        </small>
        {!demo && !synthetic && (
          <>
            <p>
              Optional evidence stays in this preview and its HTML download.
              Closing clears it from memory.
            </p>
            <div className={s.toolLine}>
              <button onClick={() => edit(!editing)}>
                {editing ? "Cancel entry" : "Add recorded ping"}
              </button>
              {ping && (
                <button onClick={() => attach(undefined)}>Remove ping</button>
              )}
              {tcp && (
                <button onClick={() => select(undefined)}>
                  Remove TCP results
                </button>
              )}
            </div>
            {editing && (
              <PingInput
                attach={(p) => {
                  attach(p);
                  edit(false);
                }}
              />
            )}
            {!!discovery.length && (
              <Submit
                label="Include saved TCP checks"
                action={async (form) => {
                  const id = String(form.get("job"));
                  const res = await api.json<{
                    id: string;
                    site_id: string;
                    discovery?: { checks: Check[]; limitations: string[] };
                  }>("jobs/" + id + "?site=" + saved.site_id);
                  if (
                    res.id !== id ||
                    res.site_id !== saved.site_id ||
                    !res.discovery?.checks?.length
                  )
                    throw Error("No matching discovery evidence available.");
                  select({ id, ...res.discovery });
                }}
              >
                <label>
                  Discovery job
                  <select name="job">
                    {discovery.map((j) => (
                      <option key={j.id} value={j.id}>
                        {utc(j.created_at)} · {j.id}
                      </option>
                    ))}
                  </select>
                </label>
              </Submit>
            )}
          </>
        )}
      </div>
      <div className={s.paper} ref={doc}>
        <small>
          NULLTRACE / {synthetic ? "SYNTHETIC REPORT" : report.source_kind} /{" "}
          {report.complete ? "COMPLETE" : "PARTIAL EVIDENCE"}
        </small>
        <h2>Network engineering report</h2>
        <p>
          Site {saved.site_id} · Job {saved.id} · {saved.status ?? job?.status}
        </p>
        <small>
          Job created {utc(saved.created_at ?? job?.created_at)} · Observation
          times follow each record.
        </small>
        <h3>Decision summary</h3>
        {report.description && <p>{report.description}</p>}
        {ping && (
          <p>
            <strong>
              {ping.synthetic ? "Synthetic ping" : "Operator-recorded ping"} ·{" "}
              {ping.source} → {ping.target}
            </strong>{" "}
            · {pingVerdict(ping)} See the test time and limits below.
          </p>
        )}
        <p>
          {report.devices?.length ?? 0} devices in the report · {links.length}{" "}
          observed links ·{" "}
          {links.filter((l) => l.status === "confirmed").length} confirmed by
          both ends
        </p>
        {findings.length ? (
          <>
            <p>
              {order.map((outcome) => (
                <b key={outcome} data-tone={outcome}>
                  {findings.filter((f) => f.outcome === outcome).length}{" "}
                  {outcome}{" "}
                </b>
              ))}
            </p>
            {failures.length ? (
              <ul>
                {failures.map((f) => (
                  <li key={f.id}>
                    {explainFinding(f, index.get(f.link_id)).result}
                  </li>
                ))}
              </ul>
            ) : (
              <p>
                No rule failures recorded. Check unresolved and excepted results
                before closing the investigation.
              </p>
            )}
          </>
        ) : (
          <p>
            No checks recorded. This report cannot establish a passing audit.
          </p>
        )}
        <p>
          Configuration observations alone cannot establish user reachability or
          the cause of a reported outage.
        </p>
        <h3>Connectivity evidence</h3>
        {!ping ? (
          <p>
            No ICMP ping result attached. Packet loss and ICMP reachability are
            unknown.
          </p>
        ) : (
          <article>
            <b data-tone={ping.received === ping.sent ? "PASS" : "UNKNOWN"}>
              {ping.synthetic ? "Synthetic example" : "Operator supplied"} ·
              ICMP
            </b>
            <h4>
              {ping.source} → {ping.target}
            </h4>
            <small>
              {utc(ping.at)} · {ping.timeout} ms timeout per request
            </small>
            <p>
              <strong>{pingVerdict(ping)}</strong>
            </p>
            <p>
              {ping.received === 0
                ? "No echo reply was recorded from this destination during the sample. A missing return path, ICMP policy, or an unavailable host can produce this result."
                : ping.received === ping.sent
                  ? "Every request received a reply during this sample. Application reachability remains untested."
                  : "Some replies returned. The sample alone cannot distinguish rate limiting from packet loss on the path."}
            </p>
            <p>
              {ping.synthetic
                ? "Illustrative data only. No packets were sent."
                : "The operator recorded these counts outside NULLTRACE."}{" "}
              The test does not identify which trunk carried these packets. No
              causal link to the VLAN findings has been established.
            </p>
          </article>
        )}
        {tcp ? (
          <>
            <h4>Management TCP checks · {tcp.id}</h4>
            {tcp.checks.map((c, i) => (
              <article key={i}>
                <strong>
                  TCP · {c.target.address} · port {c.target.port}
                </strong>
                <small>
                  Started {utc(c.observed_at)} · {c.status}
                </small>
                <p>{tcpVerdict(c)}</p>
              </article>
            ))}
            {tcp.limitations?.map((note) => (
              <p key={note}>{note}</p>
            ))}
          </>
        ) : (
          <p>No TCP discovery results attached.</p>
        )}
        <h3>Observed connections</h3>
        {links.length ? (
          links.map((l) => (
            <p key={l.id}>
              {endpoint(l.a)} ↔ {endpoint(l.b)} ·{" "}
              {l.status.replaceAll("_", " ")}
            </p>
          ))
        ) : (
          <p>No link records. The physical topology is unknown.</p>
        )}
        <h3>Coverage and limitations</h3>
        <ul>
          {report.limitations?.map((note) => (
            <li key={note}>{note}</li>
          ))}
          <li>
            Each finding applies to the captured endpoints and times only.
            Changes after capture are outside this report.
          </li>
        </ul>
        <h2>Findings and verification</h2>
        {sorted.map((f) => (
          <section key={f.id}>
            <Diagnosis report={report} f={f} edge={index.get(f.link_id)} />
          </section>
        ))}
        <h2>Device evidence register</h2>
        <p>
          Capture times are in UTC. A missing observation means the device state
          could not be established from this record.
        </p>
        {report.devices?.map((d) => (
          <details key={d.id}>
            <summary>
              {d.id} · {d.interfaces?.length ?? 0} captured interfaces
            </summary>
            {[d.trunks, d.neighbor_observation].map((o, i) =>
              o ? (
                <article key={i}>
                  <strong>
                    {o.command} · {o.completeness}
                  </strong>
                  <small>
                    {utc(o.observed_at)} · {o.id} · parser {o.parser_version}
                  </small>
                  {o.reason && <p>{o.reason}</p>}
                  {demo && <Capture record={o} />}
                </article>
              ) : (
                <p key={i}>Observation unavailable</p>
              ),
            )}
            {d.interfaces?.map((p) => (
              <p key={p.name}>
                <strong>{p.name}</strong> · {p.mode} · Native VLAN{" "}
                {p.native_vlan || "unknown"} · Allowed VLANs{" "}
                {p.allowed_vlans ? ranges(p.allowed_vlans) : "unknown"}
              </p>
            ))}
          </details>
        ))}
      </div>
    </>
  );
}
