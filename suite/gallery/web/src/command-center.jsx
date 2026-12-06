import { useEffect, useState } from "react";
import {
  Alert, Button, CommandCenter, JobCard, JobsSource, jobsEventName, PageHeader, StatusBarItem,
} from "@frostyard/frostui/controls";
import { visibleInWindow } from "./readiness.js";

const scannedLine = "Scanned 12 project files";
const indexedLine = "Indexed 12 project files";

async function request(path, options) {
  const response = await fetch(`./gallery-jobs/${path}`, options);
  if (!response.ok) throw new Error(`Gallery jobs ${path}: HTTP ${response.status}`);
  return response;
}

export async function galleryJobs(capture) {
  const events = window === window.top
    ? (await import(/* @vite-ignore */ new URL("/wails/runtime.js", location.href).href)).Events
    : await window.top.galleryJobEvents;
  const snapshots = [];
  let lastSequence, droppedSequence, gapSequence;
  const source = new JobsSource({
    async snapshot() {
      const afterGap = gapSequence;
      const response = await request("snapshot", { cache: "no-store" });
      const snapshot = await response.json();
      snapshots.push({ afterGap, snapshot });
      return snapshot;
    },
    subscribe(receive) {
      return events.On(jobsEventName, ({ data: event }) => {
        if (capture && droppedSequence === undefined && event.lines?.some(({ text }) => text === indexedLine)) {
          if (event.sequence !== lastSequence + 1) throw new Error("Expected a contiguous Wails event to drop");
          droppedSequence = event.sequence;
          return;
        }
        if (droppedSequence !== undefined && gapSequence === undefined) gapSequence = event.sequence;
        lastSequence = event.sequence;
        receive(event);
      });
    },
  });
  return {
    source,
    action: (action) => request(action, { method: "POST", headers: { "X-Gallery-Action": "jobs" } }),
    initial: () => snapshots.length === 1 && snapshots[0].snapshot.sequence === 0,
    live: (sequence) => snapshots.length === 1 && lastSequence === sequence && droppedSequence === undefined,
    recovered: (sequence) => {
      const fresh = snapshots[1];
      return snapshots.length === 2 && gapSequence === droppedSequence + 1 &&
        fresh.afterGap === gapSequence && fresh.snapshot.sequence === sequence && sequence === gapSequence &&
        fresh.snapshot.lines.some(({ text }) => text === indexedLine);
    },
  };
}

export function CommandCenterTour({ jobs, monitor }) {
  const [snapshot, setSnapshot] = useState();
  const [error, setError] = useState("");
  const reportError = (error) => {
    setError(error.message);
    monitor.report(`invalid gallery jobs: ${error.message}`);
  };
  useEffect(() => jobs.source.subscribe(setSnapshot, reportError), [jobs]);
  const state = snapshot?.state;
  const current = state?.batch.find((job) => job.id === state.current);
  const job = current ?? state?.history.at(-1);
  const action = current ? current.status === "Writing index" ? "finish" : "advance" : "start";
  const actionLabel = { start: "Run index job", advance: "Continue indexing", finish: "Finish job" }[action];
  const clear = () => void jobs.action("clear").catch(reportError);
  return (
    <CommandCenter
      className="gallery-shell"
      brand="Project tools"
      palette={{ commands: [{ id: "clear", title: "Clear console", run: clear }] }}
      menu={{ label: "Project tools menu", items: [{ id: "clear", label: "Clear console" }], onSelect: clear }}
      rail={{
        label: "Project tools",
        sections: [{ id: "project", label: "Project", items: [{ id: "index", label: "File index", count: state?.batch.length ?? 0 }] }],
        selectedId: "index",
        onSelectionChange: () => {},
      }}
      console={{ lines: snapshot?.lines ?? [], onClear: clear, offeredLevels: ["info", "output"] }}
      status={{
        label: "Job status",
        children: <StatusBarItem label="Index job" value={current ? `${current.status || "Starting"} (${Math.max(0, current.fraction) * 100}%)` : job?.state === "done" ? "Complete" : "Idle"} />,
      }}
    >
      <div className="gallery-command-page" data-sequence={snapshot?.sequence}>
        <div className="gallery-command-actions">
          <PageHeader title="File index" description="Build the searchable index for this project." />
          <Button id="gallery-job-action" variant="primary" disabled={!snapshot}
            onClick={() => void jobs.action(action).catch(reportError)}>{actionLabel}</Button>
          {error && <Alert variant="inline" message={error} />}
        </div>
        {job && <JobCard job={job} />}
      </div>
    </CommandCenter>
  );
}

function consoleLineVisible(text) {
  const output = document.querySelector('[aria-label="Console output"]');
  const line = [...(output?.querySelectorAll(".frostui-console-text") ?? [])]
    .find((node) => node.textContent.trim() === text);
  return visibleInWindow(line);
}

export async function checkCommandCenter({ showCommandCenter, frames, monitor, capture }) {
  const jobs = await galleryJobs(capture);
  showCommandCenter(jobs);
  if (!capture) return;

  const wait = async (stage, ready) => {
    while (!ready()) await frames();
    await frames();
    monitor.report(stage);
  };
  const sequence = () => Number(document.querySelector(".gallery-command-page").dataset.sequence);
  const statusShows = (text) => {
    const item = document.querySelector('[aria-label="Job status"] [data-slot="status-bar-item"]');
    return item?.textContent.includes(text) && visibleInWindow(item);
  };
  await wait("command-center-ready", () => {
    if (!jobs.initial() || sequence() !== 0 || !statusShows("Idle")) return false;
    document.getElementById("gallery-job-action").focus();
    return true;
  });
  const consolePane = () => document.querySelector(".frostui-command-center-console");
  const resizeHandle = () => document.querySelector('[aria-label="Resize console"]');
  let initialConsoleSize;
  await wait("command-center-console-ready", () => {
    if (!consolePane() || !resizeHandle()) return false;
    initialConsoleSize = Number(resizeHandle().getAttribute("aria-valuenow"));
    resizeHandle().focus();
    return true;
  });
  await wait("command-center-console-resized", () => {
    if (initialConsoleSize - Number(resizeHandle().getAttribute("aria-valuenow")) < 14) return false;
    document.getElementById("gallery-job-action").focus();
    return true;
  });
  await wait("command-center-job", () => jobs.live(sequence()) &&
    statusShows("Scanning files (25%)") && consoleLineVisible(scannedLine));
  await wait("command-center-recovered", () => jobs.recovered(sequence()) &&
    statusShows("Writing index (75%)") && consoleLineVisible(indexedLine));
  await wait("command-center-complete", () => statusShows("Complete"));
}
