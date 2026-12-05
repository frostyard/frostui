const wordRune = /[\p{L}\p{Nd}]/u;

export function trimQuery(query: string): string {
  return query.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "");
}

function lowerRunes(text: string): string[] {
  // Go lowercases each rune in isolation and uses the simple mapping for İ.
  return Array.from(text, (rune) => (rune === "İ" ? "i" : rune.toLowerCase()));
}

/** Score an ordered subsequence. An undefined score means it did not match. */
export function match(query: string, text: string): number | undefined {
  const wanted = lowerRunes(trimQuery(query));
  if (wanted.length === 0) return 0;

  const runes = lowerRunes(text);
  let score = 0;
  let found = 0;
  let run = 0;
  for (const [index, rune] of runes.entries()) {
    if (rune !== wanted[found]) {
      run = 0;
      continue;
    }
    const previous = runes[index - 1];
    score += 1 + 3 * run;
    if (previous === undefined) score += 8;
    else if (!wordRune.test(previous)) score += 5;
    run++;
    found++;
    if (found === wanted.length) return score - Math.floor(runes.length / 16);
  }
  return undefined;
}

function ranked<T>(items: readonly T[], limit: number, score: (item: T) => number | undefined): T[] {
  const hits = items.flatMap((item) => {
    const points = score(item);
    return points === undefined ? [] : [{ item, points }];
  });
  hits.sort((a, b) => b.points - a.points);
  return hits.slice(0, limit > 0 ? limit : hits.length).map(({ item }) => item);
}

type SearchableCommand = { title: string; group?: string; hint?: string };

export function groupCommands<T extends SearchableCommand>(commands: readonly T[]): Map<string, T[]> {
  const groups = new Map<string, T[]>();
  for (const command of commands) {
    const group = command.group ?? "";
    const rows = groups.get(group);
    if (rows) rows.push(command);
    else groups.set(group, [command]);
  }
  return groups;
}

/** Group an empty query by first appearance, or rank title and discounted hint matches. */
export function filterCommands<T extends SearchableCommand>(commands: readonly T[], query: string): T[] {
  if (!trimQuery(query)) return [...groupCommands(commands).values()].flat();
  return ranked(commands, 0, ({ title, hint }) => {
    const titleScore = match(query, title);
    const hintScore = hint ? match(query, hint) : undefined;
    if (hintScore === undefined) return titleScore;
    return titleScore === undefined ? hintScore - 4 : Math.max(titleScore, hintScore - 4);
  });
}

/** Rank by text with stable ties, taking at most limit items when limit is positive. */
export function rank<T>(items: readonly T[], query: string, limit: number, text: (item: T) => string): T[] {
  if (!trimQuery(query)) return items.slice(0, limit > 0 ? limit : items.length);
  return ranked(items, limit, (item) => match(query, text(item)));
}
