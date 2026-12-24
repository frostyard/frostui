package repocheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestCrossTargetsAreListedEverywhere keeps the three lists of targets
// equal: this test's, the Makefile's CROSS_TARGETS and the matrix of the
// cross-build job in .github/workflows/ci.yml.
func TestCrossTargetsAreListedEverywhere(t *testing.T) {
	var makeTargets string
	for _, line := range strings.Split(readRepoFile(t, "Makefile"), "\n") {
		if rest, ok := strings.CutPrefix(line, "CROSS_TARGETS ?="); ok {
			makeTargets = strings.Join(strings.Fields(rest), " ")
		}
	}
	if want := strings.Join(crossTargets, " "); makeTargets != want {
		t.Errorf("Makefile CROSS_TARGETS = %q, want %q", makeTargets, want)
	}
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	if err := checkCrossMatrix(workflow); err != nil {
		t.Fatal(err)
	}
}

func checkCrossMatrix(workflow string) error {
	job := workflowJobs(workflow)["cross-build"]
	var targets []string
	_, matrix, _ := strings.Cut(job, "\n        target:\n")
	for _, line := range strings.Split(matrix, "\n") {
		target, ok := strings.CutPrefix(line, "          - ")
		if !ok {
			break
		}
		targets = append(targets, strings.TrimSpace(target))
	}
	if !slices.Equal(targets, crossTargets) {
		return fmt.Errorf("cross-build matrix = %q, want %q", targets, crossTargets)
	}
	return nil
}

func TestCrossMatrixRejectsExtraTarget(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	workflow = strings.Replace(workflow, "          - js/wasm\n", "          - js/wasm\n          - windows/amd64\n", 1)
	if err := checkCrossMatrix(workflow); err == nil {
		t.Fatal("cross-build matrix accepted an extra native target")
	}
}

// pinnedUses matches an external action pinned to a full commit SHA with
// its version in a trailing comment.
var pinnedUses = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_./-]+@[0-9a-f]{40} # \S.*$`)

// TestWorkflowActionsArePinned keeps every external uses: of every
// workflow on a full 40-character commit SHA with the version in a
// trailing comment (core ADR-0021). Local actions (./) are exempt.
func TestWorkflowActionsArePinned(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot(t), ".github", "workflows", "*.y*ml"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- "))
			value, ok := strings.CutPrefix(trimmed, "uses:")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			if strings.HasPrefix(value, "./") {
				continue
			}
			seen++
			if !pinnedUses.MatchString(value) {
				t.Errorf("%s:%d: uses: %s is not pinned to a 40-character SHA with a # version comment", filepath.Base(path), i+1, value)
			}
		}
	}
	if seen < 5 {
		t.Fatalf("saw %d external uses: lines in .github/workflows, too few", seen)
	}
}

func TestPinnedUsesFixtures(t *testing.T) {
	for value, want := range map[string]bool{
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1":                                  true,
		"frostyard/core/.github/workflows/pr-triage.yml@c996ea3fb54bcf1a3c621113522213702a7673e2 # core main": true,
		"actions/checkout@v7": false,
		"actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1": false,
		"actions/checkout@3d3c42e5 # v7.0.1":                        false,
	} {
		if got := pinnedUses.MatchString(value); got != want {
			t.Errorf("pinnedUses(%q) = %v, want %v", value, got, want)
		}
	}
}

// makeRuleParts returns the literal prerequisites of a gate rule.
func makeRuleParts(makefile, target string) []string {
	for _, line := range strings.Split(makefile, "\n") {
		if rest, ok := strings.CutPrefix(line, target+":"); ok {
			return strings.Fields(rest)
		}
	}
	return nil
}

// workflowJob matches a job id in ci.yml: 2 spaces, the name, a colon.
var workflowJob = regexp.MustCompile(`^  ([A-Za-z0-9_-]+):\s*$`)

// runKey matches a step's run: key, with or without the list marker.
var runKey = regexp.MustCompile(`^\s*(?:-\s+)?run:\s*(.*)$`)

