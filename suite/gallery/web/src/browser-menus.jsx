import { Button, ContextMenu, DropdownMenu } from "@frostyard/frostui/controls";
import { useRef, useState } from "react";

const actions = [
  { id: "copy", label: "Copy" },
  { id: "rename", label: "Rename" },
  { id: "export", label: "Export" },
  { id: "archive", label: "Archive", disabled: true },
];

export function BrowserMenus() {
  const [selected, setSelected] = useState("");
  const [contextOpen, setContextOpen] = useState(false);
  const menuButton = useRef(null);
  return (
    <section id="browser-menus" aria-labelledby="browser-menus-title" data-selection={selected} onKeyDown={(event) => {
      if (event.key !== "g" || contextOpen) return;
      menuButton.current.focus();
      setContextOpen(true);
    }}>
      <h2 id="browser-menus-title">Browser menus</h2>
      <DropdownMenu label="File actions" trigger={<Button ref={menuButton} id="menu-button">File actions</Button>} items={actions} onSelect={setSelected} />
      <ContextMenu label="Draft actions" className="menu-region" items={actions} onSelect={setSelected} open={contextOpen} onOpenChange={setContextOpen}>
        Draft preview
      </ContextMenu>
    </section>
  );
}

export function checkBrowserMenuKeys({ showMenus, frames, monitor }) {
  const button = () => document.getElementById("menu-button");
  const region = () => document.querySelector(".menu-region");
  const scope = () => document.getElementById("browser-menus");
  const dropdown = () => document.querySelector('[data-slot="dropdown-menu-content"]');
  const context = () => document.querySelector('[data-slot="context-menu-content"]');
  const focused = (name) => document.activeElement?.getAttribute("role") === "menuitem" &&
    document.activeElement?.textContent === name;
  const restored = (element) => !dropdown() && !context() && document.activeElement === element;
  const inViewport = (box) => box.left >= 0 && box.top >= 0 && box.right <= innerWidth && box.bottom <= innerHeight;
  function paint(label, element) {
    const box = element.getBoundingClientRect();
    const color = getComputedStyle(element).backgroundColor.match(/\d+/g).slice(0, 3)
      .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
    return `${label} ${Math.ceil(box.right - 5)} ${Math.floor(box.top + box.height / 2)} ${color}`;
  }
  function dropdownAnchored() {
    if (!dropdown() || !focused("Copy")) return false;
    const anchor = button().getBoundingClientRect();
    const popup = dropdown().getBoundingClientRect();
    return inViewport(popup) && Math.abs(popup.left - anchor.left) <= 2 &&
      Math.abs(popup.top - anchor.bottom) <= 2 && getComputedStyle(document.activeElement).borderTopLeftRadius === "4px";
  }
  const steps = [
    ["m", "menus-ready", () => document.activeElement === button(), () => { showMenus(); button().focus(); }],
    ["ArrowDown", () => paint("dropdown-open", document.activeElement), dropdownAnchored],
    ["ArrowDown", "dropdown-arrow", () => focused("Rename")],
    ["e", "dropdown-typeahead", () => focused("Export")],
    ["Enter", "dropdown-selected", () => restored(button()) && scope().dataset.selection === "export"],
    ["Tab", () => {
      const box = region().getBoundingClientRect();
      return `context-ready ${Math.floor(box.left + box.width / 3)} ${Math.floor(box.top + box.height / 2)}`;
    }, () => document.activeElement === region()],
    ["Escape", "context-restored", () => restored(region()) && scope().dataset.selection === "export"],
    ["F10", "context-keyboard-open", () => !!context()],
    ["ArrowDown", "context-arrow", () => focused("Copy")],
    ["Enter", "context-selected", () => restored(region()) && scope().dataset.selection === "copy"],
    ["g", "context-controlled-open", () => context()?.contains(document.activeElement)],
    ["Escape", "context-controlled-restored", () => restored(button()) && scope().dataset.selection === "copy"],
  ];
  let next = 0;
  document.addEventListener("keydown", async (event) => {
    const step = steps[next];
    if (!event.isTrusted || event.key !== step?.[0]) return;
    next += 1;
    const [key, result, settle, setup] = step;
    if (key === "m") event.preventDefault();
    setup?.();
    do { await frames(); } while (!settle() && monitor.violations.length === 0);
    if (!monitor.violations.length) monitor.report(typeof result === "function" ? result() : result);
  }, true);
  document.addEventListener("contextmenu", async (event) => {
    if (!event.isTrusted || next !== 6 || !region()?.contains(event.target)) return;
    const { clientX, clientY } = event;
    await frames();
    const popup = context();
    const box = popup?.getBoundingClientRect();
    if (!box || !inViewport(box) || Math.abs(box.left - clientX) > 2 || Math.abs(box.top - clientY) > 2) {
      monitor.report("invalid pointer menu position");
      return;
    }
    monitor.report(paint("context-open", popup));
  }, true);
}
