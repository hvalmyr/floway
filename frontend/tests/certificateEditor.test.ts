import { describe, expect, it } from "vitest";
import {
  defaultLayout,
  fitBlock,
  moveBlock,
  wrapText,
  type EditorFont,
  type EditorRegion,
} from "../app/utils/certificateEditor";

const font: EditorFont = {
  ascent: 0.8,
  descent: 0.2,
  widths: Object.fromEntries(Array.from("абвгд еёжзи").map((char) => [char, 0.5])),
};
const region: EditorRegion = {
  x: 100,
  y: 200,
  w: 400,
  h: 150,
  maxSize: 100,
  font: "test",
  singleLine: false,
};

describe("certificate editor", () => {
  it("preserves explicit line breaks and splits long words", () => {
    expect(wrapText("абвгд\nаб", 3, (str) => str.length, false)).toEqual(["абв", "гд", "аб"]);
  });

  it("fits text within its region", () => {
    const block = fitBlock(
      "recipient",
      "абвгд ".repeat(10),
      region,
      defaultLayout().recipient,
      font,
    );
    expect(block.overflow).toBe(false);
    expect(block.w).toBeLessThanOrEqual(region.w);
    expect(block.h).toBeLessThanOrEqual(region.h);
  });

  it("clamps position without changing scale", () => {
    const settings = { scale: 75, x: 500, y: 500 };
    const block = fitBlock("recipient", "абв", region, settings, font);
    expect(moveBlock(block, settings, 10000, -10000)).toEqual({ scale: 75, x: 1000, y: 0 });
  });

  it("does not share default settings between blocks", () => {
    const layout = defaultLayout();
    layout.recipient.scale = 55;
    expect(layout.kind.scale).toBe(100);
    expect(defaultLayout().recipient.scale).toBe(100);
  });
});
