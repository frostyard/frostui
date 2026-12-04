package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// makeTargets returns the targets a Makefile defines and the names its
// .PHONY line declares.
func makeTargets(makefile string) (targets, phony []string) {
	rule := regexp.MustCompile(`^([A-Za-z0-9_.-]+):([^=]|$)`)
	for _, line := range strings.Split(makefile, "\n") {
		if rest, ok := strings.CutPrefix(line, ".PHONY:"); ok {
			phony = append(phony, strings.Fields(rest)...)
			continue
		}
		if m := rule.FindStringSubmatch(line); m != nil && !strings.HasPrefix(m[1], ".") {
			targets = append(targets, m[1])
		}
	}
	return targets, phony
}

// TestMakefileTargetsArePhony keeps make from comparing a target with a
// file of its name: every target is a command, so .PHONY lists exactly the
// targets the Makefile defines. A directory named like a target (test/ is
// one) otherwise makes the target "up to date" and run nothing.
func TestMakefileTargetsArePhony(t *testing.T) {
	targets, phony := makeTargets(readRepoFile(t, "Makefile"))
	if len(targets) < 10 {
		t.Fatalf("found %d targets: %q", len(targets), targets)
	}
	for _, target := range targets {
		if !slices.Contains(phony, target) {
			t.Errorf("target %s is not in .PHONY", target)
		}
	}
	for _, name := range phony {
		if !slices.Contains(targets, name) {
			t.Errorf(".PHONY names %s, which the Makefile does not define", name)
		}
	}
	for _, gate := range []string{"verify", "check", "ci"} {
		if !slices.Contains(targets, gate) {
			t.Errorf("the Makefile has no %s target (core ADR-0044)", gate)
		}
	}
}

func TestMakeTargetsFixture(t *testing.T) {
	targets, phony := makeTargets(".PHONY: a b\n\nVAR := 1\nOTHER ?= x:y\na: b\n\techo\nb:\n.SUFFIXES:\n")
	if strings.Join(targets, ",") != "a,b" || strings.Join(phony, ",") != "a,b" {
		t.Errorf("targets %q phony %q", targets, phony)
	}
}

// makeCIRule returns the prerequisites and the recipe commands of the ci
// rule. A blank line or a comment continues the rule, as make does.
func makeCIRule(makefile string) (prerequisites, recipe []string) {
	lines := strings.Split(makefile, "\n")
	start := -1
	for i, line := range lines {
		if start < 0 {
			if rest, ok := strings.CutPrefix(line, "ci:"); ok {
				start = i
				prerequisites = strings.Fields(strings.SplitN(rest, "#", 2)[0])
			}
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(line, "\t") {
			break
		}
		recipe = append(recipe, trimmed)
	}
	return prerequisites, recipe
}

// TestMakeCIRuleHasNoRecipe holds the aggregate ci rule to its
// prerequisites: core's ciCoverageGaps counts every recipe command that no
// CI step runs, and a command there is not a check of its own (B12).
func TestMakeCIRuleHasNoRecipe(t *testing.T) {
	prerequisites, recipe := makeCIRule(readRepoFile(t, "Makefile"))
	if strings.Join(prerequisites, " ") != "ci-legacy suite-ci" {
		t.Errorf("make ci prerequisites = %q, want \"ci-legacy suite-ci\"", prerequisites)
	}
	for _, command := range recipe {
		t.Errorf("make ci has a recipe command %q: the aggregate must list only its prerequisites", command)
	}
}

func TestMakeCIRuleHasNoRecipeFixture(t *testing.T) {
	prerequisites, recipe := makeCIRule("ci: ci-legacy suite-ci\n\t@echo \"==> ci passed\"\n")
	if strings.Join(prerequisites, " ") != "ci-legacy suite-ci" {
		t.Fatalf("prerequisites = %q", prerequisites)
	}
	if len(recipe) != 1 || !strings.Contains(recipe[0], "echo") {
		t.Fatalf("recipe = %q, want the echo command the guard must reject", recipe)
	}
}

// TestSuiteRaceTestForcesCGO keeps make suite-check's -race test from
// inheriting the file-wide CGO_ENABLED=0: go test -race then exits with
// "-race requires cgo" before a test runs.
func TestSuiteRaceTestForcesCGO(t *testing.T) {
	line, ok := "", false
	for _, l := range strings.Split(readRepoFile(t, "Makefile"), "\n") {
		if strings.Contains(l, "test -race ./...") {
			line, ok = l, true
		}
	}
	if !ok || !strings.Contains(line, "CGO_ENABLED=1") {
		t.Errorf("the suite's -race command does not set CGO_ENABLED=1: %q", line)
	}
}
