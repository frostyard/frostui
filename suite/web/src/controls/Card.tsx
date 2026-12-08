import type { ComponentPropsWithRef, ReactNode } from "react";
import { classes } from "./form-classes.js";

const tightGap = "gap-[calc(var(--ui-pad-x)/2)]";

export interface CardProps extends Omit<ComponentPropsWithRef<"div">, "className" | "title"> {
  /** A heading for the card's own header. */
  title?: ReactNode;
  description?: ReactNode;
  /** Trailing header content, such as a quiet action. */
  actions?: ReactNode;
  footer?: ReactNode;
  size?: "default" | "sm";
  className?: string;
}

/**
 * A framed content surface with an optional header, actions and footer.
 * The card supplies no landmark or heading role; the caller chooses those.
 */
export function Card({
  title,
  description,
  actions,
  footer,
  size = "default",
  className,
  children,
  ...props
}: CardProps) {
  const hasHeader = title != null || description != null || actions != null;
  return (
    <div
      {...props}
      data-slot="card"
      data-size={size}
      className={classes(
        `flex min-w-0 flex-col gap-ui-pad-x rounded-ui-control border border-ui-border bg-ui-background
        text-sidebar-row text-ui-foreground ${size === "sm" ? "p-[calc(var(--ui-pad-x)*0.75)]" : "p-ui-pad-x"}`,
        className,
      )}
    >
      {hasHeader && (
        <div data-slot="card-header" className="grid min-w-0 grid-cols-[1fr_auto] items-start gap-ui-pad-x">
          <div className={classes("grid min-w-0", tightGap)}>
            {title != null && (
              <div data-slot="card-title" className="font-semibold">
                {title}
              </div>
            )}
            {description != null && (
              <div data-slot="card-description" className="text-list-preview text-ui-muted">
                {description}
              </div>
            )}
          </div>
          {actions != null && (
            <div data-slot="card-actions" className="flex shrink-0 items-center gap-ui-pad-x">
              {actions}
            </div>
          )}
        </div>
      )}
      {children != null && (
        <div data-slot="card-content" className="min-w-0">
          {children}
        </div>
      )}
      {footer != null && (
        <div data-slot="card-footer" className="border-t border-ui-border pt-ui-pad-x text-list-preview text-ui-muted">
          {footer}
        </div>
      )}
    </div>
  );
}

export interface PageHeaderProps extends Omit<ComponentPropsWithRef<"header">, "className" | "title"> {
  title: ReactNode;
  headingProps?: Pick<ComponentPropsWithRef<"h1">, "ref" | "tabIndex">;
  description?: ReactNode;
  actions?: ReactNode;
  className?: string;
}

/** The title block at the top of an app page, with optional actions. */
export function PageHeader({ title, description, actions, headingProps, className, ...props }: PageHeaderProps) {
  return (
    <header
      {...props}
      data-slot="page-header"
      className={classes("flex min-w-0 flex-wrap items-start justify-between gap-ui-pad-x", className)}
    >
      <div className={classes("grid min-w-0", tightGap)}>
        <h1 {...headingProps} data-slot="page-header-title" className="m-0 text-empty font-semibold text-ui-foreground">
          {title}
        </h1>
        {description != null && (
          <p data-slot="page-header-description" className="m-0 text-list-preview text-ui-muted">
            {description}
          </p>
        )}
      </div>
      {actions != null && (
        <div data-slot="page-header-actions" className="flex shrink-0 items-center gap-ui-pad-x">
          {actions}
        </div>
      )}
    </header>
  );
}

export interface SectionHeaderProps extends Omit<ComponentPropsWithRef<"div">, "className" | "title"> {
  title: ReactNode;
  description?: ReactNode;
  actions?: ReactNode;
  /** The heading level, so a section fits its page's outline. */
  level?: 2 | 3 | 4 | 5 | 6;
  className?: string;
}

/** A section's title row, with optional description and actions. */
export function SectionHeader({ title, description, actions, level = 2, className, ...props }: SectionHeaderProps) {
  const Heading = `h${level}` as "h2" | "h3" | "h4" | "h5" | "h6";
  return (
    <div
      {...props}
      data-slot="section-header"
      className={classes("flex min-w-0 flex-wrap items-center justify-between gap-ui-pad-x", className)}
    >
      <div className={classes("grid min-w-0", tightGap)}>
        <Heading data-slot="section-header-title" className="m-0 font-semibold text-ui-foreground">
          {title}
        </Heading>
        {description != null && (
          <p data-slot="section-header-description" className="m-0 text-list-preview text-ui-muted">
            {description}
          </p>
        )}
      </div>
      {actions != null && (
        <div data-slot="section-header-actions" className="flex shrink-0 items-center gap-ui-pad-x">
          {actions}
        </div>
      )}
    </div>
  );
}

export interface KeyValue {
  label: ReactNode;
  value: ReactNode;
}

export interface KeyValuesProps extends Omit<ComponentPropsWithRef<"dl">, "className"> {
  items: readonly KeyValue[];
  className?: string;
}

/** A definition list of labelled values, one per row. */
export function KeyValues({ items, className, ...props }: KeyValuesProps) {
  return (
    <dl {...props} data-slot="key-values" className={classes("grid min-w-0 gap-ui-pad-x", className)}>
      {items.map(({ label, value }, index) => (
        <div
          // biome-ignore lint/suspicious/noArrayIndexKey: labels are display nodes, not stable row IDs.
          key={index}
          data-slot="key-value"
          className="grid min-w-0 grid-cols-[minmax(0,1fr)_minmax(0,2fr)] items-baseline gap-ui-pad-x border-t border-ui-border pt-ui-pad-x first:border-t-0 first:pt-0"
        >
          <dt data-slot="key-value-label" className="text-list-preview text-ui-muted">
            {label}
          </dt>
          <dd data-slot="key-value-value" className="m-0 min-w-0">
            {value}
          </dd>
        </div>
      ))}
    </dl>
  );
}
