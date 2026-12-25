import { useId } from "react";

type Props = { points: number[]; width: number; height: number; colour?: string };

/** Sparkline draws a clean Linear-style latency line; no chart library. */
export function Sparkline({ points, width, height, colour = "var(--cyan)" }: Props) {
  const id = useId();
  if (points.length === 0) return <svg width="100%" height={height} aria-hidden />;
  const max = Math.max(...points, 1);
  const step = points.length > 1 ? width / (points.length - 1) : 0;
  const coords = points.map((v, i) => `${(i * step).toFixed(1)},${(height - (v / max) * (height - 10) - 5).toFixed(1)}`);
  return (
    <svg viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" width="100%" height={height} aria-hidden>
      <defs>
        <linearGradient id={id} x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stopColor={colour} stopOpacity="0.2" />
          <stop offset="100%" stopColor={colour} stopOpacity="0" />
        </linearGradient>
      </defs>
      <line x1="0" y1={height * 0.5} x2={width} y2={height * 0.5} stroke="var(--line)" strokeDasharray="2 4" vectorEffect="non-scaling-stroke" />
      <polygon fill={`url(#${id})`} points={`0,${height} ${coords.join(" ")} ${((points.length - 1) * step).toFixed(1)},${height}`} />
      <polyline fill="none" stroke={colour} strokeWidth="1.8" strokeLinejoin="round" strokeLinecap="round" vectorEffect="non-scaling-stroke" points={coords.join(" ")} />
    </svg>
  );
}
