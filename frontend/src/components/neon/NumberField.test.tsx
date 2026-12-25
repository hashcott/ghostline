import { expect, test, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { NumberField } from "./NumberField";

test("NumberField saves once, inside its limits, and never an empty value", () => {
  const save = vi.fn();
  render(<NumberField label="n" min={2} max={20} value={4} onCommit={save} />);
  const box = screen.getByRole("spinbutton", { name: "n" }) as HTMLInputElement;
  const enter = (v: string) => { fireEvent.change(box, { target: { value: v } }); fireEvent.blur(box); };
  enter("");
  expect(box.value).toBe("4");
  expect(save).not.toHaveBeenCalled();
  enter("99");
  expect(save.mock.calls).toEqual([[20]]);
  enter("12");
  expect(save).toHaveBeenLastCalledWith(12);
});
