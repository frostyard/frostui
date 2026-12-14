//go:build mygo1pending

package frostui

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The cases for Match, Filter and Rank live in testdata/palette-rank.json so
// that the suite's TypeScript ranking test reads the same fixtures. Order in
// the file is the order the tests assert and iterate in.

const paletteRankFixture = "testdata/palette-rank.json"

type paletteRankFixtures struct {
	Match  matchFixtures  `json:"match"`
	Filter filterFixtures `json:"filter"`
	Rank   rankFixtures   `json:"rank"`
}

type matchFixtures struct {
	Query string      `json:"query"`
	Cases []matchCase `json:"cases"`
}

type matchCase struct {
	Text    string `json:"text"`
	Score   int    `json:"score"`
	Matched bool   `json:"matched"`
}

type filterFixtures struct {
	Query       string             `json:"query"`
	Commands    []filterCommand    `json:"commands"`
	Want        []string           `json:"want"`
	EmptyChecks []filterEmptyCheck `json:"emptyChecks"`
}

type filterCommand struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Hint  string `json:"hint"`
}

type filterEmptyCheck struct {
	Name     string `json:"name"`
	Query    string `json:"query"`
	NilInput bool   `json:"nilInput"`
}

type rankFixtures struct {
	Query       string           `json:"query"`
	Items       []string         `json:"items"`
	Limits      []rankLimitCase  `json:"limits"`
	EmptyChecks []rankEmptyCheck `json:"emptyChecks"`
}

type rankLimitCase struct {
	Limit int      `json:"limit"`
	Want  []string `json:"want"`
}

type rankEmptyCheck struct {
	Limit    int    `json:"limit"`
	Query    string `json:"query"`
	NilInput bool   `json:"nilInput"`
}

func loadPaletteRankFixtures(t *testing.T) paletteRankFixtures {
	t.Helper()
	data, err := os.ReadFile(paletteRankFixture)
	if err != nil {
		t.Fatalf("read %s: %v", paletteRankFixture, err)
	}
	var f paletteRankFixtures
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatalf("parse %s: %v", paletteRankFixture, err)
	}
	if len(f.Match.Cases) == 0 || len(f.Filter.Commands) == 0 || len(f.Filter.Want) == 0 || len(f.Rank.Limits) == 0 {
		t.Fatalf("%s has no cases", paletteRankFixture)
	}
	// The empty-result checks protect the base's nil versus non-nil empty
	// distinction. Require their groups and each original case, so a fixture
	// that drops them fails here instead of passing with the loops not run.
	if len(f.Filter.EmptyChecks) == 0 {
		t.Fatalf("%s: filter.emptyChecks is missing or empty", paletteRankFixture)
	}
	if !hasFilterEmptyCheck(f.Filter.EmptyChecks, "qq", false) ||
		!hasFilterEmptyCheck(f.Filter.EmptyChecks, "ab", true) {
		t.Fatalf("%s: filter.emptyChecks lacks the no-match or nil-input case", paletteRankFixture)
	}
	if len(f.Rank.EmptyChecks) == 0 {
		t.Fatalf("%s: rank.emptyChecks is missing or empty", paletteRankFixture)
	}
	if !hasRankEmptyCheck(f.Rank.EmptyChecks, 0, "qq", false) ||
		!hasRankEmptyCheck(f.Rank.EmptyChecks, 2, "qq", false) ||
		!hasRankEmptyCheck(f.Rank.EmptyChecks, 0, "ab", true) {
		t.Fatalf("%s: rank.emptyChecks lacks a no-match or nil-input case", paletteRankFixture)
	}
	return f
}

func hasFilterEmptyCheck(checks []filterEmptyCheck, query string, nilInput bool) bool {
	for _, c := range checks {
		if c.Query == query && c.NilInput == nilInput {
			return true
		}
	}
	return false
}

func hasRankEmptyCheck(checks []rankEmptyCheck, limit int, query string, nilInput bool) bool {
	for _, c := range checks {
		if c.Limit == limit && c.Query == query && c.NilInput == nilInput {
			return true
		}
	}
	return false
}

// With the query "ab", Match scores: "a b" 15, "ab" 13, "x ab" 10,
// "axb" 10, "xab" 5, "zz" no match. TestMatchScoresForRanking pins them.

func TestMatchScoresForRanking(t *testing.T) {
	f := loadPaletteRankFixtures(t)
	for _, tc := range f.Match.Cases {
		s, ok := Match(f.Match.Query, tc.Text)
		if ok != tc.Matched {
			t.Errorf("Match(%s, %q) ok = %v; want %v", f.Match.Query, tc.Text, ok, tc.Matched)
			continue
		}
		if tc.Matched && s != tc.Score {
			t.Errorf("Match(%s, %q) = %d; want %d", f.Match.Query, tc.Text, s, tc.Score)
		}
	}
}

func TestFilterScoresHintsAndKeepsTies(t *testing.T) {
	f := loadPaletteRankFixtures(t)
	cmds := make([]Command, 0, len(f.Filter.Commands))
	for _, c := range f.Filter.Commands {
		cmds = append(cmds, Command{ID: c.ID, Title: c.Title, Hint: c.Hint})
	}
	got := ids(Filter(cmds, f.Filter.Query))
	if !reflect.DeepEqual(got, f.Filter.Want) {
		t.Errorf("Filter(%s) = %v, want %v", f.Filter.Query, got, f.Filter.Want)
	}

	for _, tc := range f.Filter.EmptyChecks {
		var none []Command
		if !tc.NilInput {
			none = Filter(cmds, tc.Query)
		} else {
			none = Filter(nil, tc.Query)
		}
		if none == nil || len(none) != 0 {
			t.Errorf("Filter %s (%s) = %#v, want a non-nil empty slice", tc.Name, tc.Query, none)
		}
	}
}

func TestRankKeepsTiesAndCutsAfterSorting(t *testing.T) {
	f := loadPaletteRankFixtures(t)
	type item struct{ name string }
	items := make([]item, 0, len(f.Rank.Items))
	for _, name := range f.Rank.Items {
		items = append(items, item{name})
	}
	text := func(it item) string { return it.name }
	names := func(its []item) []string {
		out := []string{}
		for _, it := range its {
			out = append(out, it.name)
		}
		return out
	}
	for _, tc := range f.Rank.Limits {
		if got := names(Rank(items, f.Rank.Query, tc.Limit, text)); !reflect.DeepEqual(got, tc.Want) {
			t.Errorf("Rank(%s, limit %d) = %q, want %q", f.Rank.Query, tc.Limit, got, tc.Want)
		}
	}
	for _, tc := range f.Rank.EmptyChecks {
		var got []item
		if !tc.NilInput {
			got = Rank(items, tc.Query, tc.Limit, text)
		} else {
			got = Rank([]item(nil), tc.Query, tc.Limit, text)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("Rank %s, limit %d = %#v, want a non-nil empty slice", tc.Query, tc.Limit, got)
		}
	}
}

func ids(cmds []Command) []string {
	out := []string{}
	for _, c := range cmds {
		out = append(out, c.ID)
	}
	return out
}
