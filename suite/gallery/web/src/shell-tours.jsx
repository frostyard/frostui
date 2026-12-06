import { useState } from "react";
import { PaneWorkspace, SourceList, Wizard } from "@frostyard/frostui/controls";
import { CommandCenterTour, checkCommandCenter } from "./command-center.jsx";
import { visibleInWindow } from "./readiness.js";

const pages = [
  { id: "project", title: "Name the project", label: "Project name", value: "Field notes" },
  { id: "location", title: "Choose a location", label: "Project folder", value: "Documents / Field notes" },
  { id: "index", title: "Set up indexing", label: "File types", value: "Markdown and text" },
  { id: "review", title: "Review the project" },
];

function WizardTour() {
  const [index, setIndex] = useState(0);
  const [values, setValues] = useState(() => Object.fromEntries(pages.slice(0, -1).map(({ id, value }) => [id, value])));
  const [complete, setComplete] = useState(false);
  const page = pages[index];
  const lastPage = index === pages.length - 1;
  return (
    <Wizard className="gallery-shell" windowTitle="Project setup" title={page.title} activeStepId={page.id}
      steps={pages.map(({ id, title }, i) => ({ id, label: title, state: i < index || complete ? "done" : "waiting" }))}
      labels={{ steps: "Setup steps", progress: "Page progress", back: "Back", next: lastPage ? "Finish" : "Next", cancel: "Cancel" }}
      onBack={() => setIndex(Math.max(index - 1, 0))}
      onNext={() => lastPage ? setComplete(true) : setIndex(index + 1)}
      onCancel={() => { setIndex(0); setComplete(false); }}>
      {page.label ? (
        <label className="gallery-wizard-field">
          {page.label}
          <input value={values[page.id]} onChange={(event) => setValues({ ...values, [page.id]: event.target.value })} />
        </label>
      ) : (
        <>
          <dl className="gallery-wizard-review">
            {pages.slice(0, -1).map(({ id, label }) => <div key={id}><dt>{label}</dt><dd>{values[id]}</dd></div>)}
          </dl>
          {complete && <p role="status">Project is ready.</p>}
        </>
      )}
    </Wizard>
  );
}

const workspaceFiles = {
  overview: { name: "Overview.md", body: "Field notes from the north trail." },
  checklist: { name: "Checklist.md", body: "Pack the field guide and spare batteries." },
};

function WorkspaceTour() {
  const [selected, setSelected] = useState("overview");
  const [sizes, setSizes] = useState({ files: 25, preview: 50, details: 25 });
  const file = workspaceFiles[selected];
  return (
    <PaneWorkspace className="gallery-shell" toolbar={<strong>Project workspace</strong>} closeLabel="Close pane"
      onSizesChange={setSizes}
      sidebar={{
        id: "files", label: "Files", size: sizes.files, minSize: 20,
        children: <SourceList label="Project files" selectedId={selected} onSelectionChange={setSelected}
          sections={[{ id: "files", label: "Field notes", items: Object.entries(workspaceFiles).map(
            ([id, { name }]) => ({ id, label: name }),
          ) }]} />,
      }}
      panes={[
        { id: "preview", label: "Preview", size: sizes.preview, minSize: 30, resizeLabel: "Resize preview",
          children: <div className="pane-preview"><h2>{file.name}</h2><p>{file.body}</p></div> },
        { id: "details", label: "Details", size: sizes.details, minSize: 20, resizeLabel: "Resize details",
          children: <div className="pane-preview"><h2>File details</h2><p>Markdown document</p></div> },
      ]}
    />
  );
}

export function checkShellTourKeys({ show, frames, monitor, capture }) {
  async function wizard() {
    show(<WizardTour />);
    if (!capture) return;
    for (const [index, page] of pages.entries()) {
      const pageReady = () => {
        const active = document.querySelector('[aria-label="Page progress"] [aria-current="step"]');
        const title = document.querySelector('.frostui-wizard-page [data-slot="page-header-title"]');
        const input = document.querySelector(".gallery-wizard-field input");
        const review = [...document.querySelectorAll(".gallery-wizard-review dd")];
        return active?.textContent === page.title && visibleInWindow(active) &&
          title?.textContent === page.title && visibleInWindow(title) &&
          (page.label ? input?.value === page.value && visibleInWindow(input) :
            pages.slice(0, -1).every(({ value }, i) => review[i]?.textContent === value && visibleInWindow(review[i])));
      };
      while (!pageReady()) await frames();
      if (index === 0) {
        [...document.querySelectorAll('[data-slot="wizard-footer"] button')]
          .find((button) => button.textContent === "Next").focus();
      }
      await frames();
      monitor.report(`wizard-page-${index + 1}`);
    }
  }

  async function workspace() {
    show(<WorkspaceTour />);
    if (!capture) return;
    const pane = (name) => document.querySelector(`[data-slot="pane-workspace"] :is(aside,section)[aria-label="${name}"]`);
    const panesReady = () => {
      const files = pane("Files");
      const preview = pane("Preview");
      const details = pane("Details");
      const selected = files?.querySelector('[aria-current="true"][aria-label="Overview.md"]');
      const previewText = preview?.querySelector("p");
      const detailsText = details?.querySelector("p");
      return visibleInWindow(selected) &&
        previewText?.textContent === workspaceFiles.overview.body && visibleInWindow(previewText) &&
        detailsText?.textContent === "Markdown document" && visibleInWindow(detailsText) &&
        files.getBoundingClientRect().right < preview.getBoundingClientRect().left &&
        preview.getBoundingClientRect().right < details.getBoundingClientRect().left;
    };
    while (!panesReady()) await frames();
    await frames();
    monitor.report("pane-workspace");
  }

  const tours = {
    1: () => checkCommandCenter({ showCommandCenter: (jobs) => show(<CommandCenterTour jobs={jobs} monitor={monitor} />),
      frames, monitor, capture }),
    2: wizard,
    3: workspace,
  };
  document.addEventListener("keydown", (event) => {
    if (!event.isTrusted || event.repeat || event.altKey || event.ctrlKey || event.metaKey ||
      (event.target instanceof Element && event.target.closest('input, textarea, [contenteditable], [aria-modal="true"]'))) return;
    if (Object.hasOwn(tours, event.key)) {
      void tours[event.key]().catch((error) => monitor.report(`invalid gallery tour: ${error.message}`));
    }
  });
}
