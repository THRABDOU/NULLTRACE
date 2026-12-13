import { useEffect, useRef, useState } from "react";
import { Pause, Play, ChevronRight, ChevronLeft } from "lucide-react";
import { instrument, forms } from "./ascii";
import s from "./style.module.css";

let selected = 0;
let stopped = false;
export function Scene() {
  const ref = useRef<HTMLCanvasElement>(null);
  const screen = useRef<ReturnType<typeof instrument>>(undefined);
  const [paused, set] = useState(
    () => stopped || matchMedia("(prefers-reduced-motion: reduce)").matches,
  );
  const [mode, change] = useState(selected);
  useEffect(() => {
    const media = matchMedia("(prefers-reduced-motion: reduce)");
    const stop = () => {
      if (media.matches) set(true);
    };
    media.addEventListener("change", stop);
    const canvas = ref.current!;
    const engine = (screen.current = instrument(canvas));
    engine?.select(selected, false);
    const observer = new ResizeObserver(() => engine?.resize());
    observer.observe(canvas);
    return () => {
      observer.disconnect();
      media.removeEventListener("change", stop);
    };
  }, []);
  useEffect(() => {
    const canvas = ref.current!,
      engine = screen.current;
    if (paused || !engine) return;
    let frame = 0,
      last = 0,
      visible = false;
    function loop(now: number) {
      if (now - last >= 49) {
        engine?.draw(Math.min(0.1, (now - last) / 1000));
        last = now;
      }
      frame = requestAnimationFrame(loop);
    }
    function sync() {
      cancelAnimationFrame(frame);
      if (visible && !document.hidden) frame = requestAnimationFrame(loop);
    }
    const watch = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
      sync();
    });
    watch.observe(canvas);
    document.addEventListener("visibilitychange", sync);
    canvas.addEventListener("pointermove", engine.trail);
    return () => {
      watch.disconnect();
      cancelAnimationFrame(frame);
      document.removeEventListener("visibilitychange", sync);
      canvas.removeEventListener("pointermove", engine.trail);
    };
  }, [paused]);
  function turn(step: number) {
    selected = (mode + step + forms.length) % forms.length;
    screen.current?.select(selected, !paused);
    change(selected);
  }
  return (
    <div className={s.scene}>
      <svg className={s.dial} viewBox="-300 -125 600 250" aria-hidden="true">
        <path d="M-300 0h600 M0 -125v250" strokeDasharray="2 5" />
        {[115, 143, 188].map((r) => (
          <circle key={r} r={r} strokeDasharray={r === 143 ? "1 6" : "none"} />
        ))}
        {Array.from({ length: 72 }, (_, i) => (
          <path
            key={i}
            transform={"rotate(" + i * 5 + ")"}
            d={i % 3 ? "M119 0h3" : "M118 0h9"}
            stroke={i % 3 ? "#235278" : "#4abaff"}
          />
        ))}
        <path
          d="M-261 -50h46l39 39h20 M261 50h-46l-39 -39h-20 M-250 0h68 M250 0h-68"
          stroke="#206298"
        />
      </svg>
      <canvas aria-hidden ref={ref} />
      <div className={s.controls}>
        <span aria-live="polite">
          0{mode + 1} / {forms[mode]}
        </span>
        <button aria-label="Previous ASCII form" onClick={() => turn(-1)}>
          <ChevronLeft />
        </button>
        <button
          aria-label={paused ? "Play ASCII animation" : "Pause ASCII animation"}
          onClick={() => {
            stopped = !paused;
            set(stopped);
          }}
        >
          {paused ? <Play /> : <Pause />}
        </button>
        <button aria-label="Next ASCII form" onClick={() => turn(1)}>
          <ChevronRight />
        </button>
      </div>
    </div>
  );
}
