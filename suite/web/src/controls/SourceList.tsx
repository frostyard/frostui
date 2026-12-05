import { useId } from "react";
import { classes } from "./form-classes.js";

export interface SourceListItem {
  id: string;
  label: string;
  count?: number;
  disabled?: boolean;
}

export interface SourceListSection {
  id: string;
  label: string;
  items: readonly SourceListItem[];
}

export interface SourceListProps {
  label: string;
  sections: readonly SourceListSection[];
  selectedId: string | null;
  onSelectionChange: (id: string) => void;
  className?: string;
}

export function SourceList({ label, sections, selectedId, onSelectionChange, className }: SourceListProps) {
  const prefix = useId();

  return (
    <nav aria-label={label} className={classes("frostui-source-list", className)} data-slot="sidebar-content">
      {sections.map((section) => {
        const headingId = `${prefix}-section-${encodeURIComponent(section.id)}`;
        return (
          <div data-slot="sidebar-group" key={section.id}>
            <p className="text-sidebar-section" data-slot="sidebar-group-label" id={headingId}>
              {section.label}
            </p>
            <ul aria-labelledby={headingId} data-slot="sidebar-menu">
              {section.items.map(({ id, label: itemLabel, count, disabled }) => {
                const countId = `${prefix}-count-${encodeURIComponent(id)}`;
                const active = id === selectedId;
                return (
                  <li data-slot="sidebar-menu-item" key={id}>
                    <button
                      aria-current={active || undefined}
                      aria-describedby={count === undefined ? undefined : countId}
                      aria-label={itemLabel}
                      className="text-sidebar-row"
                      data-active={active}
                      data-slot="sidebar-menu-button"
                      disabled={disabled}
                      onClick={() => onSelectionChange(id)}
                      type="button"
                    >
                      <span data-slot="sidebar-menu-label">{itemLabel}</span>
                      {count !== undefined && (
                        <span data-slot="sidebar-menu-badge" id={countId}>
                          {count}
                        </span>
                      )}
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        );
      })}
    </nav>
  );
}
