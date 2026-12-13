import s from "./style.module.css";

// Remount just the readout when the result changes. Text and exports always
// carry the exact value, including zero. Missing observations stay static.
export function Counter({ children }: { children: number | string }) {
  if (typeof children !== "number") return <strong>{children}</strong>;
  return (
    <strong
      key={children}
      className={s.counter}
      data-digits={String(children).length}
    >
      {children}
    </strong>
  );
}
