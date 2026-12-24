// "Open your characters…": a folder of the visitor's computer, read in the
// browser and sent nowhere, as the viewers read theirs. The drop zone is the
// kit's; what the folder holds is found by `gatherUserContent`, and whatever
// cannot be loaded is listed by name with its reason.

import { t } from "../i18n/i18n.ts";
import {
  type ContentProblem,
  type PickedFile,
  type UserContent,
  gatherUserContent,
} from "./user-content.ts";

export interface LoadReport {
  loaded: { characters: number; stages: number; lifebars: number };
  problems: ContentProblem[];
}

export interface FolderPanel extends HTMLElement {
  /** Shows what the game loaded of the folder, and what it could not. */
  showReport(report: LoadReport): void;
}

export interface FolderPanelOptions {
  /** Called with the content of a folder that holds something the game can use. */
  onContent(content: UserContent): void;
  /** Reads a chosen folder. Defaults to `gatherUserContent`; injectable for testing. */
  gather?: (files: PickedFile[]) => Promise<UserContent>;
}

function plural(count: number, one: string, other: string): string {
  return count === 1 ? one : other;
}

export function renderFolderPanel(options: FolderPanelOptions): FolderPanel {
  const gather =
    options.gather ?? ((files: PickedFile[]) => gatherUserContent(files));
  const section = document.createElement("section") as unknown as FolderPanel;
  section.className = "app-folder";

  const heading = document.createElement("h2");
  heading.id = "app-folder-title";
  heading.textContent = t("folder.title", "Your own characters");
  section.setAttribute("aria-labelledby", heading.id);

  const intro = document.createElement("p");
  intro.textContent = t(
    "folder.intro",
    "Open a folder of your computer: a game folder with chars, stages and lifebars in it, one of those folders, or one character's folder. It is read in your browser and sent nowhere.",
  );

  const prompt = document.createElement("span");
  prompt.textContent = t("folder.prompt", "Open your characters…");
  const zone = document.createElement("wuik-file-drop-zone");
  zone.setAttribute("directory", "");
  zone.append(prompt);

  const status = document.createElement("div");
  status.className = "folder-report";
  status.setAttribute("role", "status");
  status.setAttribute("aria-live", "polite");

  function showProblems(problems: readonly ContentProblem[]): void {
    if (problems.length === 0) return;
    const list = document.createElement("ul");
    list.className = "folder-problems";
    for (const problem of problems) {
      const item = document.createElement("li");
      item.textContent = `${problem.name}: ${problem.reason}`;
      list.append(item);
    }
    status.append(list);
  }

  section.showReport = (report) => {
    status.replaceChildren();
    const { characters, stages, lifebars } = report.loaded;
    const summary = document.createElement("p");
    summary.textContent = t(
      "folder.loaded",
      "{{characters}}, {{stages}}, {{lifebars}} loaded",
      {
        characters: `${characters} ${plural(characters, t("folder.character", "character"), t("folder.characters", "characters"))}`,
        stages: `${stages} ${plural(stages, t("folder.stage", "stage"), t("folder.stages", "stages"))}`,
        lifebars: `${lifebars} ${plural(lifebars, t("folder.lifebar", "lifebar"), t("folder.lifebars", "lifebars"))}`,
      },
    );
    status.append(summary);
    showProblems(report.problems);
  };

  zone.addEventListener("wuik-files-selected", (event: Event) => {
    const detail = (event as CustomEvent<{ files: File[]; paths?: string[] }>)
      .detail;
    const picked = detail.files.map((file, index) => ({
      file,
      path: detail.paths?.[index] ?? file.name,
    }));
    status.textContent = t("folder.reading", "Reading the folder…");
    void gather(picked).then((content) => {
      const found =
        content.characters.length +
        content.stages.length +
        content.lifebars.length;
      if (found === 0) {
        status.replaceChildren();
        showProblems(content.problems);
        return;
      }
      options.onContent(content);
    });
  });

  section.append(heading, intro, zone, status);
  return section;
}
