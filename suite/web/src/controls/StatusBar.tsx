import type { ReactNode } from "react";

export interface StatusBarProps {
  label: string;
  children: ReactNode;
}

/** A named group for status items or other status displays. */
export function StatusBar({ label, children }: StatusBarProps) {
  return (
    // biome-ignore lint/a11y/useSemanticElements: This group conveys status and does not contain form fields.
    <div role="group" aria-label={label} data-slot="status-bar" className="ui-status-bar">
      {children}
    </div>
  );
}

export interface StatusBarItemProps {
  label: string;
  value: string;
}

/** A passive label and value, updated by the app. */
export function StatusBarItem({ label, value }: StatusBarItemProps) {
  return (
    <span data-slot="status-bar-item">
      <span className="ui-status-label">{label}:</span> {value}
    </span>
  );
}
