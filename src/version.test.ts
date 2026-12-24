import { describe, expect, it } from "vitest";
import packageJson from "../package.json" with { type: "json" };
import { appVersion } from "./version.ts";

describe("appVersion", () => {
  it("is a non-empty semantic version string", () => {
    expect(appVersion).toMatch(/^\d+\.\d+\.\d+$/);
  });

  it("is the version of package.json, which the release tags", () => {
    expect(appVersion).toBe(packageJson.version);
  });

  it("is not written out in the source", async () => {
    const { readFileSync } = await import("node:fs");
    const source = readFileSync("src/version.ts", "utf8");
    expect(source).not.toMatch(/\d+\.\d+\.\d+/);
  });
});
