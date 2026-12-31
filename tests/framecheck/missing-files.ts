/** What the server answered to one request of the page. */
export interface Answer {
  url: string;
  status: number;
}

/**
 * Files the page may ask for and not find on the fixture site, as observed on
 * the two matches of the frame check; each is looked for with a way out:
 * - the lifebar and game mode manifests: the site has none, the page says so;
 * - the common hit sparks and sounds: the files of the matches hold none, so
 *   their matches show no spark, whatever the page;
 * - a state file looked for in `character/`, then found in `common/`, where
 *   the files of the matches hold it.
 */
const OPTIONAL = [
  /^\/lifebar-manifest\.json$/,
  /^\/mode-manifest\.json$/,
  /^\/common\/fightfx\.(air|sff)$/,
  /^\/common\/common\.snd$/,
  /^\/character\/[^/]+\.(zss|cmd|const)$/,
];

/**
 * The message of the check when the page asked for files of the match the
 * server did not have, empty when it found them all. A match played without
 * one of its files (backlog item 208: the 3D stage's `.glb`) is not the match
 * that was meant to be timed or counted.
 */
export function missingFilesProblem(answers: Answer[]): string {
  const paths = new Set<string>();
  for (const answer of answers) {
    if (answer.status !== 404) continue;
    const found = new URL(answer.url).pathname;
    if (OPTIONAL.some((optional) => optional.test(found))) continue;
    paths.add(found);
  }
  if (paths.size === 0) return "";
  return `files answered 404 during the check: ${[...paths].sort().join(", ")}`;
}
