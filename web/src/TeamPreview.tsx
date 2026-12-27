import { useRef, useState } from "react";
import { Download, Eye, Users } from "lucide-react";
import { SharingControls, useSharingActive } from "./Sharing";
import { Drawer } from "./Evidence";
import { downloadDocument } from "./document";
import type { TeamSnapshot } from "./team";
import s from "./style.module.css";

function alias(id: number) {
  return id ? "Node " + String(id).padStart(2, "0") : "Unknown peer";
}

function Viewer({ snapshot }: { snapshot: TeamSnapshot }) {
  const { connections, nodes, evidence, source, partial } = snapshot;
  const observed = connections.filter((c) => c.observed).length;
  const checks = connections.flatMap((c) => c.checks);
  const failed = checks.filter((c) => c.outcome === "FAIL").length;
  return (
    <div className={s.team}>
      <small>
        {source} · {evidence}
        {partial ? " · Partial evidence" : ""}
      </small>
      <h3>Connection review</h3>
      <div className={s.teamStats}>
        <div>
          <strong>{nodes}</strong>Nodes
        </div>
        <div>
          <strong>
            {evidence === "Wiring only"
              ? connections.length
              : observed + " / " + connections.length}
          </strong>
          {evidence === "Wiring only" ? "Planned cables" : "Confirmed"}
        </div>
        <div>
          <strong data-tone={failed ? "FAIL" : undefined}>
            {checks.length ? failed : "—"}
          </strong>
          Failed checks
        </div>
      </div>
      <p>
        {evidence === "Wiring only"
          ? "Planned wiring only. No audit is attached."
          : "Only VLAN checks for the listed connections are shown. Missing evidence cannot establish a pass."}
      </p>
      {connections.map((c, i) => (
        <article key={i}>
          <div>
            <strong>
              {alias(c.a)} ↔ {alias(c.b)}
            </strong>
            <small>
              {c.suspended ? "Suspended · " : ""}
              {c.observed
                ? "Confirmed"
                : evidence === "Wiring only"
                  ? "Planned"
                  : "Unconfirmed"}
            </small>
          </div>
          {c.checks.map(({ rule, outcome }, j) => (
            <div key={j}>
              <span>{rule}</span> <b data-tone={outcome}>{outcome}</b>
            </div>
          ))}
        </article>
      ))}
      {!connections.length && <p>No connections in this view.</p>}
    </div>
  );
}

export function TeamPreview({
  snapshot,
  scope,
}: {
  snapshot: () => TeamSnapshot;
  scope: string;
}) {
  const [view, setView] = useState<{ snapshot: TeamSnapshot; scope: string }>();
  const active = useSharingActive();
  const content = useRef<HTMLDivElement>(null);
  return (
    <>
      <button onClick={() => setView({ snapshot: snapshot(), scope })}>
        <Users />
        Team View
      </button>
      {view && (
        <Drawer title="Team View" close={() => setView(undefined)}>
          <div className={s.teamNotice}>
            <Eye />
            <strong>
              {active
                ? "Local preview · Sharing active"
                : "Local preview · Sharing off"}
            </strong>
          </div>
          <p>
            Names, addresses, port labels and raw evidence are hidden. The
            wiring pattern and check results remain visible.
          </p>
          <SharingControls snapshot={view.snapshot} scope={view.scope} />
          <div ref={content}>
            <Viewer snapshot={view.snapshot} />
          </div>
          <button
            className={s.primary}
            onClick={() =>
              downloadDocument(content.current!, "nulltrace-team-view")
            }
          >
            <Download />
            Save redacted HTML
          </button>
        </Drawer>
      )}
    </>
  );
}
