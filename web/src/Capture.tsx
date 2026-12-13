import { createContext, useContext } from "react";
import type { Observation } from "./model";
import { ranges } from "./diagnosis";
import s from "./style.module.css";

export type Samples = Record<string, string[]>;
export const SampleContext = createContext<Samples | undefined>(undefined);
export const sampleKey = (o: Observation) => o.id + "@" + o.observed_at;
export function Capture({
  record,
  lines = [],
}: {
  record: Observation;
  lines?: number[];
}) {
  const samples = useContext(SampleContext);
  const rows = samples?.[sampleKey(record)];
  const command = <code>{record.command || "Command unavailable"}</code>;
  if (!rows?.length)
    return (
      <>
        {command}
        {lines.length > 0 && (
          <small>
            Original output {lines.length === 1 ? "line" : "lines"}{" "}
            {ranges(lines)} · The original text is not stored here.
          </small>
        )}
        {samples && !rows && (
          <small>No command output was supplied for this observation.</small>
        )}
      </>
    );
  const marked = new Set(lines);
  return (
    <div className={s.capture}>
      {command}
      <small>
        Synthetic output{record.source ? " · " + record.source : ""}
        {lines.length
          ? " · Highlighted " +
            (lines.length === 1 ? "line " : "lines ") +
            ranges(lines)
          : ""}
      </small>
      <div
        role="region"
        aria-label={record.device_id + " " + record.command + " output"}
        tabIndex={0}
      >
        {rows.map((text, i) => {
          const row = (
            <>
              <span>{i + 1}</span>
              {text || " "}
            </>
          );
          return marked.has(i + 1) ? (
            <mark key={i}>{row}</mark>
          ) : (
            <div key={i}>{row}</div>
          );
        })}
      </div>
    </div>
  );
}