// makeTargetName is a target the guard accepts: a plain make target word.
var makeTargetName = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// workflowJobs returns the body of every job in ci.yml by job id.
func workflowJobs(workflow string) map[string]string {
	jobs := map[string]string{}
	inJobs, name := false, ""
	var body strings.Builder
	flush := func() {
		if name != "" {
			jobs[name] = body.String()
		}
		body.Reset()
	}
	for _, line := range strings.Split(workflow, "\n") {
		if line == "jobs:" {
			inJobs = true
			continue
		}
		if !inJobs {
			continue
		}
		if m := workflowJob.FindStringSubmatch(line); m != nil {
			flush()
			name = m[1]
			continue
		}
		if name != "" {
			body.WriteString(line)
			body.WriteString("\n")
		}
	}
	flush()
	return jobs
}

// runScripts returns the shell text of every run: step in a job body. A
// block scalar (run: |) is returned as its lines, without the block's
// indentation.
func runScripts(body string) []string {
	lines := strings.Split(body, "\n")
	var scripts []string
	for i := 0; i < len(lines); i++ {
		m := runKey.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		indent := len(lines[i]) - len(strings.TrimLeft(lines[i], " "))
		value := strings.TrimSpace(m[1])
		switch value {
		case "", "|", ">", "|-", ">-", "|+", ">+":
			if value == "" {
				continue
			}
		default:
			scripts = append(scripts, value)
			continue
		}
		var block []string
		for j := i + 1; j < len(lines); j++ {
			line := lines[j]
			if strings.TrimSpace(line) == "" {
				block = append(block, "")
				i = j
				continue
			}
			if len(line)-len(strings.TrimLeft(line, " ")) <= indent {
				break
			}
			block = append(block, line)
			i = j
		}
		scripts = append(scripts, strings.Join(block, "\n"))
	}
	return scripts
}

// shellWords splits one simple shell command into words, keeping quoted
// text together. It fails on shell syntax the guard does not parse: a
// metacharacter outside quotes, or an unclosed quote.
func shellWords(line string) ([]string, bool) {
	var words []string
	var current strings.Builder
	var quote byte
	inWord := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				current.WriteByte(c)
			}
			inWord = true
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			inWord = true
		case ' ', '\t':
			if inWord {
				words = append(words, current.String())
				current.Reset()
				inWord = false
			}
		case ';', '|', '&', '<', '>', '`', '(', ')':
			return nil, false
		default:
			current.WriteByte(c)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, false
	}
	if inWord {
		words = append(words, current.String())
	}
	return words, true
}

// jobMakeTargets returns the targets a job actually runs with make. Only a
// simple command whose first word is make counts; echo and comments do not.
// A make flag, an odd target word, or another way to start make is an error,
// so the guard fails closed instead of missing a check.
func jobMakeTargets(body string) ([]string, error) {
	var targets []string
	for _, script := range runScripts(body) {
		for _, line := range strings.Split(script, "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			words, ok := shellWords(line)
			if !ok {
				if strings.Contains(line, "make") {
					return nil, fmt.Errorf("unsupported shell syntax in run command %q", line)
				}
				continue
			}
			if len(words) == 0 {
				continue
			}
			switch words[0] {
			case "make":
				for _, arg := range words[1:] {
					switch {
					case strings.HasPrefix(arg, "-"):
						return nil, fmt.Errorf("unsupported make flag %q in %q", arg, line)
					case strings.Contains(arg, "="):
						continue
					case !makeTargetName.MatchString(arg):
						return nil, fmt.Errorf("unsupported make target %q in %q", arg, line)
					}
					targets = append(targets, arg)
				}
			case "echo", "printf", "true", ":":
				// Reporters and no-ops do not run make.
			default:
				for _, word := range words[1:] {
					if word == "make" || strings.Contains(word, "make ") {
						return nil, fmt.Errorf("unsupported way to run make in %q", line)
					}
				}
			}
		}
	}
	return targets, nil
}

// workflowMakeTargets returns, per job id, the targets that job executes
// with make.
func workflowMakeTargets(workflow string) (map[string][]string, error) {
	running := map[string][]string{}
	for job, body := range workflowJobs(workflow) {
		targets, err := jobMakeTargets(body)
		if err != nil {
			return nil, fmt.Errorf("job %s: %w", job, err)
		}
		running[job] = targets
	}
	return running, nil
}

const ciPrerequisites = "ci-legacy suite-check suite-live"
const suiteCIPrerequisites = "suite-check suite-live"

