import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { QRCodeSVG } from "qrcode.react";
import { Radio, Copy, Users } from "lucide-react";
import { Drawer } from "./Evidence";
import type { TeamSnapshot } from "./team";
import { save, type Api } from "./model";
import s from "./style.module.css";

type SharingApi = Pick<Api, "json">;
export function standaloneSharing(instance: string): SharingApi {
  return {
    async json<T>(
      path: string,
      signal?: AbortSignal,
      body?: unknown,
    ): Promise<T> {
      if (path !== "team") throw Error("Invalid demo request.");
      const response = await fetch("/demo/team", {
        method: "POST",
        mode: "same-origin",
        redirect: "error",
        credentials: "omit",
        headers: {
          "Content-Type": "application/json",
          "X-Nulltrace-Demo": instance,
        },
        body: JSON.stringify(body ?? { action: "status" }),
        signal: signal
          ? AbortSignal.any([signal, AbortSignal.timeout(15000)])
          : AbortSignal.timeout(15000),
      });
      if (response.status === 409)
        throw Error("Session changed or full. Check the viewer list.");
      if (response.status === 503)
        throw Error(
          "Check the certificate and choose an available port on this computer.",
        );
      if (!response.ok)
        throw Error(
          "Check the network address and preview. Refresh the address list if your network changed.",
        );
      return response.json();
    },
  };
}
type Setup = {
  addresses: string[];
  directory: string;
  issue?: "missing" | "key" | "certificate";
  request?: string;
};
type State = {
  setup?: Setup;
  address: string;
  scope: string;
  session: string;
  revision: number;
  progress: string;
  expires: number;
  inviteUntil: number;
  link?: string;
  viewers: { id: string; approved: boolean }[];
};
type Controls = {
  state: State;
  busy: boolean;
  error: string;
  command: (
    action: string,
    options?: {
      snapshot?: TeamSnapshot & { progress: string };
      viewer?: string;
      ip?: string;
      port?: number;
      scope?: string;
    },
  ) => Promise<void>;
};
const Sharing = createContext<Controls | null>(null);

export function SharingProvider({
  api,
  children,
}: {
  api?: SharingApi;
  children: ReactNode;
}) {
  const [state, set] = useState<State>();
  const [busy, wait] = useState(false),
    [error, fail] = useState(""),
    [manage, open] = useState(false);
  const generation = useRef(0);
  useEffect(() => {
    if (!api || state?.setup) return;
    let done = false;
    const controller = new AbortController();
    let timer: number;
    async function poll() {
      const version = generation.current;
      try {
        const next = await api!.json<State>(
          "team",
          controller.signal,
          state?.session
            ? { action: "heartbeat", session: state.session }
            : undefined,
        );
        if (
          !done &&
          version === generation.current &&
          typeof next.address === "string"
        ) {
          set((old) => ({
            ...next,
            link:
              next.session &&
              next.session === old?.session &&
              next.inviteUntil === old.inviteUntil
                ? old.link
                : undefined,
          }));
          if (!next.session) open(false);
          if (!next.address) return;
          fail((e) => (e.startsWith("Lost contact") ? "" : e));
        }
      } catch {
        if (!done)
          fail(
            "Lost contact with the sharing service. Check the operator dashboard before leaving.",
          );
      }
      if (!done) timer = window.setTimeout(poll, state?.session ? 2000 : 10000);
    }
    void poll();
    return () => {
      done = true;
      controller.abort();
      clearTimeout(timer);
    };
  }, [api, state?.session, state?.setup]);
  async function command(action: string, options = {}) {
    if (!api || !state || busy) return;
    wait(true);
    fail("");
    generation.current++;
    try {
      const result = await api.json<State>("team", undefined, {
        action,
        session: state.session,
        ...options,
      });
      if (result.setup?.request)
        save(
          new Blob([result.setup.request], { type: "application/pkcs10" }),
          "nulltrace-team.csr",
        );
      set((old) => ({
        ...result,
        link:
          result.link ||
          (result.inviteUntil && result.session === old?.session
            ? old.link
            : undefined),
      }));
      if (!result.session) open(false);
    } catch (e) {
      fail(e instanceof Error ? e.message : "Sharing request failed.");
    } finally {
      generation.current++;
      wait(false);
    }
  }
  const viewers = state?.viewers ?? [];
  const count = viewers.filter((v) => v.approved).length;
  return (
    <Sharing.Provider value={state ? { state, busy, error, command } : null}>
      {state?.session && (
        <div className={s.shareBar}>
          <strong>
            <Radio /> Sharing on · {count} viewing · {viewers.length - count}{" "}
            waiting
          </strong>
          <button onClick={() => open(true)}>Manage viewers</button>
          <button disabled={busy} onClick={() => command("stop")}>
            Stop sharing
          </button>
          {error && <p role="alert">{error}</p>}
          {manage && (
            <Drawer title="Manage viewers" close={() => open(false)}>
              <SharingControls />
            </Drawer>
          )}
        </div>
      )}
      {children}
    </Sharing.Provider>
  );
}

