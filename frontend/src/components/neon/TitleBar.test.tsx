import { beforeAll, expect, test, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { TitleBar } from "./TitleBar";
import { initI18n } from "../../i18n";

beforeAll(() => initI18n("vi"));

test("language selector calls onLang with chosen language", () => {
  const onLang = vi.fn();
  render(<TitleBar mode="simple" onMode={() => {}} lang="vi" onLang={onLang} />);
  const select = screen.getByRole("combobox", { name: /Ngôn ngữ/ });
  fireEvent.change(select, { target: { value: "zh" } });
  expect(onLang).toHaveBeenCalledWith("zh");
  fireEvent.change(select, { target: { value: "ru" } });
  expect(onLang).toHaveBeenCalledWith("ru");
});

test("mode tabs sit on their own row and call onMode", () => {
  const onMode = vi.fn();
  const { container } = render(<TitleBar mode="simple" onMode={onMode} lang="vi" onLang={() => {}} />);
  const simple = screen.getByRole("tab", { name: "[Đơn giản]" });
  expect(simple).toHaveAttribute("aria-selected", "true");
  fireEvent.click(screen.getByRole("tab", { name: "Đầy đủ" }));
  expect(onMode).toHaveBeenCalledWith("full");
  expect(container.querySelector("[data-drag]")!.contains(simple), "below the title bar, not in it").toBe(false);
});

test("drag region and no-drag controls", () => {
  const { container } = render(<TitleBar mode="simple" onMode={() => {}} lang="vi" onLang={() => {}} />);
  const bar = container.querySelector("[data-drag]") as HTMLElement;
  expect(bar.style.getPropertyValue("--wails-draggable")).toBe("drag");
  for (const el of Array.from(bar.querySelectorAll("button, select"))) {
    expect((el as HTMLElement).style.getPropertyValue("--wails-draggable")).toBe("no-drag");
  }
});
