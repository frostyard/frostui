import { type ReactNode, useState } from "react";
import { Card, KeyValues, PageHeader, SectionHeader } from "./Card.js";
import { classes } from "./form-classes.js";
import { SearchField } from "./SearchField.js";
import { SourceList } from "./SourceList.js";
import { Empty } from "./States.js";

export interface Setting {
  id: string;
  title: string;
  subtitle?: string;
  keywords?: string;
  /** Searchable text, also displayed at the end of the row when there is no control. */
  value?: string;
  /** An app-owned control with its own accessible name and state. */
  control?: ReactNode;
}

export interface SettingsGroup {
  id: string;
  title?: string;
  note?: string;
  settings?: readonly Setting[];
  values?: readonly { label: string; value: string }[];
}

export interface SettingsPage {
  id: string;
  title: string;
  keywords?: string;
  groups: readonly SettingsGroup[];
  /** Extra content shown on the selected page or when the entire page matches. */
  body?: ReactNode;
}

export interface SettingsLayoutProps {
  pages: readonly SettingsPage[];
  /** The app's current page. Falls back to the first page when no ID matches. */
  selectedId: string | null;
  onSelectionChange: (id: string) => void;
  className?: string;
}

function words(text: string): string[] {
  return (
    text
      .normalize("NFC")
      .toLowerCase()
      .match(/[\p{L}\p{M}\p{N}]+/gu) ?? []
  );
}

function matches(terms: readonly string[], ...fields: (string | undefined)[]): boolean {
  const available = new Set(words(fields.join(" ")));
  return terms.length > 0 && terms.every((term) => available.has(term));
}

function findPages(pages: readonly SettingsPage[], terms: readonly string[]): SettingsPage[] {
  return pages.flatMap((page) => {
    if (matches(terms, page.title, page.keywords)) return [page];

    const groups = page.groups.flatMap((group) => {
      if (matches(terms, group.title, group.note)) return [group];

      const settings = (group.settings ?? []).filter(({ title, subtitle, keywords, value }) =>
        matches(terms, title, subtitle, keywords, value),
      );
      const values = (group.values ?? []).filter(({ label, value }) => matches(terms, label, value));
      return settings.length || values.length ? [{ ...group, settings, values }] : [];
    });
    return groups.length ? [{ id: page.id, title: page.title, groups }] : [];
  });
}

function Page({ page }: { page: SettingsPage }) {
  return (
    <div className="grid min-w-0 gap-ui-pad-x">
      <PageHeader title={page.title} />
      {page.groups.map(({ id, title, note, settings, values }) => (
        <div className="grid min-w-0 gap-ui-pad-x" key={id}>
          {title && <SectionHeader title={title} description={note} />}
          {!title && note && <p className="m-0 text-list-preview text-ui-muted">{note}</p>}
          {!!settings?.length && (
            <Card size="sm">
              {settings.map((setting) => (
                <div
                  className="flex min-w-0 flex-wrap items-center justify-between gap-ui-pad-x border-t border-ui-border py-ui-pad-x first:border-t-0 first:pt-0 last:pb-0"
                  key={setting.id}
                >
                  <div className="min-w-0 wrap-anywhere">
                    <div className="font-semibold">{setting.title}</div>
                    {setting.subtitle && <div className="text-list-preview text-ui-muted">{setting.subtitle}</div>}
                  </div>
                  {setting.control ??
                    (setting.value && <span className="min-w-0 wrap-anywhere text-ui-muted">{setting.value}</span>)}
                </div>
              ))}
            </Card>
          )}
          {!!values?.length && <KeyValues items={values} className="wrap-anywhere" />}
        </div>
      ))}
      {page.body}
    </div>
  );
}

/** A page list with whole-word search across the app's settings. */
export function SettingsLayout({ pages, selectedId, onSelectionChange, className }: SettingsLayoutProps) {
  const [query, setQuery] = useState("");
  const selected = pages.find(({ id }) => id === selectedId) ?? pages[0];
  const searching = query.trim() !== "";
  const visible = searching ? findPages(pages, words(query)) : selected ? [selected] : [];

  return (
    <div
      data-slot="settings-layout"
      className={classes(
        "grid min-h-0 min-w-0 grid-cols-1 overflow-hidden rounded-ui-control border border-ui-border text-sidebar-row text-ui-foreground sm:grid-cols-[minmax(0,13rem)_minmax(0,1fr)]",
        className,
      )}
    >
      <div className="flex min-h-0 min-w-0 flex-col border-b border-ui-border bg-ui-sidebar sm:border-e sm:border-b-0">
        <div className="p-ui-pad-x">
          <SearchField
            aria-label="Search settings"
            placeholder="Search settings"
            value={query}
            onValueChange={setQuery}
          />
        </div>
        <SourceList
          className="min-h-0 flex-1"
          label="Settings sections"
          sections={[{ id: "pages", label: "Pages", items: pages.map(({ id, title }) => ({ id, label: title })) }]}
          selectedId={searching ? null : (selected?.id ?? null)}
          onSelectionChange={(id) => {
            setQuery("");
            onSelectionChange(id);
          }}
        />
      </div>
      <div className="min-h-0 min-w-0 overflow-auto p-ui-pad-x" data-slot="settings-content">
        <div className="grid gap-ui-pad-x">
          {visible.map((page) => (
            <Page key={page.id} page={page} />
          ))}
        </div>
        <div role="status">{searching && visible.length === 0 && <Empty title="No setting matches" />}</div>
      </div>
    </div>
  );
}
