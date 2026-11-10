package repo

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// lintTask is the lint task of .taskfiles/go.yml: its key and every following line
// indented deeper, or blank, up to the next task.
var lintTask = regexp.MustCompile(`(?m)^ {2}lint:\n(?:(?: {4}.*)?\n)*`)

// moduleTagsFlag finds the --tags value of the tricorder-module command in the
// lint task (D247); lintTags scopes the match to that task.
var moduleTagsFlag = regexp.MustCompile(`(?m)^\s*- go run \./cmd/tricorder-module --tags (\S+)\s*$`)

// buildTagsList finds the entries of run.build-tags in config/golangci.yml.
var buildTagsList = regexp.MustCompile(`(?m)^ {2}build-tags:\n((?: {4}- \S+\n)+)`)

// lintTags returns the tags the lint task passes to tricorder-module.
func lintTags(taskfile string) []string {
	m := moduleTagsFlag.FindStringSubmatch(lintTask.FindString(taskfile))
	if m == nil {
		return nil
	}
	return strings.Split(m[1], ",")
}

// buildTags returns golangci-lint's run.build-tags.
func buildTags(golangci string) []string {
	m := buildTagsList.FindStringSubmatch(golangci)
	if m == nil {
		return nil
	}
	var tags []string
	for line := range strings.SplitSeq(strings.TrimSpace(m[1]), "\n") {
		tags = append(tags, strings.TrimPrefix(strings.TrimSpace(line), "- "))
	}
	return tags
}

func TestTagParsersReadBothFiles(t *testing.T) {
	task := "  lint:\n    cmds:\n      - bin/custom-gcl run\n      - go run ./cmd/tricorder-module --tags a,b\n"
	yml := "run:\n  build-tags:\n    - a\n    - b\n\nlinters:\n"
	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{"taskfile", lintTags(task), []string{"a", "b"}},
		{"golangci", buildTags(yml), []string{"a", "b"}},
		{"taskfile with the command in another task", lintTags("  lint:\n    cmds:\n      - bin/custom-gcl run\n  fmt:\n    cmds:\n      - go run ./cmd/tricorder-module --tags a,b\n"), nil},
		{"taskfile without the command", lintTags("  lint:\n    cmds:\n      - bin/custom-gcl run\n"), nil},
		{"golangci without build-tags", buildTags("run:\n  timeout: 5m\n"), nil},
		{"taskfile with the tags reordered", lintTags(strings.Replace(task, "a,b", "b,a", 1)), []string{"b", "a"}},
	}
	for _, tt := range tests {
		if !slices.Equal(tt.got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

// TestModuleTagsMatchBuildTags keeps tricorder-module judging the files the
// plugin judges (D247): the hand-synced pair must not drift.
func TestModuleTagsMatchBuildTags(t *testing.T) {
	got := lintTags(readFile(t, ".taskfiles/go.yml"))
	want := buildTags(readFile(t, "config/golangci.yml"))
	if len(got) == 0 || len(want) == 0 {
		t.Fatalf("tags not found: .taskfiles/go.yml lint has %q, config/golangci.yml run.build-tags has %q", got, want)
	}
	if !slices.Equal(got, want) {
		t.Errorf(".taskfiles/go.yml lint passes --tags %q, config/golangci.yml run.build-tags is %q; keep them equal, same order (D247)", got, want)
	}
}

// TestGenerateCheckSkipsTheOptInStep keeps CI off the one go:generate directive that
// needs the modern-go-guidelines plugin installed (internal/skills/skills.go): the
// directive's command name is what `go generate -skip` matches, and only that
// directive carries it.
func TestGenerateCheckSkipsTheOptInStep(t *testing.T) {
	const skip = "mggsync"
	var matching, others []string
	for line := range strings.Lines(readFile(t, "internal/skills/skills.go")) {
		if !strings.HasPrefix(line, "//go:generate ") {
			continue
		}
		if strings.Contains(line, skip) {
			matching = append(matching, line)
		} else {
			others = append(others, line)
		}
	}
	if len(matching) != 1 || len(others) == 0 {
		t.Fatalf("skills.go has %d go:generate directives matching %q and %d others, want exactly one opt-in step beside the generators CI runs", len(matching), skip, len(others))
	}
	if want := "go generate -skip " + skip + " ./..."; !strings.Contains(readFile(t, ".taskfiles/tricorder.yml"), "- "+want+"\n") {
		t.Errorf(".taskfiles/tricorder.yml generate:check must run %q, so CI skips the step that needs the plugin", want)
	}
}
