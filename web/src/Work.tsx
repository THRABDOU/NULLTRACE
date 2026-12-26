import { useRef, useState, type ReactNode } from "react";
import { ChevronRight, Plus, History, Search } from "lucide-react";
import {
  active,
  date,
  explain,
  readable,
  type Device,
  type Job,
  type Api,
  type Check,
} from "./model";
import { tcpVerdict, utc } from "./measurements";
import { Drawer } from "./Evidence";
import s from "./style.module.css";

export function Submit({
  children,
  label,
  action,
}: {
  children: ReactNode;
  label: string;
  action: (data: FormData) => Promise<void>;
}) {
  const [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  return (
    <form
      method="post"
      onSubmit={async (e) => {
        e.preventDefault();
        if (busy) return;
        setBusy(true);
        setError("");
        try {
          await action(new FormData(e.currentTarget));
        } catch (e) {
          setError(explain(e));
        } finally {
          setBusy(false);
        }
      }}
    >
      <fieldset disabled={busy}>{children}</fieldset>
      {error && <p role="alert">{error}</p>}
      <button className={s.primary} disabled={busy}>
        {busy ? "Working…" : label}
      </button>
    </form>
  );
}
type Context = { api: Api; site: string; demo: boolean; refresh: () => void };
export function Inventory({
  devices,
  api,
  site,
  demo,
  refresh,
  jobs,
}: { devices: Device[]; jobs: Job[] } & Context) {
  const search = useRef<HTMLInputElement>(null);
  const [query, set] = useState(""),
    [adding, add] = useState(false);
  const results = devices.filter((d) =>
    [d.id, d.address, d.vendor, d.topology_name]
      .join(" ")
      .toLowerCase()
      .includes(query.toLowerCase()),
  );
  const discovered = jobs.filter((j) => j.kind === "discovery");
  return (
    <>
      <section>
        <header>
          <h2>Device inventory</h2>
          {!demo && (
            <button onClick={() => add(true)}>
              <Plus />
              Add device
            </button>
          )}
        </header>
        <label className={s.search}>
          <Search />
          <input
            ref={search}
            aria-label="Search inventory"
            placeholder="Search inventory"
            value={query}
            onChange={(e) => set(e.target.value)}
          />
        </label>
        {!devices.length ? (
          <p role="status">
            {demo
              ? "This synthetic site has no devices. Choose a different training lab to explore its inventory."
              : "No devices in this site yet. Choose Add device to register an authorized address within the site scope."}
          </p>
        ) : (
          !results.length && (
            <p role="status">
              No devices match your search.{" "}
              <button
                className={s.link}
                onClick={() => {
                  set("");
                  search.current?.focus();
                }}
              >
                Clear search
              </button>
            </p>
          )
        )}
        {results.map((d) => (
          <article key={d.id}>
            <strong>
              {d.id} {d.topology_name}
            </strong>
            <p>
              {d.address} · port {d.port} · {d.vendor}
            </p>
          </article>
        ))}
        {adding && (
          <Drawer title="Manual inventory" close={() => add(false)}>
            <Submit
              label="Add device"
              action={async (data) => {
                await api.json("sites/" + site + "/devices", undefined, {
                  id: data.get("id"),
                  address: data.get("address"),
                  port: Number(data.get("port")),
                  vendor: "unverified",
                });
                add(false);
                set("");
                refresh();
              }}
            >
              <p>
                Only add an authorized address in the site scope. New entries
                are unverified.
              </p>
              <label>
                Device ID
                <input required name="id" maxLength={64} />
              </label>
              <label>
                IP address
                <input required name="address" />
              </label>
              <label>
                Port
                <input
                  required
                  name="port"
                  type="number"
                  min="1"
                  max="65535"
                  defaultValue="22"
                />
              </label>
            </Submit>
          </Drawer>
        )}
      </section>
      <section>
        <header>
          <h2>Discovery results</h2>
        </header>
        {discovered.length ? (
          <Jobs
            jobs={discovered}
            {...{ api, site, demo, refresh }}
            open={() => {}}
          />
        ) : (
          <p>No stored discovery jobs.</p>
        )}
      </section>
    </>
  );
}
export function Jobs({
  jobs,
  api,
  site,
  demo,
  refresh,
  open,
}: { jobs: Job[]; open: (id: string) => void } & Context) {
  const [detail, set] = useState<{
    job: Job;
    checks?: Check[];
    limitations?: string[];
    cancel_requested?: boolean;
  }>();
  const listed = jobs.find((j) => j.id === detail?.job.id);
  const current =
    detail && active(detail.job) ? (listed ?? detail.job) : detail?.job;
  const [error, fail] = useState("");
  const [busy, wait] = useState(false);
  async function show(job: Job) {
    if (readable(job)) {
      open(job.id);
      return;
    }
    fail("");
    wait(true);
    try {
      const result = await api.json<{
        status: string;
        cancel_requested: boolean;
        discovery?: { checks: Check[]; limitations: string[] };
      }>("jobs/" + job.id + "?site=" + site);
      set({
        job: { ...job, status: result.status ?? job.status },
        ...result.discovery,
        cancel_requested: result.cancel_requested,
      });
    } catch (e) {
      fail(explain(e));
    } finally {
      wait(false);
    }
  }
  return (
    <>
      {busy && <p role="status">Loading job…</p>}
      {error && <p role="alert">{error}</p>}
      {!jobs.length && <p>No recorded jobs.</p>}
      {jobs.map((j) => (
        <button
          className={s.row}
          disabled={busy}
          key={j.id}
          onClick={() => show(j)}
        >
          <History />
          <div>
            <strong>
              {j.kind} · {j.source_kind}
            </strong>
            <small>
              {date(j.created_at)} · {j.id}
            </small>
          </div>
          <b data-tone={j.status}>{j.status}</b>
          <ChevronRight />
        </button>
      ))}
      {detail && current && (
        <Drawer title="Job details" close={() => set(undefined)}>
          <code>{detail.job.id}</code>
          <p role="status">
            {current.status === "canceled"
              ? "Job canceled. Any work completed before cancellation may still be available."
              : current.status}
          </p>
          {readable(current) && (
            <button
              className={s.primary}
              onClick={() => {
                set(undefined);
                open(current.id);
              }}
            >
              Open report
            </button>
          )}
          {detail.limitations?.map((x) => (
            <p key={x}>{x}</p>
          ))}
          {detail.job.kind === "discovery" && !detail.checks?.length && (
            <p>No discovery evidence available.</p>
          )}
          {detail.checks?.map((c, i) => (
            <article key={i}>
              {c.target.address} · port {c.target.port}
              <p>
                TCP · {utc(c.observed_at)} · {c.status}
              </p>
              <p>{tcpVerdict(c)}</p>
            </article>
          ))}
          {!demo &&
            active(current) &&
            (detail.cancel_requested ? (
              <p role="status">
                Cancellation requested. Waiting for the job to stop.
              </p>
            ) : (
              <Submit
                label="Request cancellation"
                action={async () => {
                  await api.json(
                    "jobs/" + detail.job.id + "/cancel?site=" + site,
                    undefined,
                    {},
                  );
                  set((previous) =>
                    previous?.job.id === current.id
                      ? { ...previous, cancel_requested: true }
                      : previous,
                  );
                  refresh();
                }}
              >
                <p>Completed work may be retained.</p>
              </Submit>
            ))}
        </Drawer>
      )}
    </>
  );
}