// checkMakeCIParts maps each literal make ci prerequisite to its one hosted
// job. The suite-ci aggregate remains available for local runs.
func checkMakeCIParts(makefile, workflow string) error {
	parts, _ := makeCIRule(makefile)
	if strings.Join(parts, " ") != ciPrerequisites {
		return fmt.Errorf("make ci must directly list %s, got %q", ciPrerequisites, parts)
	}
	if suiteParts := makeRuleParts(makefile, "suite-ci"); strings.Join(suiteParts, " ") != suiteCIPrerequisites {
		return fmt.Errorf("make suite-ci must list %s, got %q", suiteCIPrerequisites, suiteParts)
	}
	running, err := workflowMakeTargets(workflow)
	if err != nil {
		return err
	}
	owners := map[string]string{"ci-legacy": "verify", "suite-check": "suite", "suite-live": "suite-live"}
	executions := make(map[string][]string)
	for job, targets := range running {
		for _, target := range targets {
			if target == "ci" || target == "suite-ci" {
				return fmt.Errorf("job %s runs aggregate %s; use individually owned targets", job, target)
			}
			executions[target] = append(executions[target], job)
		}
	}
	for _, part := range parts {
		jobs := executions[part]
		if len(jobs) != 1 {
			return fmt.Errorf("make ci runs %s, but ci.yml runs it %d times: %q", part, len(jobs), jobs)
		}
		if jobs[0] != owners[part] {
			return fmt.Errorf("make %s belongs to ci.yml job %s, got %s", part, owners[part], jobs[0])
		}
	}
	return nil
}

// TestCIJobsRunEveryMakeCIPart keeps each prerequisite of make ci in exactly 1 job
// of ci.yml, so no job runs a check it has not prepared (core baseline B12,
// docs/design/suite.md, Versions and gates). Only an executable make
// command counts; an echo, a comment or a longer target name does not.
func TestCIJobsRunEveryMakeCIPart(t *testing.T) {
	if err := checkMakeCIParts(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func TestSuiteWorkflowOwnershipFixture(t *testing.T) {
	const makefile = "ci: " + ciPrerequisites + "\nsuite-ci: " + suiteCIPrerequisites + "\n"
	const valid = "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n" +
		"  suite:\n    steps:\n      - run: make suite-check\n" +
		"  suite-live:\n    steps:\n      - run: make suite-live\n"
	if err := checkMakeCIParts(makefile, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, makefile, workflow, want string }{
		{"old aggregate", "ci: ci-legacy suite-ci\nsuite-ci: " + suiteCIPrerequisites + "\n", valid, "must directly list"},
		{"omitted prerequisite", strings.Replace(makefile, " suite-live", "", 1), valid, "must directly list"},
		{"duplicate prerequisite", strings.Replace(makefile, " suite-live", " suite-live suite-live", 1), valid, "must directly list"},
		{"incomplete local aggregate", strings.ReplaceAll(makefile, "suite-ci: "+suiteCIPrerequisites, "suite-ci: suite-check"), valid, "make suite-ci must list"},
		{"missing job", makefile, strings.Split(valid, "  suite-live:")[0], "runs suite-live, but ci.yml runs it 0 times"},
		{"echo", makefile, strings.Replace(valid, "run: make suite-live", "run: echo 'make suite-live'", 1), "runs it 0 times"},
		{"comment", makefile, strings.Replace(valid, "run: make suite-live", "run: |\n          # make suite-live", 1), "runs it 0 times"},
		{"target prefix", makefile, strings.Replace(valid, "run: make suite-live", "run: make suite-live-extra", 1), "runs it 0 times"},
		{"duplicate job", makefile, valid + "  other:\n    steps:\n      - run: make suite-live\n", "runs it 2 times"},
		{"duplicate step", makefile, valid + "      - run: make suite-live\n", "runs it 2 times"},
		{"wrong owner", makefile, strings.Replace(valid, "  suite-live:", "  other:", 1), "belongs to ci.yml job suite-live"},
		{"hosted aggregate", makefile, strings.Replace(valid, "make suite-check", "make suite-ci", 1), "runs aggregate suite-ci"},
		{"indirect command", makefile, strings.Replace(valid, "run: make suite-live", "run: bash -c 'make suite-live'", 1), "unsupported way to run make"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkMakeCIParts(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("checkMakeCIParts gave %v, want %q", err, tc.want)
			}
		})
	}
}

// makefileVariable returns a simple Makefile assignment's value.
func makefileVariable(makefile, name string) (string, bool) {
	for _, line := range strings.Split(makefile, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		rest, ok := strings.CutPrefix(trimmed, name)
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		switch {
		case strings.HasPrefix(rest, "?="), strings.HasPrefix(rest, ":="):
			return strings.TrimSpace(rest[2:]), true
		case strings.HasPrefix(rest, "+="):
			return strings.TrimSpace(rest[2:]), true
		case strings.HasPrefix(rest, "="):
			return strings.TrimSpace(rest[1:]), true
		}
	}
	return "", false
}

// envKeysAt reads the keys of an env mapping whose value follows an env:
// key. It accepts block and flow mappings, quoted keys and space before the
// colon, and fails closed on any other shape.
func envKeysAt(lines []string, start, keyIndent int, value string) ([]string, error) {
	code := yamlComment(value)
	if code == "" {
		var keys []string
		for _, next := range lines[start+1:] {
			if strings.TrimSpace(next) == "" || strings.HasPrefix(strings.TrimSpace(next), "#") {
				continue
			}
			if len(next)-len(strings.TrimLeft(next, " ")) <= keyIndent {
				break
			}
			entry := strings.TrimSpace(next)
			key, _, ok := strings.Cut(entry, ":")
			if !ok || strings.HasPrefix(entry, "- ") {
				return nil, fmt.Errorf("unsupported env entry %q", entry)
			}
			keys = append(keys, yamlKey(key))
		}
		return keys, nil
	}
	if !strings.HasPrefix(code, "{") || !strings.HasSuffix(code, "}") {
		return nil, fmt.Errorf("unsupported env shape %q", code)
	}
	var keys []string
	for _, entry := range splitFlowEntries(strings.TrimSpace(code[1 : len(code)-1])) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		key, _, ok := strings.Cut(entry, ":")
		if !ok {
			return nil, fmt.Errorf("unsupported env entry %q", entry)
		}
		keys = append(keys, yamlKey(key))
	}
	return keys, nil
}