function SharingSetup({ controls }: { controls: Controls }) {
  const {
    state: { setup },
    busy,
    error,
    command,
  } = controls;
  const [selected, select] = useState("");
  const [port, setPort] = useState("9443");
  const ip = setup?.addresses.includes(selected)
    ? selected
    : setup?.addresses.length === 1
      ? setup.addresses[0]
      : "";
  const valid =
    !!ip && /^\d+$/.test(port) && Number(port) >= 1024 && Number(port) <= 65535;
  return (
    <section className={s.shareControls}>
      <strong>Invite by QR code</strong>
      {error && <p role="alert">{error}</p>}
      {!setup ? (
        <>
          <p>
            Share this preview with approved viewers on the same network. Setup
            checks your computer without opening a port.
          </p>
          <button disabled={busy} onClick={() => command("setup")}>
            Set up QR sharing
          </button>
        </>
      ) : (
        <>
          {setup.addresses.length > 0 ? (
            <>
              <label>
                Private LAN address
                <select
                  value={ip}
                  disabled={busy}
                  onChange={(e) => {
                    select(e.target.value);
                    void command("setup");
                  }}
                >
                  <option value="" disabled>
                    Choose the address on your shared network
                  </option>
                  {setup.addresses.map((addr) => (
                    <option key={addr}>{addr}</option>
                  ))}
                </select>
              </label>
              <label>
                HTTPS port
                <input
                  type="number"
                  min="1024"
                  max="65535"
                  value={port}
                  onChange={(e) => setPort(e.target.value)}
                />
              </label>
              <small>
                Choose a trusted LAN. Both devices must trust the certificate
                for this IP.
              </small>
              <details
                className={s.shareSetup}
                open={!!setup.request || !!setup.issue}
              >
                <summary>How to get a certificate</summary>
                <ol>
                  <li>
                    Download a certificate request. NULLTRACE creates a local
                    key if needed. Keep <code>team-key.pem</code> private.
                  </li>
                  <li>
                    Send only <code>nulltrace-team.csr</code> to your network
                    administrator for a trusted HTTPS server certificate
                    covering {ip || "the selected IP"}.
                  </li>
                  <li>
                    Save the returned PEM chain as <code>team-chain.pem</code>{" "}
                    in the folder below. If you already have a trusted pair,
                    place both files there.
                  </li>
                </ol>
                <button
                  disabled={busy || !ip}
                  onClick={() => command("request-certificate", { ip })}
                >
                  Download certificate request
                </button>
              </details>
              <small>Certificate folder</small>
              <code className={s.sharePath}>{setup.directory}</code>
              {setup.request && (
                <p role="status">
                  Request created. Check your downloads for nulltrace-team.csr.
                </p>
              )}
              {setup.issue && (
                <p role="alert">
                  {
                    {
                      key: "Check that the folder and team-key.pem are private and writable by your account. If you need a key, download a certificate request.",
                      missing:
                        "Save the certificate chain as team-chain.pem in the folder above.",
                      certificate:
                        "Check the certificate matches this IP and key, is trusted and has over 30 minutes left.",
                    }[setup.issue]
                  }
                </p>
              )}
              <button
                className={s.primary}
                disabled={busy || !valid}
                onClick={() =>
                  command("check-certificate", { ip, port: Number(port) })
                }
              >
                Check certificate
              </button>
            </>
          ) : (
            <p>
              No private IPv4 address found. Join the same trusted network as
              your viewers and refresh.
            </p>
          )}
          <button disabled={busy} onClick={() => command("setup")}>
            Refresh addresses
          </button>
          <small>
            No trusted certificate? Save redacted HTML below for an offline
            copy.
          </small>
        </>
      )}
    </section>
  );
}

