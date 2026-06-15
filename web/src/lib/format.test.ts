import { describe, expect, it } from "vitest";
import { formatDuration, shortID } from "./format";

describe("format helpers", () => {
  it("formats duration ranges", () => {
    expect(formatDuration(250)).toBe("250ms");
    expect(formatDuration(2_500)).toBe("2.5s");
    expect(formatDuration(120_000)).toBe("2.0m");
  });

  it("shortens long identifiers", () => {
    expect(shortID("1234567890abcdefghij")).toBe("12345678…ghij");
  });
});
