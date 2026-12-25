import { useEffect, useState } from "react";

type Props = { label: string; min: number; max: number; step?: number; value: number; width?: number; onCommit: (v: number) => void };

/**
 * NumberField saves once, on leaving the field or Enter: an emptied field
 * goes back to the saved value and one out of range moves to the nearest limit.
 */
export function NumberField({ label, min, max, step, value, width = 70, onCommit }: Props) {
  const [text, setText] = useState(String(value));
  useEffect(() => setText(String(value)), [value]);
  const commit = () => {
    const n = Number(text);
    const next = text.trim() === "" || Number.isNaN(n) ? value : Math.min(max, Math.max(min, Math.round(n)));
    setText(String(next));
    if (next !== value) onCommit(next);
  };
  return (
    <input
      type="number"
      aria-label={label}
      min={min}
      max={max}
      step={step}
      style={{ width }}
      value={text}
      onChange={(e) => setText(e.target.value)}
      onBlur={commit}
      onKeyDown={(e) => e.key === "Enter" && commit()}
    />
  );
}
