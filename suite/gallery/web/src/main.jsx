import "./style.css";
import { Button, ControlsProvider, DesktopProvider } from "@frostyard/frostui/controls";
import { createBrowserDesktop } from "@frostyard/frostui/desktop";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";
import { BrowserMenus, checkBrowserMenuKeys } from "./browser-menus.jsx";
import { CardsRowsExample, checkCardsRowsKeys } from "./cards-and-rows.jsx";
import { checkConfirmKeys, ConfirmExample } from "./confirm.jsx";
import { fixtureDesktop } from "./desktop-fixtures.js";
import { checkDialogKeys, DialogExample, NestedDialogExample } from "./dialog.jsx";
import { checkEdgeKeys, checkNestedDrawerKeys, EdgeSurfaces, NestedDrawerExample } from "./edge-surfaces.jsx";
import { checkFormKeys, Forms } from "./forms.jsx";
import { checkNotificationKeys, NotificationsExample } from "./notifications.jsx";
import { checkPaletteKeys, PaletteExample } from "./palette.jsx";
import { checkPanesSourceListKeys, PanesSourceListExample } from "./panes-source-list.jsx";
import { waitForLayout } from "./readiness.js";
import { checkSettingsKeys, SettingsExample } from "./settings-layout.jsx";
import { checkShellTourKeys } from "./shell-tours.jsx";
import { checkShortcutHelpKeys, ShortcutHelpExample } from "./shortcut-help.jsx";
import { checkSmallPartsKeys, SmallPartsExample } from "./small-parts.jsx";
import { checkStatusKeys, StatusExample } from "./status.jsx";
import { checkTabsSearchKeys, TabsSearchExample } from "./tabs-search.jsx";
import { checkToolbarKeys, ToolbarExample } from "./toolbar.jsx";
import { WindowsWindowExample } from "./windows-window.jsx";
import { checkTooltipKeys, TooltipExample } from "./tooltip.jsx";
import { checkWizardFrameKeys, WizardCloseProbe, WizardFrameExample } from "./wizard-frame.jsx";

const params = new URLSearchParams(location.search);
const tabsSearch = params.get("example") === "tabs-search";
const toolbar = params.get("example") === "toolbar" ? "wide" : false;
const shortcutHelp = params.get("example") === "shortcut-help";
const status = params.get("example") === "status";
const palette = params.get("example") === "palette" ? {} : undefined;
const settings = params.get("example") === "settings";
const wizardClose = params.get("probe") === "wizard-close";
const windowsWindow = params.get("probe") === "windows-window";
const standalone = windowsWindow || wizardClose || tabsSearch || toolbar || shortcutHelp || status || palette || settings;
const desktop = fixtureDesktop(params.get("chrome")) ?? createBrowserDesktop();
const scheme = params.get("scheme") === "dark" ? "dark" : "light";
// The live gate runs the same page with and without the optional base layer.
if (params.get("base") === "1") await import("@frostyard/frostui/base.css");
if (!windowsWindow) document.documentElement.dataset.theme = scheme;

if (wizardClose && params.get("scriptless-frame") === "1") {
  try {
    await loadScriptlessFrame();
  } catch (error) {
    await window.galleryMonitor.report(`invalid scriptless frame: ${error.message}`);
  }
}

async function loadScriptlessFrame() {
  const frame = document.createElement("iframe");
  frame.title = "Scriptless gallery frame";
  frame.hidden = true;
  // The probe reads the fixture's text. The sandbox keeps scripts disabled.
  frame.setAttribute("sandbox", "allow-same-origin");
  for (;;) {
    const response = await fetch("/_suite/admission", { cache: "no-store" });
    const state = response.ok ? await response.text() : "failed";
    if (state === "pending") continue;
    if (state !== "installed") {
      document.body.append(frame);
      throw new Error(`unexpected admission state ${state}`);
    }
    const loaded = new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
    frame.src = "/scriptless-frame";
    document.body.append(frame);
    await loaded;
    if (frame.contentDocument?.body?.textContent !== "Scriptless gallery frame") {
      throw new Error("the admitted frame did not load its route");
    }
    return;
  }
}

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

function Gallery(props) {
  return (
    <DesktopProvider desktop={desktop}>
      <GalleryControls {...props} />
    </DesktopProvider>
  );
}

