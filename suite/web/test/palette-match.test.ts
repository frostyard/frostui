import { readFileSync } from "node:fs";
import { filterCommands, match, rank } from "@frostyard/frostui/controls";
import { expect, it } from "vitest";

type EmptyCheck = { query: string; nilInput?: boolean };
type Fixtures = {
  match: { query: string; cases: { text: string; matched: boolean; score?: number }[] };
  filter: {
    query: string;
    commands: { id: string; title: string; hint?: string }[];
    want: string[];
    emptyChecks: EmptyCheck[];
  };
  rank: {
    query: string;
    items: string[];
    limits: { limit: number; want: string[] }[];
    emptyChecks: (EmptyCheck & { limit: number })[];
  };
};

it("match: golden fixtures equal the MyGo kit's", () => {
  const fixture = JSON.parse(readFileSync("../../testdata/palette-rank.json", "utf8")) as Fixtures;
  for (const section of [
    fixture.match.cases,
    fixture.filter.commands,
    fixture.filter.want,
    fixture.filter.emptyChecks,
    fixture.rank.items,
    fixture.rank.limits,
    fixture.rank.emptyChecks,
  ])
    expect(section.length).toBeGreaterThan(0);

  for (const { text, matched, score } of fixture.match.cases) {
    expect(match(fixture.match.query, text), text).toBe(matched ? score : undefined);
  }
  const { commands, query, want, emptyChecks } = fixture.filter;
  expect(filterCommands(commands, query).map(({ id }) => id)).toEqual(want);
  for (const check of emptyChecks) expect(filterCommands(check.nilInput ? [] : commands, check.query)).toEqual([]);

  const { items, limits } = fixture.rank;
  for (const { limit, want: ordered } of limits) {
    expect(
      rank(items, fixture.rank.query, limit, (text) => text),
      `limit ${limit}`,
    ).toEqual(ordered);
  }
  for (const check of fixture.rank.emptyChecks) {
    expect(rank(check.nilInput ? [] : items, check.query, check.limit, (text) => text)).toEqual([]);
  }
});

it("match scores runes, simple case, Unicode boundaries and trimmed queries", () => {
  expect(match("\u0085IΣ\u0085", "İΣ")).toBe(13);
  expect(match("b", "\u{10400}b")).toBe(1);
  expect(match("b", "😀b")).toBe(6);
  expect(match("a", "a😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀")).toBe(8);
  expect(
    rank(["z", "a"], " ", 1, () => {
      throw new Error("empty query must preserve input order");
    }),
  ).toEqual(["z"]);
});

it("filterCommands groups an empty query by first appearance", () => {
  const commands = [
    { title: "Open", group: "File" },
    { title: "Cut", group: "Edit" },
    { title: "Save", group: "File" },
  ];
  expect(filterCommands(commands, " ").map(({ title }) => title)).toEqual(["Open", "Save", "Cut"]);
});
