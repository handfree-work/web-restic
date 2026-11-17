import { describe, expect, it } from "vitest";
import { formatRunDuration } from "./home-data";

describe("formatRunDuration", () => {
  it("formats a completed run from its start and finish timestamps", () => {
    expect(formatRunDuration(1_000, 121_000, "success")).toBe("2 分 00 秒");
  });

  it("uses the current time for a running task", () => {
    expect(formatRunDuration(1_000, undefined, "running", 62_000)).toBe("1 分 01 秒");
  });

  it("does not show elapsed time for queued or missing timestamps", () => {
    expect(formatRunDuration(1_000, undefined, "queued", 62_000)).toBe("");
    expect(formatRunDuration(undefined, undefined, "success", 62_000)).toBe("");
  });

  it("clamps invalid negative durations to zero", () => {
    expect(formatRunDuration(5_000, 1_000, "success")).toBe("0 秒");
  });
});
