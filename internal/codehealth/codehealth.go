package codehealth

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	module   = "github.com/agn1kobi/job-finder/"
	longList = 8
)

type Code struct {
	Dir string
}

type Measured struct {
	Name  string
	Value int
}

func (c Code) Available() bool {
	_, noCode := os.Stat(filepath.Join(c.Dir, "go.mod"))
	_, noGo := exec.LookPath("go")
	return noCode == nil && noGo == nil
}

func (c Code) goTool(ctx context.Context, args ...string) (string, error) {
	command := exec.CommandContext(ctx, "go", args...) //nolint:gosec // all callers pass fixed arguments or a package that Packages returned
	command.Dir = c.Dir
	var errorText bytes.Buffer
	command.Stderr = &errorText
	output, err := command.Output()
	if err != nil {
		err = fmt.Errorf("go %s: %w\n%s", strings.Join(args, " "), err, errorText.String())
	}
	return string(output), err
}

func (c Code) Packages() ([]string, error) {
	folders, err := os.ReadDir(filepath.Join(c.Dir, "internal"))
	if err != nil {
		return nil, err
	}
	var packages []string
	for _, folder := range folders {
		if folder.IsDir() {
			packages = append(packages, "internal/"+folder.Name())
		}
	}
	return packages, nil
}

type Size struct {
	Lines, TestLines int
	Longest          []Measured
}

func (c Code) Size() (*Size, error) {
	files := os.DirFS(c.Dir)
	paths, err := goFiles(files)
	if err != nil {
		return nil, err
	}
	size := &Size{}
	for _, path := range paths {
		content, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, err
		}
		lines := bytes.Count(content, []byte("\n"))
		if strings.HasSuffix(path, "_test.go") {
			size.TestLines += lines
			continue
		}
		size.Lines += lines
		size.Longest = append(size.Longest, Measured{path, lines})
	}
	size.Longest = largest(size.Longest)
	return size, nil
}

func goFiles(files fs.FS) (paths []string, err error) {
	err = fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != "." && strings.HasPrefix(entry.Name(), ".") {
			return filepath.SkipDir
		}
		if !entry.IsDir() && filepath.Ext(path) == ".go" {
			paths = append(paths, path)
		}
		return nil
	})
	return paths, err
}

func largest(all []Measured) []Measured {
	slices.SortStableFunc(all, func(a, b Measured) int { return cmp.Compare(b.Value, a.Value) })
	return all[:min(longList, len(all))]
}

func (c Code) Complexity(ctx context.Context) ([]Measured, error) {
	output, err := c.goTool(ctx, "tool", "gocognit", "-ignore", "_test.go", ".")
	if err != nil {
		return nil, err
	}
	return readComplexity(output), nil
}

func readComplexity(output string) []Measured {
	var functions []Measured
	for line := range strings.Lines(output) {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if value, err := strconv.Atoi(fields[0]); err == nil {
			functions = append(functions, Measured{fields[1] + "." + fields[2], value})
		}
	}
	return largest(functions)
}

func (c Code) Updates(ctx context.Context) ([]string, error) {
	output, err := c.goTool(ctx, "list", "-m", "-u", "-f", "{{if and .Update (not .Indirect)}}{{.Path}} {{.Version}} → {{.Update.Version}}{{end}}", "all")
	var updates []string
	for line := range strings.Lines(output) {
		if line = strings.TrimSpace(line); line != "" {
			updates = append(updates, line)
		}
	}
	return updates, err
}

var vulnerability = regexp.MustCompile(`(?m)^Vulnerability #\d+: (\S+)\n\s+(.+)$`)

func (c Code) Vulnerabilities(ctx context.Context) ([]string, error) {
	output, err := c.goTool(ctx, "tool", "govulncheck", "./...")
	found := readVulnerabilities(output)
	// It also fails when it finds something. Without a finding, it did not work.
	if err != nil && len(found) == 0 {
		return nil, err
	}
	return found, nil
}

