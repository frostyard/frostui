import { useId, useLayoutEffect, useRef, useState } from "react";
import { Button } from "./Button.js";
import { classes } from "./form-classes.js";
import { SearchField } from "./SearchField.js";
import { Empty } from "./States.js";
import { ToggleGroup } from "./ToggleGroup.js";

const levelLabels = {
  debug: "Debug",
  output: "Output",
  info: "Info",
  command: "Command",
  "dry-run": "Dry run",
  warn: "Warn",
  error: "Error",
} as const;

export type ConsoleLevel = keyof typeof levelLabels;
const allLevels = Object.keys(levelLabels) as ConsoleLevel[];

export interface ConsoleLine {
  id: string | number;
  level: ConsoleLevel;
  text: string;
  source?: string;
  /** An app-formatted timestamp, such as HH:mm:ss. */
  time?: string;
}

export interface ConsoleViewProps {
  /** Oldest first, with unique stable IDs. */
  lines: readonly ConsoleLine[];
  onClear: () => void;
  /** Defaults to the window's clipboard. May be asynchronous. */
  onCopy?: (text: string) => void | Promise<void>;
  onClose?: () => void;
  title?: string;
  subtitle?: string;
  emptyNote?: string;
  offeredLevels?: readonly ConsoleLevel[];
  className?: string;
}

export function ConsoleView({
  lines,
  onClear,
  onCopy,
  onClose,
  title = "Console",
  subtitle,
  emptyNote = "Commands and their output show here as they run.",
  offeredLevels = allLevels,
  className,
}: ConsoleViewProps) {
  const [levels, setLevels] = useState<string[]>(allLevels.filter((level) => level !== "debug"));
  const [query, setQuery] = useState("");
  const [follow, setFollow] = useState(true);
  const [copyStatus, setCopyStatus] = useState("");
  const output = useRef<HTMLElement>(null);
  const heading = useId();
  const needle = query.trim().toLowerCase();
  const shown = lines.filter(
    (line) =>
      offeredLevels.includes(line.level) &&
      levels.includes(line.level) &&
      (line.text.toLowerCase().includes(needle) || line.source?.toLowerCase().includes(needle)),
  );
  const newest = shown.at(-1)?.id;

  useLayoutEffect(() => {
    if (follow && newest !== undefined && output.current) output.current.scrollTop = output.current.scrollHeight;
  }, [follow, newest]);

  async function copyShown() {
    const text = shown
      .map(
        ({ time, level, source, text }) =>
          `${time ? `${time}  ` : ""}${levelLabels[level]}  ${source ? `[${source}] ` : ""}${text}\n`,
      )
      .join("");
    try {
      if (onCopy) await onCopy(text);
      else {
        const clipboard = output.current?.ownerDocument.defaultView?.navigator.clipboard;
        if (!clipboard) throw new Error("Clipboard unavailable");
        await clipboard.writeText(text);
      }
      setCopyStatus(`${title} copied`);
    } catch {
      setCopyStatus(`Could not copy ${title}`);
    }
  }

  return (
    <section className={classes("frostui-console-view", className)} aria-labelledby={heading}>
      <div className="frostui-console-controls">
        <div>
          <h2 id={heading}>{title}</h2>
          {subtitle && <div className="text-ui-muted">{subtitle}</div>}
        </div>
        <ToggleGroup
          aria-label="Levels"
          multiple
          options={offeredLevels.map((level) => ({ value: level, label: levelLabels[level] }))}
          value={levels}
          onValueChange={(values) =>
            setLevels([...levels.filter((level) => !offeredLevels.some((offered) => offered === level)), ...values])
          }
        />
        <SearchField
          className="frostui-console-filter"
          aria-label="Filter lines"
          placeholder="Filter lines"
          value={query}
          onValueChange={setQuery}
        />
        <Button variant="quiet" aria-pressed={follow} onClick={() => setFollow(!follow)}>
          Follow
        </Button>
        <Button variant="quiet" disabled={!shown.length} onClick={() => void copyShown()}>
          Copy shown lines
        </Button>
        <Button
          variant="quiet"
          disabled={!lines.length}
          onClick={() => {
            setCopyStatus("");
            onClear();
          }}
        >
          Clear output
        </Button>
        {onClose && (
          <Button variant="quiet" aria-label={`Close ${title}`} onClick={onClose}>
            Close
          </Button>
        )}
      </div>
      <div role="status" className="sr-only">
        {copyStatus}
      </div>
      {/* biome-ignore lint/a11y/noNoninteractiveTabindex: The scroll container needs keyboard access. */}
      <section ref={output} className="frostui-console-output" aria-label={`${title} output`} tabIndex={0}>
        {shown.length ? (
          <ol className="frostui-console-lines">
            {shown.map(({ id, level, text, time }) => (
              <li key={id} data-level={level}>
                {time && <span className="text-ui-muted">{time}</span>}
                <span className="frostui-console-level">{levelLabels[level]}</span>
                <span className="frostui-console-text">
                  {level === "command" ? "$ " : ""}
                  {text}
                </span>
              </li>
            ))}
          </ol>
        ) : lines.length ? (
          <Empty title="No matching lines" />
        ) : (
          <Empty title="Nothing yet" description={emptyNote} />
        )}
      </section>
    </section>
  );
}
