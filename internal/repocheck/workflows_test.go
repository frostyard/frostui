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

const ciPrerequisites = "ci-legacy"

// checkMakeCIParts maps the direct make ci prerequisite to its one hosted
// job. Only an executable make command counts (core baseline B12).
func checkMakeCIParts(makefile, workflow string) error {
	parts, _ := makeCIRule(makefile)
	if strings.Join(parts, " ") != ciPrerequisites {
		return fmt.Errorf("make ci must directly list %s, got %q", ciPrerequisites, parts)
	}
	running, err := workflowMakeTargets(workflow)
	if err != nil {
		return err
	}
	var owners []string
	for job, targets := range running {
		for _, target := range targets {
			switch target {
			case "ci":
				return fmt.Errorf("job %s runs aggregate ci; use individually owned targets", job)
			case ciPrerequisites:
				owners = append(owners, job)
			}
		}
	}
	if len(owners) != 1 {
		return fmt.Errorf("make ci runs %s, but ci.yml runs it %d times: %q", ciPrerequisites, len(owners), owners)
	}
	if owners[0] != "verify" {
		return fmt.Errorf("make %s belongs to ci.yml job verify, got %s", ciPrerequisites, owners[0])
	}
	return nil
}

func TestCIJobsRunEveryMakeCIPart(t *testing.T) {
	if err := checkMakeCIParts(readRepoFile(t, "Makefile"), readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func TestCIWorkflowOwnershipFixtures(t *testing.T) {
	const makefile = "ci: " + ciPrerequisites + "\n"
	const valid = "jobs:\n  verify:\n    steps:\n      - run: make ci-legacy\n"
	if err := checkMakeCIParts(makefile, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, makefile, workflow, want string }{
		{"omitted prerequisite", "ci:\n", valid, "must directly list"},
		{"duplicate prerequisite", "ci: ci-legacy ci-legacy\n", valid, "must directly list"},
		{"missing job", makefile, "jobs:\n", "runs it 0 times"},
		{"echo", makefile, strings.Replace(valid, "run: make ci-legacy", "run: echo 'make ci-legacy'", 1), "runs it 0 times"},
		{"comment", makefile, strings.Replace(valid, "run: make ci-legacy", "run: |\n          # make ci-legacy", 1), "runs it 0 times"},
		{"target prefix", makefile, strings.Replace(valid, "run: make ci-legacy", "run: make ci-legacy-extra", 1), "runs it 0 times"},
		{"duplicate job", makefile, valid + "  other:\n    steps:\n      - run: make ci-legacy\n", "runs it 2 times"},
		{"duplicate step", makefile, valid + "      - run: make ci-legacy\n", "runs it 2 times"},
		{"wrong owner", makefile, strings.Replace(valid, "  verify:", "  other:", 1), "belongs to ci.yml job verify"},
		{"hosted aggregate", makefile, strings.Replace(valid, "make ci-legacy", "make ci", 1), "runs aggregate ci"},
		{"indirect command", makefile, strings.Replace(valid, "run: make ci-legacy", "run: bash -c 'make ci-legacy'", 1), "unsupported way to run make"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkMakeCIParts(tc.makefile, tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkMakeCIParts gave %v, want an error containing %q", err, tc.want)
			}
		})
	}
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

// rejectVerifyEnv rejects env that could suppress or narrow the required verify gate.
func rejectVerifyEnv(keys []string) error {
	for _, key := range keys {
		switch yamlKey(key) {
		case "GOCMD", "MAKEFLAGS", "GNUMAKEFLAGS", "MAKEOVERRIDES", "MAKEFILES",
			"MODULES", "CROSS_TARGETS", "GOFLAGS":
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

// checkHostedVerify keeps the required verify job's Make invocation
// unconditional, failure-reporting and free of overrides that skip checks.
func checkHostedVerify(workflow string) error {
	workflowKeys, err := workflowEnvKeys(workflow)
	if err != nil {
		return fmt.Errorf("workflow env: %w", err)
	}
	if err := rejectVerifyEnv(workflowKeys); err != nil {
		return fmt.Errorf("workflow %w", err)
	}
	body, ok := workflowJobs(workflow)["verify"]
	if !ok {
		return fmt.Errorf("ci.yml has no verify job")
	}
	if condition, ok := jobField(body, "if"); ok {
		return fmt.Errorf("verify job must not have a condition, got %q", condition)
	}
	if _, ok := jobField(body, "continue-on-error"); ok {
		return fmt.Errorf("verify job must not mask a failure with continue-on-error")
	}
	keys, err := jobEnvKeys(body)
	if err != nil {
		return fmt.Errorf("verify job env: %w", err)
	}
	if err := rejectVerifyEnv(keys); err != nil {
		return fmt.Errorf("verify job %w", err)
	}
	count := 0
	for _, step := range workflowSteps(body) {
		targets, err := jobMakeTargets(step)
		if err != nil {
			return fmt.Errorf("verify job: %w", err)
		}
		if !slices.Contains(targets, ciPrerequisites) {
			continue
		}
		count++
		if condition, ok := stepValue(step, "if"); ok {
			return fmt.Errorf("ci-legacy step must not have a condition, got %q", condition)
		}
		if _, ok := stepValue(step, "continue-on-error"); ok {
			return fmt.Errorf("ci-legacy step must not mask a failure with continue-on-error")
		}
		keys, err := stepEnvKeys(step)
		if err != nil {
			return fmt.Errorf("ci-legacy step env: %w", err)
		}
		if err := rejectVerifyEnv(keys); err != nil {
			return fmt.Errorf("ci-legacy step %w", err)
		}
		const want = `make ci-legacy BASE="$BASE"`
		if run, _ := stepValue(step, "run"); run != want {
			return fmt.Errorf("ci-legacy step must run exactly %s, got %q", want, run)
		}
	}
	if count != 1 {
		return fmt.Errorf("verify job must run make ci-legacy once, got %d", count)
	}
	return nil
}

func TestHostedVerify(t *testing.T) {
	if err := checkHostedVerify(readRepoFile(t, ".github/workflows/ci.yml")); err != nil {
		t.Fatal(err)
	}
}

func TestHostedVerifyFixtures(t *testing.T) {
	const run = `run: make ci-legacy BASE="$BASE"`
	const valid = "jobs:\n  verify:\n    steps:\n      - " + run + "\n        env: { BASE: main }\n"
	if err := checkHostedVerify("env: { FOO: bar }\n" + valid); err != nil {
		t.Fatalf("valid workflow rejected: %v", err)
	}
	jobField := func(field string) string {
		return strings.Replace(valid, "    steps:", "    "+field+"\n    steps:", 1)
	}
	stepField := func(field string) string {
		return strings.Replace(valid, "      - "+run, "      - "+field+"\n        "+run, 1)
	}
	type fixture struct{ name, workflow, want string }
	cases := []fixture{
		{"no-op step", strings.Replace(valid, "run: make", "run: echo make", 1), "once, got 0"},
		{"skipped job", jobField(`"if" : false`), "verify job must not have a condition"},
		{"masked job", jobField(`"continue-on-error" : true`), "verify job must not mask"},
		{"skipped step", stepField(`"if" : false`), "ci-legacy step must not have a condition"},
		{"masked step", stepField(`"continue-on-error" : true`), "ci-legacy step must not mask"},
		{"workflow env flow", "env: { 'CROSS_TARGETS': linux/amd64 }\n" + valid, "workflow must not override CROSS_TARGETS"},
		{"job env flow", jobField("env: { 'GOCMD': true }"), "verify job must not override GOCMD"},
		{"step env flow", strings.Replace(valid, "{ BASE: main }", "{ BASE: main, MAKEFLAGS: '-n' }", 1), "ci-legacy step must not override MAKEFLAGS"},
		{"unsupported env", jobField("env: ${{ matrix.env }}"), "unsupported env shape"},
		{"override modules", strings.Replace(valid, run, run+" MODULES=", 1), "must run exactly"},
		{"skip corrections", strings.Replace(valid, run, "run: make ci-legacy", 1), "must run exactly"},
	}
	for _, env := range []struct{ key, value string }{
		{"GOCMD", "'true'"},
		{"MAKEFLAGS", "'-n'"},
		{"GNUMAKEFLAGS", "'MODULES='"},
		{"MAKEOVERRIDES", "'MODULES='"},
	} {
		keyValue := `"` + env.key + `" : ` + env.value
		cases = append(cases,
			fixture{"workflow env " + env.key, "env:\n  " + keyValue + "\n" + valid, "workflow must not override " + env.key},
			fixture{"job env " + env.key, jobField("env:\n      " + keyValue), "verify job must not override " + env.key},
			fixture{"step env " + env.key, strings.Replace(valid, "env: { BASE: main }", "env:\n          BASE: main\n          "+keyValue, 1), "ci-legacy step must not override " + env.key},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkHostedVerify(tc.workflow); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("checkHostedVerify gave %v, want an error containing %q", err, tc.want)
			}
		})
	}
}
