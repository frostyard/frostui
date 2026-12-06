import { type JobsEvent, type JobsSnapshot, JobsSource, jobsEventName } from "@frostyard/frostui/controls";
import { expect, it, vi } from "vitest";

function deferredSnapshot() {
  let resolve!: (snapshot: JobsSnapshot) => void;
  let reject!: (error: Error) => void;
  const promise = new Promise<JobsSnapshot>((accept, fail) => {
    resolve = accept;
    reject = fail;
  });
  return { promise, resolve, reject };
}

function snapshot(sequence: number): JobsSnapshot {
  return {
    sequence,
    state: { current: 0, batch: [], batchDone: 0, stopping: false, history: [] },
    lines: [],
    lineLimit: 2,
  };
}

function consoleEvent(sequence: number, text = String(sequence)): JobsEvent {
  return { sequence, lines: [{ id: sequence, level: "output", text }] };
}

function transport() {
  const listeners = new Set<(event: JobsEvent) => void>();
  const reads: ReturnType<typeof deferredSnapshot>[] = [];
  const stop = vi.fn();
  const calls: string[] = [];
  const source = new JobsSource({
    snapshot() {
      calls.push("snapshot");
      const read = deferredSnapshot();
      reads.push(read);
      return read.promise;
    },
    subscribe(receive) {
      calls.push("subscribe");
      listeners.add(receive);
      return () => {
        listeners.delete(receive);
        stop();
      };
    },
  });
  return {
    calls,
    source,
    numberOfReads: () => reads.length,
    read(index: number) {
      const read = reads[index];
      if (read === undefined) throw new Error(`Missing snapshot read ${index}`);
      return read;
    },
    stop,
    send(event: JobsEvent) {
      for (const receive of listeners) receive(event);
    },
    listeners,
  };
}

async function respond(read: ReturnType<typeof deferredSnapshot>, value: JobsSnapshot) {
  read.resolve(value);
  await read.promise;
}

it("JobsSource: a gap asks for a snapshot", async () => {
  const { source, read, numberOfReads, send } = transport();
  const seen: JobsSnapshot[] = [];
  const stop = source.subscribe((value) => seen.push(value));
  await respond(read(0), snapshot(0));
  send(consoleEvent(1));
  send(consoleEvent(3));
  expect(numberOfReads()).toBe(2);
  expect(seen.map(({ sequence }) => sequence)).toEqual([0, 1]);

  send(consoleEvent(4));
  send(consoleEvent(2, "late"));
  await respond(read(1), {
    ...snapshot(3),
    lines: [{ id: 3, level: "warn", text: "from the snapshot" }],
  });
  expect(seen.map(({ sequence }) => sequence)).toEqual([0, 1, 3, 4]);
  send(consoleEvent(4, "replay"));
  send(consoleEvent(5));
  expect(numberOfReads()).toBe(2);
  expect(seen.at(-1)?.lines.map(({ text }) => text)).toEqual(["4", "5"]);
  send({ sequence: 6, clear: true });
  expect(seen.at(-1)?.lines).toEqual([]);
  stop();
});

it("JobsSource: gives the initial snapshot first, then applies buffered events", async () => {
  const { calls, source, read, send } = transport();
  const publish = vi.fn();
  const stop = source.subscribe(publish);
  expect(calls).toEqual(["subscribe", "snapshot"]);
  send(consoleEvent(4));
  send(consoleEvent(2));
  send({ sequence: 3, state: { ...snapshot(3).state, batchDone: 2 } });
  expect(publish).not.toHaveBeenCalled();
  await respond(read(0), snapshot(2));
  expect(publish.mock.calls.map(([{ sequence }]) => sequence)).toEqual([2, 3, 4]);
  expect(publish.mock.lastCall?.[0].state.batchDone).toBe(2);
  expect(publish.mock.lastCall?.[0].lines.map(({ text }: { text: string }) => text)).toEqual(["4"]);
  stop();
});

it("JobsSource: superseded listeners and snapshot replies cannot affect a resubscription", async () => {
  const { source, read, numberOfReads, send, listeners, stop } = transport();
  const oldPublish = vi.fn();
  const unsubscribe = source.subscribe(oldPublish);
  const [lateListener] = listeners;
  unsubscribe();
  unsubscribe();
  const publish = vi.fn();
  const stopNew = source.subscribe(publish);

  if (!lateListener) throw new Error("Expected a transport listener");
  lateListener(consoleEvent(7));
  await respond(read(0), snapshot(7));
  expect(oldPublish).not.toHaveBeenCalled();
  expect(publish).not.toHaveBeenCalled();
  await respond(read(1), snapshot(10));
  send(consoleEvent(9));
  send(consoleEvent(11));
  expect(publish.mock.calls.map(([{ sequence }]) => sequence)).toEqual([10, 11]);
  expect(numberOfReads()).toBe(2);
  stopNew();
  expect(stop).toHaveBeenCalledTimes(2);
});

it("JobsSource: stale snapshots do not roll back state or spin on the same gap", async () => {
  const { source, read, numberOfReads, send } = transport();
  const seen: JobsSnapshot[] = [];
  const stop = source.subscribe((value) => seen.push(value));
  await respond(read(0), snapshot(5));
  send(consoleEvent(7));
  await respond(read(1), snapshot(4));
  expect(seen.map(({ sequence }) => sequence)).toEqual([5]);
  expect(numberOfReads()).toBe(2);
  send(consoleEvent(7));
  expect(numberOfReads()).toBe(2);
  send(consoleEvent(6));
  expect(seen.map(({ sequence }) => sequence)).toEqual([5, 6, 7]);
  stop();
});

it("JobsSource: reports a failed read and recovers when new events arrive", async () => {
  const { source, read, send } = transport();
  const publish = vi.fn();
  const onError = vi.fn();
  const stop = source.subscribe(publish, onError);
  const error = new Error("Snapshot unavailable");
  read(0).reject(error);
  await read(0).promise.catch(() => {});
  expect(onError).toHaveBeenCalledWith(error);
  send(consoleEvent(2));
  await respond(read(1), snapshot(2));
  expect(publish).toHaveBeenCalledExactlyOnceWith(snapshot(2));
  stop();
});

it("JobsSource: exports the suite:jobs wire event name", () => {
  expect(jobsEventName).toBe("suite:jobs");
});

it.each([false, true])("JobsSource: drains a repaired gap after rejection (retry: %s)", async (retry) => {
  const { source, read, numberOfReads, send } = transport();
  const seen: number[] = [];
  const onError = vi.fn();
  const stop = source.subscribe(({ sequence }) => seen.push(sequence), onError);
  const error = new Error("Snapshot unavailable");
  async function reject(index: number) {
    const refresh = read(index);
    refresh.reject(error);
    await refresh.promise.catch(() => {});
  }

  await respond(read(0), snapshot(5));
  send(consoleEvent(7));
  if (retry) {
    send(consoleEvent(8));
    await reject(1);
    expect(numberOfReads()).toBe(3);
  }
  send(consoleEvent(6));
  await reject(retry ? 2 : 1);
  expect(seen).toEqual(retry ? [5, 6, 7, 8] : [5, 6, 7]);
  expect(numberOfReads()).toBe(retry ? 3 : 2);
  expect(onError).toHaveBeenCalledTimes(retry ? 2 : 1);
  expect(onError).toHaveBeenLastCalledWith(error);
  stop();
});
