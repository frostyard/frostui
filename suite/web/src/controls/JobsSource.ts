import type { ConsoleLine } from "./ConsoleView.js";

export const jobsEventName = "suite:jobs";

export type JobStatus = "queued" | "running" | "done" | "failed" | "canceled";

export interface JobView {
  readonly id: number;
  readonly title: string;
  readonly source?: string;
  readonly key?: string;
  readonly unstoppable: boolean;
  readonly state: JobStatus;
  /** 0–1, or -1 when progress is unknown. */
  readonly fraction: number;
  readonly status?: string;
  readonly error?: string;
}

export interface JobsState {
  readonly current: number;
  readonly batch: readonly JobView[];
  readonly batchDone: number;
  readonly stopping: boolean;
  readonly history: readonly JobView[];
}

export interface JobsSnapshot {
  readonly sequence: number;
  readonly state: JobsState;
  readonly lines: readonly ConsoleLine[];
  readonly lineLimit: number;
}

export interface JobsEvent {
  readonly sequence: number;
  readonly state?: JobsState;
  readonly lines?: readonly ConsoleLine[];
  readonly clear?: boolean;
}

export interface JobsTransport {
  snapshot(): Promise<JobsSnapshot>;
  subscribe(receive: (event: JobsEvent) => void): () => void;
}

// An unusually busy stream can outrun an outstanding snapshot. Retaining
// its newest event still exposes any remaining gap after the snapshot.
const bufferLimit = 256;

/** Turns an injected job event transport into snapshot-first subscriptions. */
export class JobsSource {
  private readonly transport: JobsTransport;

  constructor(transport: JobsTransport) {
    this.transport = transport;
  }

  subscribe(publish: (snapshot: JobsSnapshot) => void, onError?: (error: unknown) => void): () => void {
    let active = true;
    let requesting = false;
    let draining = false;
    let current: JobsSnapshot | undefined;
    let revision = 0;
    let requestedRevision = -1;
    let requestedSequence: number | undefined;
    const pending = new Map<number, JobsEvent>();

    const deliver = (snapshot: JobsSnapshot) => {
      current = snapshot;
      publish(snapshot);
    };

    const request = async () => {
      if (!active || requesting) return;
      // The same stale response must not cause an endless request loop.
      if (revision === requestedRevision && current?.sequence === requestedSequence) return;
      requestedRevision = revision;
      requestedSequence = current?.sequence;
      requesting = true;

      let snapshot: JobsSnapshot;
      try {
        snapshot = await this.transport.snapshot();
      } catch (error) {
        requesting = false;
        if (active) {
          onError?.(error);
          if (current !== undefined) drain();
          else if (revision !== requestedRevision) void request();
        }
        return;
      }
      if (!active) return;
      if (current === undefined || snapshot.sequence > current.sequence) {
        for (const sequence of pending.keys()) {
          if (sequence <= snapshot.sequence) pending.delete(sequence);
        }
        deliver(snapshot);
      }
      requesting = false;
      drain();
    };

    function drain() {
      if (!active || requesting || draining || current === undefined) return;
      draining = true;
      try {
        while (active) {
          const next = pending.get(current.sequence + 1);
          if (!next) break;
          pending.delete(next.sequence);
          const lines = next.clear ? [] : current.lines;
          deliver({
            ...current,
            sequence: next.sequence,
            state: next.state ?? current.state,
            lines: next.lines ? [...lines, ...next.lines].slice(-current.lineLimit) : lines,
          });
        }
      } finally {
        draining = false;
      }
      if (pending.size > 0) void request();
    }

    const unsubscribe = this.transport.subscribe((event) => {
      if (!active || event.sequence <= (current?.sequence ?? -1) || pending.has(event.sequence)) return;
      revision++;
      if (pending.size >= bufferLimit) {
        for (const buffered of pending.values()) {
          if (buffered.sequence > event.sequence) event = buffered;
        }
        pending.clear();
      }
      pending.set(event.sequence, event);
      if (current === undefined && requestedRevision !== -1) void request();
      else drain();
    });
    void request();

    return () => {
      if (!active) return;
      active = false;
      pending.clear();
      unsubscribe();
    };
  }
}
