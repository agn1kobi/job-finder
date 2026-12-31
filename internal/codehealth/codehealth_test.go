package codehealth

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// example is a small program of its own. Its test runs one of two functions.
func example(t *testing.T, want string) Code {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":                    "module github.com/agn1kobi/job-finder\n\ngo 1.27\n",
		"internal/small/a.go":       "package small\n\nfunc One() int { return 1 }\n\nfunc Two() int { return 2 }\n",
		"internal/small/a_test.go":  "package small\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != " + want + " {\n\t\tt.Error(\"wrong number\")\n\t}\n}\n",
		".hidden/internal/x/big.go": strings.Repeat("\n", 1000),
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return Code{Dir: dir}
}

func TestCoverage(t *testing.T) {
	coverage, err := example(t, "1").Coverage(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if coverage.Total != 50 || !slices.Equal(coverage.Packages, []PackageCoverage{{"internal/small", 50}}) {
		t.Errorf("got %+v, want 50%%", coverage)
	}
}

func TestCoverageShowsWhichTestFails(t *testing.T) {
	_, err := example(t, "7").Coverage(context.Background())
	if !errors.Is(err, ErrTestsFail) || !strings.Contains(err.Error(), "wrong number") {
		t.Errorf("got %v, want the text of the failed test", err)
	}
}

func TestSize(t *testing.T) {
	size, err := example(t, "1").Size()
	if err != nil || size.Lines != 5 || size.TestLines != 9 || !slices.Equal(size.Longest, []Measured{{"internal/small/a.go", 5}}) {
		t.Errorf("got %+v and %v", size, err)
	}
}

func TestAvailable(t *testing.T) {
	if !example(t, "1").Available() || (Code{Dir: t.TempDir()}).Available() {
		t.Error("only a folder with the code can be measured")
	}
}

func TestMistakesOnlyRunsOnOurPackages(t *testing.T) {
	for _, name := range []string{"", "internal/other", "../..", "-flag"} {
		if _, err := example(t, "1").Mistakes(context.Background(), name); err == nil || !strings.Contains(err.Error(), "there is no package") {
			t.Errorf("%q: got %v", name, err)
		}
	}
}

func TestReadCoverageCountsEachBlockOnce(t *testing.T) {
	got := readCoverage("mode: set\n" +
		module + "cmd/x/a.go:1.1,2.2 3 0\n" + module + "cmd/x/a.go:1.1,2.2 3 1\n" + module + "cmd/x/a.go:1.1,2.2 3 0\n" +
		module + "internal/y/b.go:1.1,2.2 1 0\n")
	if got.Total != 75 || !slices.Equal(got.Packages, []PackageCoverage{{"cmd/x", 100}, {"internal/y", 0}}) {
		t.Errorf("got %+v", got)
	}
}

func TestReadComplexity(t *testing.T) {
	got := readComplexity("gocognit: note\n3 web small internal/web/a.go:1:1\n18 applog (*Log).find internal/applog/match.go:12:1\n")
	if !slices.Equal(got, []Measured{{"applog.(*Log).find", 18}, {"web.small", 3}}) {
		t.Errorf("got %+v", got)
	}
}

func TestReadVulnerabilities(t *testing.T) {
	got := readVulnerabilities("=== Symbol Results ===\n\nVulnerability #1: GO-2026-0001\n    Something bad in example\n  More info: x\n")
	if !slices.Equal(got, []string{"GO-2026-0001: Something bad in example"}) || readVulnerabilities("No vulnerabilities found.\n") != nil {
		t.Errorf("got %q", got)
	}
}

func TestReadMistakes(t *testing.T) {
	got, err := readMistakes("  KILLED X at a.go:1:1 [x]\n   LIVED CONDITIONALS_BOUNDARY at a.go:78:11 [a.go:f:X#2]\nTest efficacy: 92.11% (35/38)\n")
	if err != nil || got.Caught != 92.11 || !slices.Equal(got.Survived, []string{"a.go:78:11: conditionals boundary"}) {
		t.Errorf("got %+v and %v", got, err)
	}
	if _, err := readMistakes("No results to report.\n"); err == nil {
		t.Error("without a result there must be an error")
	}
}
