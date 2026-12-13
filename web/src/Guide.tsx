import { useState } from "react";
import { BookOpen, ArrowRight, X } from "lucide-react";
import s from "./style.module.css";

const steps = [
  [
    "Overview",
    "Read the audit first",
    "Check the site, source and job time. FAIL means a rule found a problem. UNKNOWN means the evidence was insufficient. Neither tells you whether users lost traffic.",
    "Arcade Lab has two failed checks. Open Partial evidence to see why one more check is inconclusive.",
  ],
  [
    "Inventory",
    "Identify the devices",
    "Search by name or address. Inventory lists known devices, including devices without recent observations.",
    "Search for SW-01. You’ll use its uplink in this investigation.",
  ],
  [
    "Topology",
    "Verify the port pair",
    "Select a device, then a link to inspect its neighbor records. A solid blue line means both ends reported each other. A dashed line needs more investigation.",
    "Open DIST-01 and select the link to SW-01. Look for Gi0/2 on DIST-01 and Gi0/1 on SW-01. Close the drawer to continue.",
  ],
  [
    "Findings",
    "Find the missing VLANs",
    "Open a finding. Compare the two port cards, read the potential impact, then follow the numbered checks. Evidence explains which records support the conclusion.",
    "Open Allowed VLAN mismatch. SW-01 Gi0/1 lists only VLAN 10. DIST-01 Gi0/2 also allows 20 and 30.",
  ],
  [
    "Snapshots",
    "Check what changed",
    "Select two captures of the same device, older first. Choose Compare to see additions and removals. The two captures cannot establish exactly when a change occurred.",
    "Choose Compare. DIST-01 Gi0/2 gained VLANs 20 and 30 between captures. We have no earlier snapshot of SW-01 to tell us whether its list also changed.",
  ],
  [
    "Jobs",
    "Trace the original report",
    "Select a completed or partial investigation to reopen its report. Check its source and date before exporting. A completed job can contain failed checks.",
    "The partial audit still has useful evidence. Finish the tour to return to Overview, then use Export report for a synthetic JSON copy.",
  ],
] as const;
type Tab = (typeof steps)[number][0];
export function Guide({
  browse,
  tab,
  go,
  example,
}: {
  tab: Tab;
  go: (tab: Tab) => void;
  example: boolean;
  browse?: () => void;
}) {
  const [mode, set] = useState<"invite" | "open" | "closed">("invite");
  const index = steps.findIndex(([t]) => t === tab);
  const [, title, description, tip] = steps[index];
  const last = index === steps.length - 1;
  function visit(next: number) {
    go(steps[next][0]);
    set("open");
  }
  if (mode !== "open")
    return (
      <div className={s.invite}>
        {mode === "invite" && tab === "Overview" && (
          <span>
            {example
              ? "New here? Trace a VLAN mismatch in six steps."
              : "Need help reading an audit?"}
          </span>
        )}
        {browse && <button onClick={browse}>Browse labs</button>}
        <button className={s.link} onClick={() => visit(index)}>
          <BookOpen />
          {tab === "Overview" ? "Start guided tour" : "Guide for " + tab}
        </button>
        {mode === "invite" && tab === "Overview" && (
          <button
            className={s.link}
            aria-label="Dismiss introduction"
            onClick={() => set("closed")}
          >
            <X />
          </button>
        )}
      </div>
    );
  return (
    <section className={s.guide} aria-label="Guided tour">
      <button
        className={s.link}
        aria-label="End tour"
        onClick={() => set("closed")}
      >
        <X />
      </button>
      <div aria-live="polite" aria-atomic="true">
        <small>
          STEP {index + 1} / {steps.length} · {tab.toUpperCase()}
        </small>
        <h2>{title}</h2>
        <p>{description}</p>
        {example && (
          <p>
            <strong>Try it in Arcade Lab</strong> · {tip}
          </p>
        )}
      </div>
      <div>
        {index > 0 && <button onClick={() => visit(index - 1)}>Back</button>}
        <button
          className={s.primary}
          onClick={() =>
            last ? (go("Overview"), set("closed")) : visit(index + 1)
          }
        >
          {last ? "Finish tour" : "Next · " + steps[index + 1][0]}
          <ArrowRight />
        </button>
      </div>
    </section>
  );
}