export function SharingControls({
  snapshot,
  scope,
}: {
  snapshot?: TeamSnapshot;
  scope?: string;
}) {
  const [progress, setProgress] = useState("");
  const ctx = useContext(Sharing);
  const [copied, copy] = useState("");
  if (!ctx)
    return (
      <p>
        QR sharing requires the standalone application or a connected dashboard.
        This preview can be saved offline.
      </p>
    );
  const { state, busy, error, command } = ctx;
  if (!state.address || state.setup) return <SharingSetup controls={ctx} />;
  return (
    <section className={s.shareControls}>
      {error && <p role="alert">{error}</p>}
      {snapshot && (!state.session || state.scope === scope) && (
        <label>
          Review progress
          <select
            value={progress || state.progress || "Reviewing"}
            onChange={(e) => setProgress(e.target.value)}
          >
            <option>Reviewing</option>
            <option>Investigating</option>
            <option>Review complete</option>
          </select>
        </label>
      )}
      {state.session ? (
        <>
          <strong>
            <Users /> Team View · Update {state.revision}
          </strong>
          <small>
            {state.progress} · {state.address} · Ends at{" "}
            {new Date(state.expires * 1000).toLocaleTimeString()}
          </small>
          {snapshot && scope !== state.scope && (
            <p>
              Another investigation is being shared. Stop sharing before
              starting this one.
            </p>
          )}
          {snapshot && scope === state.scope && (
            <>
              <p>
                Publishing replaces the view for every approved viewer. Only
                publish updates from this investigation.
              </p>
              <button
                disabled={busy}
                onClick={() =>
                  command("publish", {
                    scope,
                    snapshot: {
                      ...snapshot,
                      progress: progress || state.progress || "Reviewing",
                    },
                  })
                }
              >
                Publish this preview
              </button>
            </>
          )}
          {state.viewers.length > 0 && (
            <p>Confirm the code with your teammate before approving.</p>
          )}
          {state.viewers.map((v) => (
            <div className={s.shareGuest} key={v.id}>
              <strong>
                {v.id.toUpperCase()} · {v.approved ? "Viewing" : "Waiting"}
              </strong>
              {!v.approved && (
                <button
                  disabled={busy}
                  onClick={() => command("approve", { viewer: v.id })}
                >
                  Approve
                </button>
              )}
              <button
                disabled={busy}
                onClick={() => command("revoke", { viewer: v.id })}
              >
                {v.approved ? "Revoke" : "Deny"}
              </button>
            </div>
          ))}
          {state.link && (
            <div className={s.shareCode}>
              <QRCodeSVG
                size={192}
                value={state.link}
                marginSize={4}
                level="M"
                title="One-time Team View invitation"
              />
              <small>
                One use · Expires at{" "}
                {new Date(state.inviteUntil * 1000).toLocaleTimeString()}
              </small>
              <input
                aria-label="Invitation link"
                readOnly
                value={state.link}
                onFocus={(e) => e.target.select()}
              />
              <button
                onClick={async () => {
                  try {
                    await navigator.clipboard.writeText(state.link!);
                    copy("Link copied");
                  } catch {
                    copy("Select and copy the invitation link above.");
                  }
                }}
              >
                <Copy />
                Copy invitation
              </button>
              <small role="status">{copied}</small>
            </div>
          )}
          <div className={s.shareGuest}>
            <button
              disabled={busy || state.viewers.length >= 12}
              onClick={() => {
                copy("");
                void command("invite");
              }}
            >
              {state.inviteUntil ? "Replace invitation" : "Create invitation"}
            </button>
            {!!state.inviteUntil && (
              <button disabled={busy} onClick={() => command("cancel-invite")}>
                Cancel invitation
              </button>
            )}
            <button disabled={busy} onClick={() => command("stop")}>
              Stop sharing
            </button>
          </div>
        </>
      ) : (
        <>
          <strong>Share on this LAN</strong>
          <p>
            Open HTTPS on {state.address} for up to 30 minutes. Each viewer
            needs a one-time invitation and your approval. Updates require
            publishing a new preview.
          </p>
          <button
            disabled={busy}
            onClick={() =>
              command("start", {
                scope,
                snapshot: snapshot
                  ? {
                      ...snapshot,
                      progress: progress || state.progress || "Reviewing",
                    }
                  : undefined,
              })
            }
          >
            <Radio />
            Start LAN sharing
          </button>
          <button disabled={busy} onClick={() => command("setup")}>
            Change sharing setup
          </button>
        </>
      )}
    </section>
  );
}
export function useSharingActive() {
  return !!useContext(Sharing)?.state.session;
}
