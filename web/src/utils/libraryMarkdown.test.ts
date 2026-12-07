import { describe, expect, it } from "vitest";
import { localLibraryImage } from "./libraryMarkdown";

describe("local library images", () => {
  it("accepts only canonical private image references", () => {
    const original = `/api/v1/library/images/${"a".repeat(32)}`;
    expect(localLibraryImage(original)).toBe(true);
    for (const url of ["", "https://example.com/photo.png", "/api/v1/library/images/invalid", `${original}?token=secret`]) {
      expect(localLibraryImage(url)).toBe(false);
    }
  });
});