// jobEnvKeys returns every env key a job sets directly.
func jobEnvKeys(body string) ([]string, error) {
	lines := strings.Split(body, "\n")
	var keys []string
	for i, line := range lines {
		if len(line)-len(strings.TrimLeft(line, " ")) != 4 {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok || yamlKey(name) != "env" {
			continue
		}
		found, err := envKeysAt(lines, i, 4, value)
		if err != nil {
			return nil, err
		}
		keys = append(keys, found...)
	}
	return keys, nil
}

// stepEnvKeys returns every env key a step sets.
func stepEnvKeys(step string) ([]string, error) {
	lines := strings.Split(step, "\n")
	var keys []string
	for i, line := range lines {
		content, ok := stepEnvKey(line)
		if !ok {
			continue
		}
		name, value, ok := strings.Cut(content, ":")
		if !ok || yamlKey(name) != "env" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			indent += 2
		}
		found, err := envKeysAt(lines, i, indent, value)
		if err != nil {
			return nil, err
		}
		keys = append(keys, found...)
	}
	return keys, nil
}

// rejectSuiteCheckEnv rejects env that could suppress or narrow the hosted suite gate.
func rejectSuiteCheckEnv(keys []string) error {
	for _, key := range keys {
		switch yamlKey(key) {
		case "SUITE_MODULES",
			"GOCMD", "MAKEFLAGS", "GNUMAKEFLAGS", "MAKEOVERRIDES":
			return fmt.Errorf("must not override %s", key)
		}
	}
	return nil
}