function GalleryControls({ forms = false, hideSelect = false, modal = false, edges = false, confirmation = false, menus = false, tooltip = false, showTooltipTrigger = true, notifications = false, smallParts = false, tabsSearch = false, shortcutHelp = false, panes, cardsRows = false, status = false, toolbar = false, palette, settings = false }) {
  return (
    <ControlsProvider>
      <header><h1>Suite Controls Gallery</h1><span className="caption">{scheme} appearance</span></header>
      {settings ? <SettingsExample /> : palette ? <PaletteExample {...palette} /> : toolbar ? <ToolbarExample key={toolbar} width={toolbar === "narrow" ? 260 : 560} /> : status ? <StatusExample /> : shortcutHelp ? <ShortcutHelpExample /> : tabsSearch ? <TabsSearchExample /> : panes ? <PanesSourceListExample key={panes} narrow={panes === "narrow"} /> : cardsRows ? <CardsRowsExample /> : smallParts ? <SmallPartsExample /> : notifications ? <NotificationsExample /> : tooltip ? <TooltipExample showTrigger={showTooltipTrigger} /> : menus ? <BrowserMenus /> : confirmation ? <ConfirmExample /> : edges === "nested" ? <NestedDrawerExample /> : edges ? <EdgeSurfaces /> : modal === "nested" ? <NestedDialogExample /> : modal ? <DialogExample /> : forms ? <Forms hideSelect={hideSelect} /> : (
        <>
          <section aria-labelledby="states">
            <h2 id="states">Interaction states</h2>
            <div className="states">
              <Button id="keyboard" variant="primary">Keyboard focus</Button>
              <Button id="keyboard-danger" variant="danger">Keyboard focus danger</Button>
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
flushSync(() => {
  if (windowsWindow) {
    root.render(<DesktopProvider><WindowsWindowExample /></DesktopProvider>);
  } else if (wizardClose) {
    root.render(<DesktopProvider><WizardCloseProbe monitor={window.galleryMonitor} /></DesktopProvider>);
  } else {
    root.render(<Gallery tabsSearch={tabsSearch} toolbar={toolbar} shortcutHelp={shortcutHelp} status={status} palette={palette} settings={settings} />);
  }
});

const monitor = window.galleryMonitor;
const keyboard = document.getElementById("keyboard");
const keyboardDanger = document.getElementById("keyboard-danger");
const pointer = document.getElementById("pointer");
const focusCases = [
  { element: keyboard, variant: "primary" },
  { element: keyboardDanger, variant: "danger" },
];
const frames = () => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
if (!standalone) registerKeyProbes();

function registerKeyProbes() {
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
  checkNotificationKeys({
    showNotifications: () => flushSync(() => root.render(<Gallery notifications />)),
    frames,
    monitor,
  });
  checkPanesSourceListKeys({
    showPanes: (narrow) => flushSync(() => root.render(<Gallery panes={narrow ? "narrow" : "wide"} />)),
    frames,
    monitor,
  });
  checkSmallPartsKeys({
    showSmallParts: () => flushSync(() => root.render(<Gallery smallParts />)),
    frames,
    monitor,
  });
  checkToolbarKeys({
    showToolbar: (narrow) => flushSync(() => root.render(<Gallery toolbar={narrow ? "narrow" : "wide"} />)),
    frames,
    monitor,
  });
  checkCardsRowsKeys({
    showCardsRows: () => flushSync(() => root.render(<Gallery cardsRows />)),
    frames,
    monitor,
  });
  checkSettingsKeys({
    showSettings: () => flushSync(() => root.render(<Gallery settings />)),
    frames,
    monitor,
  });
  checkTabsSearchKeys({
    showTabsSearch: () => flushSync(() => root.render(<Gallery tabsSearch />)),
    frames,
    monitor,
  });
  checkShortcutHelpKeys({
    showShortcutHelp: () => flushSync(() => root.render(<Gallery shortcutHelp />)),
    frames,
    monitor,
  });
  checkPaletteKeys({
    showPalette: (options) => flushSync(() => root.render(<Gallery palette={options} />)),
    frames,
    monitor,
  });
  checkWizardFrameKeys({
    showWizardFrame: () => flushSync(() => root.render(
      <DesktopProvider desktop={desktop}><WizardFrameExample /></DesktopProvider>
    )),
    frames,
    monitor,
  });
  checkShellTourKeys({
    show: (tour) => flushSync(() => root.render(
      <DesktopProvider desktop={desktop}><ControlsProvider>{tour}</ControlsProvider></DesktopProvider>
    )),
    capture: params.has("capture"),
    frames,
    monitor,
  });
  checkStatusKeys({
    showStatus: () => flushSync(() => root.render(<Gallery status />)),
    focusPaint,
    frames,
    monitor,
  });
}

function focusPaint(element) {
  const box = element.getBoundingClientRect();
  const style = getComputedStyle(element);
  const backdrop = parseColor(getComputedStyle(document.body).backgroundColor);
  const x = Math.floor(box.left - parseFloat(style.outlineOffset) - parseFloat(style.outlineWidth) / 2);
  const y = Math.floor(box.top + box.height / 2);
  return `${x} ${y} !${hexColor(backdrop)}`;
}

function parseColor(value) {
  const parts = value?.match(/[\d.]+/g)?.map(Number) ?? [];
  return parts.length < 3 ? null : { r: parts[0], g: parts[1], b: parts[2], a: parts[3] ?? 1 };
}
function composite(foreground, background) {
  const alpha = foreground.a;
  return {
    r: foreground.r * alpha + background.r * (1 - alpha),
    g: foreground.g * alpha + background.g * (1 - alpha),
    b: foreground.b * alpha + background.b * (1 - alpha),
  };
}
function luminance({ r, g, b }) {
  const channel = (value) => {
    const scaled = value / 255;
    return scaled <= 0.04045 ? scaled / 12.92 : ((scaled + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}
function contrast(first, second) {
  const [light, dark] = [luminance(first), luminance(second)].sort((a, b) => b - a);
  return (light + 0.05) / (dark + 0.05);
}
function hexColor({ r, g, b }) {
  return [r, g, b].map((value) => Math.round(value).toString(16).padStart(2, "0")).join("").toUpperCase();
}
function focusEvidence({ element, variant }) {
  if (!element.matches(":focus-visible")) return `focus ${variant} not-focus-visible`;
  const style = getComputedStyle(element);
  const outline = parseColor(style.outlineColor);
  const backdrop = parseColor(getComputedStyle(document.body).backgroundColor);
  if (!outline || !backdrop) return `focus ${variant} unreadable colors`;
  // The outline sits on the page surface because the offset keeps it clear of
  // the filled button; report its contrast against the surface and the fill.
  const ring = composite(outline, backdrop);
  const fill = parseColor(style.backgroundColor);
  const width = Number.parseFloat(style.outlineWidth) || 0;
  const offset = Number.parseFloat(style.outlineOffset) || 0;
  return [
    "focus",
    variant,
    style.outlineStyle,
    width,
    offset,
    hexColor(ring),
    contrast(ring, backdrop).toFixed(2),
    fill ? contrast(ring, fill).toFixed(2) : "0.00",
  ].join(" ");
}

const reportedFocus = new Set();
function reportFocus() {
  for (const focusCase of focusCases) {
    if (focusCase.element !== document.activeElement || reportedFocus.has(focusCase.variant)) continue;
    reportedFocus.add(focusCase.variant);
    monitor.report(focusEvidence(focusCase));
  }
}

const activeFocus = () => focusCases.find(({ element }) => element === document.activeElement && element.matches(":focus-visible"));
const stateReady = () => Boolean(activeFocus()) && pointer.matches(":hover");
let settled = false;
let announced = false;

async function settle() {
  const focusCase = activeFocus();
  if (!announced || settled || !stateReady() || !focusCase) return;
  await frames();
  if (settled || !stateReady()) return;
  const focus = getComputedStyle(focusCase.element);
  if (focus.outlineStyle !== "solid" || parseFloat(focus.outlineWidth) < 2 || parseFloat(focus.outlineOffset) < 1) {
    monitor.report("invalid keyboard focus outline");
    return;
  }
  settled = true;
  const hover = pointer.getBoundingClientRect();
  const focused = focusCase.element.getBoundingClientRect();
  const hoverColor = hexColor(parseColor(getComputedStyle(pointer).backgroundColor));
  const backdrop = hexColor(parseColor(getComputedStyle(document.body).backgroundColor));
  if (hoverColor === backdrop) {
    monitor.report("invalid hover fill");
    return;
  }
  const offset = parseFloat(focus.outlineOffset) || 0;
  const width = parseFloat(focus.outlineWidth) || 0;
  monitor.report([
    "settled",
    Math.floor(hover.left + 4),
    Math.floor(hover.top + hover.height / 2),
    hoverColor,
    Math.floor(focused.left - offset - width / 2),
    Math.floor(focused.top + focused.height / 2),
    backdrop,
  ].join(" "));
}

if (!standalone) {
  document.addEventListener("focusin", reportFocus);
  document.addEventListener("focusin", settle);
  document.addEventListener("pointerover", settle);
  document.addEventListener("keydown", async (event) => {
    if (event.key !== "F9") return;
    event.preventDefault();
    await frames();
    monitor.report(settled && stateReady() && monitor.violations.length === 0 ? "verified" : "invalid capture state");
  });
}

await document.fonts.ready;
await frames();
if (!standalone && params.get("probe") !== "not-ready") {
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
