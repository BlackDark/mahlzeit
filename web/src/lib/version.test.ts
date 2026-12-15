import { describe, expect, it } from "vitest";
import { versionLinkInfo } from "./version";

describe("versionLinkInfo", () => {
  it("links release versions to their GitHub tag", () => {
    expect(versionLinkInfo("0.9.0")).toEqual({
      label: "v0.9.0",
      href: "https://github.com/BlackDark/mahlzeit/releases/tag/v0.9.0",
    });
    expect(versionLinkInfo("v1.2.3")).toEqual({
      label: "v1.2.3",
      href: "https://github.com/BlackDark/mahlzeit/releases/tag/v1.2.3",
    });
    expect(versionLinkInfo("0.10.0-rc.1")).toEqual({
      label: "v0.10.0-rc.1",
      href: "https://github.com/BlackDark/mahlzeit/releases/tag/v0.10.0-rc.1",
    });
  });

  it("links non-release versions to the repository", () => {
    expect(versionLinkInfo("dev")).toEqual({
      label: "dev",
      href: "https://github.com/BlackDark/mahlzeit",
    });
  });

  it("returns null for empty versions", () => {
    expect(versionLinkInfo(undefined)).toBeNull();
    expect(versionLinkInfo("")).toBeNull();
    expect(versionLinkInfo("   ")).toBeNull();
  });
});