// workflowEnvKeys returns every env key the workflow sets at top level.
func workflowEnvKeys(workflow string) ([]string, error) {
	lines := strings.Split(workflow, "\n")
	var keys []string
	for i, line := range lines {
		if len(line)-len(strings.TrimLeft(line, " ")) != 0 {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok || yamlKey(name) != "env" {
			continue
		}
		found, err := envKeysAt(lines, i, 0, value)
		if err != nil {
			return nil, err
		}
		keys = append(keys, found...)
	}
	return keys, nil
}

func yamlKey(name string) string {
	return strings.Trim(strings.TrimSpace(name), `"'`)
}

func jobField(body, key string) (string, bool) {
	for _, line := range strings.Split(body, "\n") {
		if len(line)-len(strings.TrimLeft(line, " ")) != 4 {
			continue
		}
		name, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok || yamlKey(name) != key {
			continue
		}
		return strings.TrimSpace(value), true
	}
	return "", false
}

// workflowSteps splits a job body into its step blocks.
func workflowSteps(body string) []string {
	var steps []string
	var current []string
	inSteps := false
	for _, line := range strings.Split(body, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if !inSteps {
			if indent == 4 && yamlComment(strings.TrimSpace(line)) == "steps:" {
				inSteps = true
			}
			continue
		}
		if strings.HasPrefix(line, "      - ") {
			if current != nil {
				steps = append(steps, strings.Join(current, "\n"))
			}
			current = []string{line}
			continue
		}
		if current != nil {
			current = append(current, line)
		}
	}
	if current != nil {
		steps = append(steps, strings.Join(current, "\n"))
	}
	return steps
}

// stepValue returns a literal key in one step block.
func stepValue(step, key string) (string, bool) {
	for _, line := range strings.Split(step, "\n") {
		content, ok := stepEnvKey(line)
		if !ok {
			continue
		}
		name, value, ok := strings.Cut(content, ":")
		if ok && yamlKey(name) == key {
			return yamlComment(value), true
		}
	}
	return "", false
}

// stepEnvKey returns a step key line's content at the step-key indent.
func stepEnvKey(line string) (string, bool) {
	switch {
	case strings.HasPrefix(line, "      - "):
		return strings.TrimPrefix(line, "      - "), true
	case strings.HasPrefix(line, "        "):
		return line[8:], true
	}
	return "", false
}

// yamlComment drops a trailing YAML comment outside quotes.
func yamlComment(value string) string {
	var quote byte
	for i := 0; i < len(value); i++ {
		c := value[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '#' && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
			return strings.TrimSpace(value[:i])
		}
	}
	return strings.TrimSpace(value)
}

// splitFlowEntries splits a flow mapping on commas outside quotes.
func splitFlowEntries(inner string) []string {
	var entries []string
	var current strings.Builder
	var quote byte
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if quote != 0 {
			current.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			current.WriteByte(c)
		case ',':
			entries = append(entries, current.String())
			current.Reset()
		default:
			current.WriteByte(c)
		}
	}
	return append(entries, current.String())
}

// checkHostedSuiteCheck keeps the required suite job's make suite-check
// unconditional, failure-reporting and free of overrides that could skip
// the checks or scope them to fewer modules.
func checkHostedSuiteCheck(makefile, workflow string) error {
	modules, ok := makefileVariable(makefile, "SUITE_MODULES")
	if !ok {
		return fmt.Errorf("Makefile has no SUITE_MODULES assignment")
	}
	for _, want := range []string{"suite", "suite/gallery"} {
		if !slices.Contains(strings.Fields(modules), want) {
			return fmt.Errorf("SUITE_MODULES must include %s, got %q", want, modules)
		}
	}
	workflowKeys, err := workflowEnvKeys(workflow)
	if err != nil {
		return fmt.Errorf("workflow env: %w", err)
	}
	if err := rejectSuiteCheckEnv(workflowKeys); err != nil {
		return fmt.Errorf("workflow %w", err)
	}
	jobs := workflowJobs(workflow)
	body, ok := jobs["suite"]
	if !ok {
		return fmt.Errorf("ci.yml has no suite job")
	}
	if condition, ok := jobField(body, "if"); ok {
		return fmt.Errorf("suite job must not have a condition, got %q", condition)
	}
	if _, ok := jobField(body, "continue-on-error"); ok {
		return fmt.Errorf("suite job must not mask a failure with continue-on-error")
	}
	keys, err := jobEnvKeys(body)
	if err != nil {
		return fmt.Errorf("suite job env: %w", err)
	}
	if err := rejectSuiteCheckEnv(keys); err != nil {
		return fmt.Errorf("suite job %w", err)
	}
	count := 0
	for _, step := range workflowSteps(body) {
		targets, err := jobMakeTargets(step)
		if err != nil {
			return fmt.Errorf("suite job: %w", err)
		}
		if !slices.Contains(targets, "suite-check") {
			continue
		}
		count++
		if condition, ok := stepValue(step, "if"); ok {
			return fmt.Errorf("suite-check step must not have a condition, got %q", condition)
		}
		if _, ok := stepValue(step, "continue-on-error"); ok {
			return fmt.Errorf("suite-check step must not mask a failure with continue-on-error")
		}
		keys, err := stepEnvKeys(step)
		if err != nil {
			return fmt.Errorf("suite-check step env: %w", err)
		}
		if err := rejectSuiteCheckEnv(keys); err != nil {
			return fmt.Errorf("suite-check step %w", err)
		}
		run, ok := stepValue(step, "run")
		if !ok || strings.TrimSpace(run) != "make suite-check" {
			return fmt.Errorf("suite-check step must run exactly make suite-check, got %q", strings.TrimSpace(run))
		}
	}
	if count != 1 {
		return fmt.Errorf("suite job must run make suite-check once, got %d", count)
	}
	return nil
}

