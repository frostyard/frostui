import { Resizable, SourceList } from "@frostyard/frostui/controls";
import { useState } from "react";

const sections = [
  { id: "library", label: "Library", items: [{ id: "inbox", label: "Inbox", count: 12 }, { id: "drafts", label: "Drafts", count: 0 }] },
  { id: "saved", label: "Saved", items: [{ id: "archive", label: "Archive", disabled: true }] },
];
const items = sections.flatMap((section) => section.items);

export function PanesSourceListExample({ narrow }) {
  const [selectedId, setSelectedId] = useState("inbox");
  const [sizes, setSizes] = useState(narrow ? { sources: 67, content: 33 } : { sources: 44, content: 56 });
  const selected = items.find(({ id }) => id === selectedId);

  return (
    <section aria-labelledby="panes-source-list-title">
      <h2 id="panes-source-list-title">Panes and source list</h2>
      <div className="panes-source-list" data-width={narrow ? "narrow" : "wide"}>
        <Resizable
          orientation={narrow ? "vertical" : "horizontal"}
          onSizesChange={setSizes}
          panes={[
            {
              id: "sources", size: sizes.sources, minSize: narrow ? 55 : 30, resizeLabel: "Resize collections",
              children: <SourceList label="Collections" sections={sections} selectedId={selectedId} onSelectionChange={setSelectedId} />,
            },
            {
              id: "content", size: sizes.content, minSize: 25, resizeLabel: "Resize preview",
              children: <div className="pane-preview"><h3>{selected.label}</h3><p>{selected.count ?? 4} items</p></div>,
            },
          ]}
        />
      </div>
    </section>
  );
}

export function checkPanesSourceListKeys({ showPanes, frames, monitor }) {
  const scene = () => document.querySelector(".panes-source-list");
  const handle = () => scene()?.querySelector("[role=separator]");
  const row = (label) => scene()?.querySelector(`button[aria-label="${label}"]`);
  const focused = (element) => element === document.activeElement && element?.matches(":focus-visible");

  document.addEventListener("keydown", async (event) => {
    if (!event.isTrusted) return;
    if (event.key === "p" || event.key === "w") {
      event.preventDefault();
      const narrow = event.key === "w";
      showPanes(narrow);
      handle().focus();
      await frames();
      const selected = scene().querySelector("[aria-current=true]");
      const archive = row("Archive");
      const archiveBox = archive?.getBoundingClientRect();
      const sidebar = scene().querySelector("nav").getBoundingClientRect();
      if (!archive?.disabled || Number(getComputedStyle(archive).opacity) >= 1 ||
        archiveBox.height <= 0 || archiveBox.bottom > sidebar.bottom) {
        monitor.report("invalid disabled source list row");
        return;
      }
      if (!selected || !focused(handle()) || handle().getAttribute("aria-valuenow") !== (narrow ? "67" : "44") ||
        handle().getAttribute("aria-orientation") !== (narrow ? "horizontal" : "vertical") ||
        scene().getBoundingClientRect().width !== (narrow ? 400 : 736)) {
        monitor.report("invalid panes layout or focus");
        return;
      }
      const box = selected.getBoundingClientRect();
      const color = getComputedStyle(selected).backgroundColor.match(/\d+/g).slice(0, 3)
        .map((value) => Number(value).toString(16).padStart(2, "0")).join("").toUpperCase();
      monitor.report(`panes-${narrow ? "narrow" : "wide"} ${Math.floor(box.left + box.width / 2)} ${Math.floor(box.top + 4)} ${color}`);
    } else if (scene() && event.key === "Home" && focused(handle())) {
      await frames();
      monitor.report(handle().getAttribute("aria-valuenow") === "30" && focused(handle()) ? "panes-resized" : "invalid resize or focus");
    } else if (scene() && event.code === "Tab" && event.shiftKey) {
      await frames();
      monitor.report(focused(row("Drafts")) ? "panes-item-focused" : "invalid source list keyboard focus");
    } else if (scene() && event.key === "Enter") {
      await frames();
      const drafts = row("Drafts");
      const title = scene().querySelector(".pane-preview h3");
      monitor.report(focused(drafts) && drafts.getAttribute("aria-current") === "true" && title.textContent === "Drafts"
        ? "panes-item-selected" : "invalid source list activation");
    }
  });
}