func readVulnerabilities(output string) []string {
	var found []string
	for _, match := range vulnerability.FindAllStringSubmatch(output, -1) {
		found = append(found, match[1]+": "+match[2])
	}
	return found
}

type Coverage struct {
	Total    float64
	Packages []PackageCoverage
}

type PackageCoverage struct {
	Name    string
	Percent float64
}

var ErrTestsFail = errors.New("the tests fail")

func (c Code) Coverage(ctx context.Context) (*Coverage, error) {
	folder, err := os.MkdirTemp("", "coverage")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	profile := filepath.Join(folder, "coverage.out")
	output, err := c.goTool(ctx, "test", "-coverpkg=./...", "-coverprofile="+profile, "./...")
	if err != nil {
		if strings.Contains(output, "FAIL") {
			return nil, fmt.Errorf("%w:\n%s", ErrTestsFail, failures(output))
		}
		return nil, err
	}
	content, err := os.ReadFile(profile)
	if err != nil {
		return nil, err
	}
	return readCoverage(string(content)), nil
}

func failures(output string) string {
	var kept strings.Builder
	for line := range strings.Lines(output) {
		if !strings.HasPrefix(line, "ok ") && !strings.Contains(line, "coverage: ") {
			kept.WriteString(line)
		}
	}
	return kept.String()
}

func readCoverage(profile string) *Coverage {
	all, run := map[string]int{}, map[string]int{}
	total, totalRun := 0, 0
	for _, b := range readBlocks(profile) {
		all[b.pkg] += b.statements
		total += b.statements
		if b.run {
			run[b.pkg] += b.statements
			totalRun += b.statements
		}
	}
	coverage := &Coverage{Total: percent(totalRun, total)}
	for _, name := range slices.Sorted(maps.Keys(all)) {
		coverage.Packages = append(coverage.Packages, PackageCoverage{name, percent(run[name], all[name])})
	}
	return coverage
}

type block struct {
	pkg        string
	statements int
	run        bool
}

// Every package tests all code, so the profile has each block many times.
func readBlocks(profile string) map[string]block {
	blocks := map[string]block{}
	for line := range strings.Lines(profile) {
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		file, _, _ := strings.Cut(strings.TrimPrefix(fields[0], module), ":")
		statements, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		blocks[fields[0]] = block{filepath.Dir(file), statements, blocks[fields[0]].run || fields[2] != "0"}
	}
	return blocks
}

func percent(part, whole int) float64 {
	return 100 * float64(part) / float64(max(1, whole))
}

type Mistakes struct {
	Caught   float64
	Survived []string
}

func (c Code) Mistakes(ctx context.Context, name string) (*Mistakes, error) {
	packages, err := c.Packages()
	if err != nil {
		return nil, err
	}
	if !slices.Contains(packages, name) {
		return nil, fmt.Errorf("there is no package %q", name)
	}
	output, err := c.goTool(ctx, "run", "github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2", "unleash", "./"+name)
	if err != nil {
		return nil, err
	}
	return readMistakes(output)
}

var (
	efficacy = regexp.MustCompile(`Test efficacy: ([\d.]+)%`)
	survived = regexp.MustCompile(`(?m)^\s*LIVED (\S+) at (\S+)`)
)

func readMistakes(output string) (*Mistakes, error) {
	match := efficacy.FindStringSubmatch(output)
	if match == nil {
		return nil, errors.New("the tool made no mistakes in this package, perhaps because it has no tests")
	}
	caught, err := strconv.ParseFloat(match[1], 64)
	mistakes := &Mistakes{Caught: caught}
	for _, lived := range survived.FindAllStringSubmatch(output, -1) {
		mistakes.Survived = append(mistakes.Survived, lived[2]+": "+strings.ToLower(strings.ReplaceAll(lived[1], "_", " ")))
	}
	return mistakes, err
}
