import type { DialogRootActions } from "@base-ui/react/dialog";
import { CommandGroup, CommandInput, CommandItem, CommandList, CommandRoot } from "cmdk";
import { type ReactNode, useId, useLayoutEffect, useRef, useState } from "react";
import { Dialog, type DialogProps } from "./Dialog.js";
import { textEntry } from "./form-classes.js";
import { filterCommands, groupCommands, trimQuery } from "./match.js";

export type PaletteItem = {
  id: string;
  title: string;
  group?: string;
  hint?: string;
  detail?: string;
  disabled?: boolean;
  run: () => void;
};

export type PaletteQuery = {
  id: number;
  sourceId: string;
  text: string;
  signal: AbortSignal;
  reply: (items: readonly PaletteItem[]) => boolean;
  fail: (message: string) => boolean;
};

export type PaletteSource = {
  id: string;
  title: string;
  query: (request: PaletteQuery) => void | Promise<void>;
};

export type CommandPaletteProps = Omit<DialogProps, "children" | "initialFocus" | "actionsRef" | "title"> & {
  title?: string;
  searchLabel?: string;
  placeholder?: string;
  commands?: readonly PaletteItem[];
  sources?: readonly PaletteSource[];
};

type Answer = { items: readonly PaletteItem[] } | { error: string };
const noItems: readonly PaletteItem[] = [];
const noSources: readonly PaletteSource[] = [];

export function CommandPalette({
  title = "Command palette",
  searchLabel = "Search commands",
  placeholder = "Type a command or search…",
  commands = noItems,
  sources = noSources,
  open,
  defaultOpen = false,
  onOpenChange,
  ...dialog
}: CommandPaletteProps) {
  const [internalOpen, setOpen] = useState(defaultOpen);
  const shown = open ?? internalOpen;
  const input = useRef<HTMLInputElement>(null);
  const actions = useRef<DialogRootActions>(null);
  const sequence = useRef(0);
  const pending = useRef<(() => void) | null>(null);

  useLayoutEffect(() => {
    if (shown || !pending.current) return;
    const run = pending.current;
    pending.current = null;
    run();
  }, [shown]);

  return (
    <Dialog
      {...dialog}
      title={title}
      open={shown}
      initialFocus={input}
      actionsRef={actions}
      onOpenChange={(next, details) => {
        onOpenChange?.(next, details);
        if (details.isCanceled || details.reason !== "imperative-action") pending.current = null;
        if (!details.isCanceled && open === undefined) setOpen(next);
      }}
    >
      {shown && (
        <PaletteResults
          commands={commands}
          sources={sources}
          sequence={sequence}
          searchLabel={searchLabel}
          placeholder={placeholder}
          input={input}
          choose={(item) => {
            pending.current = item.run;
            actions.current?.close();
          }}
        />
      )}
    </Dialog>
  );
}

function PaletteResults({
  commands,
  sources,
  sequence,
  searchLabel,
  placeholder,
  input,
  choose,
}: {
  commands: readonly PaletteItem[];
  sources: readonly PaletteSource[];
  sequence: React.RefObject<number>;
  searchLabel: string;
  placeholder: string;
  input: React.RefObject<HTMLInputElement | null>;
  choose: (item: PaletteItem) => void;
}) {
  const rowId = useId();
  const [draft, setDraft] = useState("");
  const query = trimQuery(draft);
  const [result, setResult] = useState<{ query: string; sources: typeof sources; answers: Map<string, Answer> }>();
  const answers = result?.query === query && result.sources === sources ? result.answers : undefined;

  useLayoutEffect(() => {
    if (!sources.length) return;
    const controller = new AbortController();
    const { signal } = controller;
    const id = ++sequence.current;
    setResult({ query, sources, answers: new Map() });
    for (const source of sources) {
      const publish = (answer: Answer) => {
        if (signal.aborted) return false;
        setResult((current) => {
          if (signal.aborted || !current) return current;
          return { ...current, answers: new Map(current.answers).set(source.id, answer) };
        });
        return true;
      };
      const fail = (message: string) => publish({ error: message });
      const failed = (error: unknown) => fail(error instanceof Error ? error.message : String(error));
      try {
        void source
          .query({ id, sourceId: source.id, text: query, signal, reply: (items) => publish({ items }), fail })
          ?.catch(failed);
      } catch (error) {
        failed(error);
      }
    }
    return () => controller.abort();
  }, [query, sources, sequence]);

  const seen = new Set<string>();
  const candidates: PaletteItem[] = [];
  function add(items: readonly PaletteItem[], group?: string) {
    for (const item of items) {
      if (seen.has(item.id)) continue;
      seen.add(item.id);
      candidates.push(!item.group && group ? { ...item, group } : item);
    }
  }
  add(commands);
  const statuses: ReactNode[] = [];
  for (const source of sources) {
    const answer = answers?.get(source.id);
    if (answer && "items" in answer) add(answer.items, source.title);
    if (!answer) statuses.push(<div key={source.id}>{source.title} — Searching…</div>);
    else if ("error" in answer)
      statuses.push(
        <div key={source.id}>
          {source.title} — {answer.error}
        </div>,
      );
    else if (!answer.items.length) statuses.push(<div key={source.id}>{source.title} — No results</div>);
  }
  const items = filterCommands(candidates, query);
  const renderRow = (item: PaletteItem) => (
    <CommandItem
      asChild
      key={item.id}
      value={JSON.stringify(item.id)}
      disabled={item.disabled ?? false}
      onSelect={() => choose(item)}
      className="flex min-h-ui-control-h cursor-default items-center gap-ui-pad-x rounded-ui-control px-ui-pad-x text-sidebar-row aria-selected:bg-ui-hover aria-disabled:opacity-50"
    >
      {/* cmdk reads the DOM ID. Keep it when the option moves out of its group. */}
      <div id={`${rowId}-${encodeURIComponent(JSON.stringify(item.id))}`}>
        {item.title}
        {item.detail && <span className="text-ui-muted">{item.detail}</span>}
      </div>
    </CommandItem>
  );

  return (
    <CommandRoot label={searchLabel} shouldFilter={false}>
      <CommandInput
        ref={input}
        value={draft}
        onValueChange={setDraft}
        placeholder={placeholder}
        className={`h-ui-control-h ${textEntry}`}
      />
      <CommandList label="Commands" className="mt-ui-pad-x max-h-[calc(var(--ui-control-h)*6)] overflow-y-auto">
        {query
          ? items.map(renderRow)
          : [...groupCommands(items)].map(([group, rows]) =>
              group ? (
                <CommandGroup
                  key={group}
                  heading={group}
                  className="[&_[cmdk-group-heading]]:px-ui-pad-x [&_[cmdk-group-heading]]:text-sidebar-section [&_[cmdk-group-heading]]:text-ui-muted"
                >
                  {rows.map(renderRow)}
                </CommandGroup>
              ) : (
                rows.map(renderRow)
              ),
            )}
      </CommandList>
      <div role="status" className="text-sidebar-row text-ui-muted">
        {statuses}
        {items.length === 0 && sources.every(({ id }) => answers?.has(id)) && <div>No commands match</div>}
      </div>
    </CommandRoot>
  );
}
