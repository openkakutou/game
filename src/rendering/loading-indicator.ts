// The page's own loading state: while the stage's sprites of a match are
// decoded, in slices, the page draws this panel after each slice, so the
// screen shows the match being prepared instead of the screen it left.

/** The size of the loading bar, in pixels of the view. */
export const LOADING_BAR = { width: 360, height: 14 } as const;

const PANEL = { width: 440, height: 110 } as const;

/**
 * Draws the panel centred in a view of `width` x `height`: `label` over a bar
 * `fraction` (0 to 1) full. The panel is opaque, so drawing it again over the
 * last one needs no clearing.
 */
export function paintLoading(
  ctx: CanvasRenderingContext2D,
  width: number,
  height: number,
  fraction: number,
  label: string,
): void {
  const shown = Math.min(Math.max(fraction, 0), 1);
  const left = (width - PANEL.width) / 2;
  const top = (height - PANEL.height) / 2;
  ctx.fillStyle = "#14141c";
  ctx.fillRect(left, top, PANEL.width, PANEL.height);
  ctx.fillStyle = "#f3efe6";
  ctx.font = "600 22px system-ui, sans-serif";
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(label, width / 2, top + 36);
  const barLeft = (width - LOADING_BAR.width) / 2;
  const barTop = top + 66;
  ctx.fillStyle = "#3a3a48";
  ctx.fillRect(barLeft, barTop, LOADING_BAR.width, LOADING_BAR.height);
  ctx.fillStyle = "#ff5a36";
  ctx.fillRect(barLeft, barTop, LOADING_BAR.width * shown, LOADING_BAR.height);
}