func TestHostedSuiteCheck(t *testing.T) {
	if err := checkHostedSuiteCheck(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func TestHostedSuiteCheckFixtures(t *testing.T) {
	const makefile = "SUITE_MODULES := suite suite/gallery\n"
	const valid = "jobs:\n  suite:\n    runs-on: ubuntu-26.04\n    steps:\n" +
		"      - run: make suite-check\n"
	if err := checkHostedSuiteCheck(makefile, valid); err != nil {
		t.Fatal(err)
	}
	if err := checkHostedSuiteCheck(makefile, "env: { FOO: bar }\n"+valid); err != nil {
		t.Fatalf("a non-narrowing top-level env was rejected: %v", err)
	}
	type fixture struct{ name, makefile, workflow, want string }
	cases := []fixture{
		{"no-op step", makefile, strings.Replace(valid, "run: make suite-check", "run: echo make suite-check", 1), "once, got 0"},
		{"workflow env flow narrows modules", makefile, "env: { SUITE_MODULES: suite }\n" + valid, "workflow must not override SUITE_MODULES"},
		{"step env flow suppresses checks", makefile, strings.Replace(valid, "      - run: make suite-check", "      - env: { MAKEFLAGS: '-n' }\n        run: make suite-check", 1), "suite-check step must not override MAKEFLAGS"},
		{"missing gallery module", "SUITE_MODULES := suite\n", valid, "SUITE_MODULES must include suite/gallery"},
		{"missing suite job", makefile, strings.Replace(valid, "  suite:", "  other:", 1), "no suite job"},
		{"skipped job", makefile, strings.Replace(valid, "    runs-on: ubuntu-26.04\n", "    runs-on: ubuntu-26.04\n    if: false\n", 1), "suite job must not have a condition"},
		{"masked job", makefile, strings.Replace(valid, "    runs-on: ubuntu-26.04\n", "    runs-on: ubuntu-26.04\n    continue-on-error: true\n", 1), "suite job must not mask"},
		{"quoted job condition", makefile, strings.Replace(valid, "    runs-on: ubuntu-26.04\n", "    runs-on: ubuntu-26.04\n    \"if\" : false\n", 1), "suite job must not have a condition"},
		{"quoted job masking", makefile, strings.Replace(valid, "    runs-on: ubuntu-26.04\n", "    runs-on: ubuntu-26.04\n    \"continue-on-error\" : true\n", 1), "suite job must not mask"},
		{"skipped step", makefile, strings.Replace(valid, "      - run: make suite-check", "      - if: false\n        run: make suite-check", 1), "suite-check step must not have a condition"},
		{"masked step", makefile, strings.Replace(valid, "      - run: make suite-check", "      - continue-on-error: true\n        run: make suite-check", 1), "suite-check step must not mask"},
		{"quoted step condition", makefile, strings.Replace(valid, "      - run: make suite-check", "      - \"if\" : false\n        run: make suite-check", 1), "suite-check step must not have a condition"},
		{"quoted step masking", makefile, strings.Replace(valid, "      - run: make suite-check", "      - \"continue-on-error\" : true\n        run: make suite-check", 1), "suite-check step must not mask"},
		{"workflow env quoted module", makefile, "env:\n  \"SUITE_MODULES\" : suite\n" + valid, "workflow must not override SUITE_MODULES"},
		{"job env quoted key narrows modules", makefile, strings.Replace(valid, "    steps:\n", "    env:\n      \"SUITE_MODULES\" : suite\n    steps:\n", 1), "suite job must not override SUITE_MODULES"},
		{"job env flow narrows modules", makefile, strings.Replace(valid, "    steps:\n", "    env: { 'SUITE_MODULES': suite }\n    steps:\n", 1), "suite job must not override SUITE_MODULES"},
		{"job env unsupported shape", makefile, strings.Replace(valid, "    steps:\n", "    env: ${{ matrix.env }}\n    steps:\n", 1), "unsupported env shape"},
		{"quoted step env block narrows modules", makefile, strings.Replace(valid, "      - run: make suite-check", "      - \"env\" :\n          'SUITE_MODULES': suite\n        run: make suite-check", 1), "suite-check step must not override SUITE_MODULES"},
		{"argument narrows modules", makefile, strings.Replace(valid, "run: make suite-check", "run: make suite-check SUITE_MODULES=suite", 1), "must run exactly make suite-check"},
		{"environment prefix narrows modules", makefile, strings.Replace(valid, "run: make suite-check", "run: SUITE_MODULES=suite make suite-check", 1), "unsupported way to run make"},
		{"extra target", makefile, strings.Replace(valid, "run: make suite-check", "run: make suite-check verify", 1), "must run exactly make suite-check"},
		{"duplicate step", makefile, valid + "      - run: make suite-check\n", "once, got 2"},
	}
	for _, env := range []struct{ key, value string }{
		{"GOCMD", "'true'"},
		{"MAKEFLAGS", "'-n'"},
		{"GNUMAKEFLAGS", "'SUITE_MODULES=suite'"},
		{"MAKEOVERRIDES", "'SUITE_MODULES=suite'"},
	} {
		cases = append(cases,
			fixture{"workflow env " + env.key, makefile, "env:\n  " + env.key + ": " + env.value + "\n" + valid, "workflow must not override " + env.key},
			fixture{"job env " + env.key, makefile, strings.Replace(valid, "    steps:\n", "    env:\n      "+env.key+": "+env.value+"\n    steps:\n", 1), "suite job must not override " + env.key},
			fixture{"step env " + env.key, makefile, strings.Replace(valid, "      - run: make suite-check", "      - env:\n          "+env.key+": "+env.value+"\n        run: make suite-check", 1), "suite-check step must not override " + env.key},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkHostedSuiteCheck(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkHostedSuiteCheck gave %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

var suiteJobPermissions = regexp.MustCompile(`(?m)^    (permissions: \{\}|permissions:(?:\n      [^\n]+)+)$`)

// Check the suite gate map and its job-level permission blocks.
func checkSuiteGatePermissions(design, workflow string) error {
	_, gateMap, ok := strings.Cut(design, "**The gate map.**")
	if !ok {
		return fmt.Errorf("suite design has no gate map")
	}
	gateMap, _, _ = strings.Cut(gateMap, "- **Required checks:**")
	const linux = "The `suite` and `suite-live` jobs grant only `contents: read`."
	paragraph := strings.Join(strings.Fields(gateMap), " ")
	if !strings.Contains(paragraph, linux) {
		return fmt.Errorf("suite gate map must state %q", linux)
	}
	jobs := workflowJobs(workflow)
	for _, tc := range []struct{ job, permissions string }{
		{"suite", "permissions:\n      contents: read"},
		{"suite-live", "permissions:\n      contents: read"},
	} {
		match := suiteJobPermissions.FindStringSubmatch(jobs[tc.job])
		if len(match) != 2 || match[1] != tc.permissions {
			return fmt.Errorf("%s job permissions = %q, want %q", tc.job, match, tc.permissions)
		}
	}
	return nil
}

func TestSuiteGatePermissions(t *testing.T) {
	design := readRepoFile(t, "docs/design/suite.md")
	workflow := readRepoFile(t, ".github/workflows/ci.yml")
	if err := checkSuiteGatePermissions(design, workflow); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ design, workflow, want string }{
		{strings.Replace(design, "jobs grant only `contents: read`", "jobs use `permissions: {}`", 1), workflow, "suite gate map must state"},
		{design, strings.Replace(workflow, "  suite-live:\n    runs-on: ubuntu-26.04\n    timeout-minutes: 20\n    permissions:\n      contents: read", "  suite-live:\n    runs-on: ubuntu-26.04\n    timeout-minutes: 20\n    permissions:\n      contents: write", 1), "suite-live job permissions"},
	} {
		if err := checkSuiteGatePermissions(tc.design, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("checkSuiteGatePermissions gave %v, want %q", err, tc.want)
		}
	}
}
