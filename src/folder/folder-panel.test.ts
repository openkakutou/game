import { describe, expect, it, vi } from "vitest";
import { renderFolderPanel } from "./folder-panel.ts";
import type { UserContent } from "./user-content.ts";

function content(overrides: Partial<UserContent> = {}): UserContent {
  return {
    characters: [],
    stages: [],
    lifebars: [],
    problems: [],
    read: async () => null,
    ...overrides,
  };
}

function select(panel: HTMLElement, names: string[]): void {
  const zone = panel.querySelector("wuik-file-drop-zone") as HTMLElement;
  const files = names.map(
    (name) => new File(["x"], name.split("/").pop() ?? name),
  );
  zone.dispatchEvent(
    new CustomEvent("wuik-files-selected", {
      detail: { files, paths: names },
      bubbles: true,
    }),
  );
}

describe("the panel to open one's own folder", () => {
  it("is a region named by its heading, with a drop zone that takes a folder", () => {
    const panel = renderFolderPanel({ onContent: vi.fn(), gather: vi.fn() });
    const heading = panel.querySelector("h2") as HTMLElement;
    expect(heading.textContent).toBe("Your own characters");
    expect(panel.getAttribute("aria-labelledby")).toBe(heading.id);
    expect(
      panel.querySelector("wuik-file-drop-zone")?.hasAttribute("directory"),
    ).toBe(true);
  });

  it("says the folder is read in the browser and sent nowhere, and which folders it takes", () => {
    const text =
      renderFolderPanel({ onContent: vi.fn(), gather: vi.fn() }).textContent ??
      "";
    expect(text).toMatch(/sent nowhere/);
    expect(text).toContain("chars");
    expect(text).toContain("stages");
    expect(text).toContain("lifebars");
  });

  it("gathers the chosen folder with the paths the drop zone reports, then hands the content over", async () => {
    const found = content({
      characters: [
        {
          id: "kira",
          files: { def: "chars/kira/k.def", air: "a", cns: "c", cmd: "" },
        },
      ],
    });
    const gather = vi.fn().mockResolvedValue(found);
    const onContent = vi.fn();
    const panel = renderFolderPanel({ onContent, gather });

    select(panel, ["game/chars/kira/k.def"]);

    await vi.waitFor(() => expect(onContent).toHaveBeenCalledWith(found));
    expect(gather.mock.calls[0]?.[0]).toEqual([
      expect.objectContaining({ path: "game/chars/kira/k.def" }),
    ]);
  });

  it("does not hand over a folder with nothing in it, and says why", async () => {
    const gather = vi.fn().mockResolvedValue(
      content({
        problems: [
          { name: "holiday", reason: "no character, stage or lifebar found" },
        ],
      }),
    );
    const onContent = vi.fn();
    const panel = renderFolderPanel({ onContent, gather });

    select(panel, ["holiday/photo.png"]);

    await vi.waitFor(() =>
      expect(panel.textContent).toContain(
        "holiday: no character, stage or lifebar found",
      ),
    );
    expect(onContent).not.toHaveBeenCalled();
  });

  it("shows what was loaded and what was not, each by name with its reason", () => {
    const panel = renderFolderPanel({ onContent: vi.fn(), gather: vi.fn() });
    panel.showReport({
      loaded: { characters: 2, stages: 1, lifebars: 0 },
      problems: [
        {
          name: "chars/broken",
          reason: "its definition names no animation file",
        },
      ],
    });
    const text = panel.textContent ?? "";
    expect(text).toContain("2 characters, 1 stage, 0 lifebars loaded");
    expect(text).toContain(
      "chars/broken: its definition names no animation file",
    );
    const status = panel.querySelector('[role="status"]') as HTMLElement;
    expect(status.textContent).toContain("loaded");
  });
});
