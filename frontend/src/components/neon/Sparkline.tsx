import { useId, useState, type MouseEvent } from "react";
import css from "./neon.module.css";

type Props = {
  points: number[];
  width: number;
  height: number;
  colour?: string;
  label?: string;
  unit?: string;
};

/** niceCeiling picks a clean upper axis bound above v so a flat line is not glued to the top edge. */
function niceCeiling(v: number): number {
  const target = Math.max(v * 1.15, 10);
  const mag = 10 ** Math.floor(Math.log10(target));
  for (const step of [1, 2, 2.5, 5, 10]) {
    if (step * mag >= target) return Math.ceil(step * mag);
  }
  return Math.ceil(target);
}

/** Sparkline draws values left→right scaled to the box with range and hover readout; no chart library. */
export function Sparkline({ points, width, height, colour = "var(--green)", label, unit }: Props) {
  const id = useId();
  const [hover, setHover] = useState<number | null>(null);
  if (points.length === 0) return <svg width="100%" height={height} aria-hidden />;

  const min = Math.min(...points);
  const max = Math.max(...points);
  const scaleMax = unit ? niceCeiling(Math.max(max, 1)) : Math.max(max, 1);
  const step = points.length > 1 ? width / (points.length - 1) : 0;
  const pts = points.map((v, i) => ({
    x: i * step,
    y: height - (v / scaleMax) * (height - 4) - 2,
  }));
  const coords = pts.map((p) => `${p.x.toFixed(1)},${p.y.toFixed(1)}`);
  const active = hover !== null && hover < points.length ? hover : null;
  const dot = pts[active ?? pts.length - 1];

  const onMove = (e: MouseEvent<SVGSVGElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    if (rect.width <= 0) return;
    const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width));
    setHover(Math.round(ratio * (points.length - 1)));
  };

  const fmt = (v: number) => (unit ? `${v} ${unit}` : String(v));
  const rangeText = min === max ? fmt(max) : `${min}–${fmt(max)}`;
  const showMeta = Boolean(label || unit);

  return (
    <div className={css.spark}>
      {showMeta && (
        <div className={css.sparkMeta}>
          <span>{label || (unit ? `0–${scaleMax} ${unit}` : "")}</span>
          <span className={active !== null ? css.sparkActive : undefined} data-testid="spark-readout">
            {active !== null ? fmt(points[active]) : rangeText}
          </span>
        </div>
      )}
      <svg
        className={css.sparkSvg}
        overflow="visible"
        viewBox={`0 0 ${width} ${height}`}
        preserveAspectRatio="none"
        width="100%"
        height={height}
        aria-hidden
        onMouseMove={showMeta ? onMove : undefined}
        onMouseLeave={showMeta ? () => setHover(null) : undefined}
      >
        <defs>
          <linearGradient id={id} x1="0" x2="0" y1="0" y2="1">
            <stop offset="0" stopColor={colour} stopOpacity="0.35" />
            <stop offset="1" stopColor={colour} stopOpacity="0" />
          </linearGradient>
        </defs>
        {showMeta && (
          <>
            <line x1="0" x2={width} y1="2" y2="2" stroke="var(--line)" strokeDasharray="2 3" vectorEffect="non-scaling-stroke" />
            <line x1="0" x2={width} y1={height / 2} y2={height / 2} stroke="var(--line)" strokeDasharray="2 3" vectorEffect="non-scaling-stroke" />
            <line x1="0" x2={width} y1={height - 2} y2={height - 2} stroke="var(--line)" vectorEffect="non-scaling-stroke" />
          </>
        )}
        <polygon fill={`url(#${id})`} points={`0,${height} ${coords.join(" ")} ${((points.length - 1) * step).toFixed(1)},${height}`} />
        <polyline fill="none" stroke={colour} strokeWidth="2" vectorEffect="non-scaling-stroke" points={coords.join(" ")} />
        {active !== null && (
          <line x1={dot.x} x2={dot.x} y1="0" y2={height} stroke={colour} strokeOpacity="0.45" vectorEffect="non-scaling-stroke" />
        )}
        {/* A zero-length round stroke: stays a circle although the box stretches. */}
        <path stroke={colour} strokeWidth="7" strokeLinecap="round" vectorEffect="non-scaling-stroke" d={`M${dot.x.toFixed(1)} ${dot.y.toFixed(1)}h0`} />
      </svg>
    </div>
  );
}
