import { useRef, useState } from "react";
import { Badge } from "./Badge.js";
import { Button } from "./Button.js";

export interface CodeBlockProps {
  text: string;
  copyLabel?: string;
  copiedLabel?: string;
  copyErrorLabel?: string;
}

/** Plain preformatted text with a native Copy button and live feedback. */
export function CodeBlock({
  text,
  copyLabel = "Copy",
  copiedLabel = "Copied",
  copyErrorLabel = "Could not copy",
}: CodeBlockProps) {
  const copying = useRef(false);
  const [feedback, setFeedback] = useState<{ text: string; copied: boolean } | null>(null);
  const message = feedback?.text === text ? (feedback.copied ? copiedLabel : copyErrorLabel) : "";

  async function copy() {
    if (copying.current) return;
    copying.current = true;
    setFeedback(null);
    try {
      await navigator.clipboard.writeText(text);
      setFeedback({ text, copied: true });
    } catch {
      setFeedback({ text, copied: false });
    } finally {
      copying.current = false;
    }
  }

  return (
    <div
      data-slot="code-block"
      className="grid min-w-0 gap-ui-pad-x rounded-ui-control border border-ui-border bg-ui-code p-ui-pad-x text-ui-foreground"
    >
      <div className="flex flex-wrap items-center justify-end gap-ui-pad-x">
        <span role="status" aria-atomic="true">
          {message && <Badge>{message}</Badge>}
        </span>
        <Button onClick={copy}>{copyLabel}</Button>
      </div>
      <pre
        dir="ltr"
        // biome-ignore lint/a11y/noNoninteractiveTabindex: The code can overflow and must be keyboard-scrollable in WebKit.
        tabIndex={0}
        className="m-0 min-w-0 overflow-auto text-start font-mono text-list-preview focus-visible:[outline-width:var(--focus-ring-width)] focus-visible:outline-solid focus-visible:outline-ui-ring"
      >
        <code>{text}</code>
      </pre>
    </div>
  );
}
