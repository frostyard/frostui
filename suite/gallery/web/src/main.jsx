import "./style.css";
import { Button, ControlsProvider } from "@frostyard/frostui/controls";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";
import { BrowserMenus, checkBrowserMenuKeys } from "./browser-menus.jsx";
import { checkConfirmKeys, ConfirmExample } from "./confirm.jsx";
import { checkDialogKeys, DialogExample, NestedDialogExample } from "./dialog.jsx";
import { checkEdgeKeys, checkNestedDrawerKeys, EdgeSurfaces, NestedDrawerExample } from "./edge-surfaces.jsx";
import { checkFormKeys, Forms } from "./forms.jsx";
import { waitForLayout } from "./readiness.js";
import { checkTooltipKeys, TooltipExample } from "./tooltip.jsx";

const scheme = new URLSearchParams(location.search).get("scheme") === "dark" ? "dark" : "light";
document.documentElement.dataset.theme = scheme;

const buttonExamples = [
  ["default", "Preview"],
  ["primary", "Save changes"],
  ["quiet", "Cancel"],
  ["danger", "Delete"],
  ["icon", "Refresh"],
];

function Examples({ disabled }) {
  return (
    <div className="grid-row">
      {buttonExamples.map(([variant, label]) => (
        <div key={variant} className="example">
          <span className="caption">{variant}</span>
          {variant === "icon" ? (
            <Button variant={variant} disabled={disabled} aria-label={label}>
              <span aria-hidden="true">↻</span>
            </Button>
          ) : (
            <Button variant={variant} disabled={disabled}>{label}</Button>
          )}
        </div>
      ))}
    </div>
  );
}

function Gallery({ forms = false, hideSelect = false, modal = false, edges = false, confirmation = false, menus = false, tooltip = false, showTooltipTrigger = true }) {
  return (
    <ControlsProvider>
      <header><h1>Suite Controls Gallery</h1><span className="caption">{scheme} appearance</span></header>
      {tooltip ? <TooltipExample showTrigger={showTooltipTrigger} /> : menus ? <BrowserMenus /> : confirmation ? <ConfirmExample /> : edges === "nested" ? <NestedDrawerExample /> : edges ? <EdgeSurfaces /> : modal === "nested" ? <NestedDialogExample /> : modal ? <DialogExample /> : forms ? <Forms hideSelect={hideSelect} /> : (
        <>
          <section aria-labelledby="states">
            <h2 id="states">Interaction states</h2>
            <div className="states">
              <Button id="keyboard" variant="primary">Keyboard focus</Button>
              <Button id="pointer" variant="quiet">Pointer hover</Button>
            </div>
          </section>
          <section aria-labelledby="enabled">
            <h2 id="enabled">Button variants</h2>
            <Examples disabled={false} />
          </section>
          <section aria-labelledby="disabled">
            <h2 id="disabled">Disabled buttons</h2>
            <Examples disabled />
          </section>
        </>
      )}
    </ControlsProvider>
  );
}

const root = createRoot(document.getElementById("root"));
flushSync(() => root.render(<Gallery />));

const monitor = window.galleryMonitor;
const keyboard = document.getElementById("keyboard");
const pointer = document.getElementById("pointer");
const frames = () => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
checkFormKeys({
  showForms: (hideSelect) => flushSync(() => root.render(<Gallery forms hideSelect={hideSelect} />)),
  frames,
  monitor,
});
checkDialogKeys({
  showDialog: (mode = true) => flushSync(() => root.render(<Gallery modal={mode} />)),
  frames,
  monitor,
});
const showEdges = (mode = true) => flushSync(() => root.render(<Gallery edges={mode} />));
checkEdgeKeys({
  showEdges,
  frames,
  monitor,
});
checkNestedDrawerKeys({ showEdges, frames, monitor });
checkConfirmKeys({
  showConfirm: () => flushSync(() => root.render(<Gallery confirmation />)),
  frames,
  monitor,
});
checkBrowserMenuKeys({
  showMenus: () => flushSync(() => root.render(<Gallery menus />)),
  frames,
  monitor,
});
checkTooltipKeys({
  showTooltip: (showTooltipTrigger) => flushSync(() => root.render(<Gallery tooltip showTooltipTrigger={showTooltipTrigger} />)),
  frames,
  monitor,
});
const stateReady = () => keyboard.matches(":focus-visible") && pointer.matches(":hover");
function hexColor(color) {
  return color.match(/\d+/g).slice(0, 3).map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
}
let settled = false;
let announced = false;

async function settle() {
  if (!announced || settled || !stateReady()) return;
  await frames();
  if (settled || !stateReady()) return;
  const focus = getComputedStyle(keyboard);
  if (focus.outlineStyle !== "solid" || parseFloat(focus.outlineWidth) <= 0) {
    monitor.report("invalid keyboard focus outline");
    return;
  }
  settled = true;
  const hover = pointer.getBoundingClientRect();
  const focused = keyboard.getBoundingClientRect();
  const hoverColor = hexColor(getComputedStyle(pointer).backgroundColor);
  const backdrop = hexColor(getComputedStyle(document.body).backgroundColor);
  if (hoverColor === backdrop) {
    monitor.report("invalid hover fill");
    return;
  }
  monitor.report([
    "settled",
    Math.floor(hover.left + 4),
    Math.floor(hover.top + hover.height / 2),
    hoverColor,
    Math.floor(focused.left - 1),
    Math.floor(focused.top + focused.height / 2),
    backdrop,
  ].join(" "));
}

document.addEventListener("focusin", settle);
document.addEventListener("pointerover", settle);
document.addEventListener("keydown", async (event) => {
  if (event.key !== "F9") return;
  event.preventDefault();
  await frames();
  monitor.report(settled && stateReady() && monitor.violations.length === 0 ? "verified" : "invalid capture state");
});

await document.fonts.ready;
await frames();
if (new URLSearchParams(location.search).get("probe") !== "not-ready") {
  const event = await waitForLayout(
    () => ({
      width: innerWidth,
      height: innerHeight,
      scale: devicePixelRatio,
      box: pointer.getBoundingClientRect(),
      font: [...document.fonts].some((face) => face.family.includes("Inter Variable") && face.status === "loaded"),
    }),
    () => new Promise((resolve) => requestAnimationFrame(resolve)),
  );
  announced = event.startsWith("layout ");
  monitor.report(event);
}
