package web

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/codehealth"
)

// webWithCode has a page about a small program. The tool for the complexity is
// not in that program, so that part must fail without stopping the others.
func webWithCode(t *testing.T) *testSite {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal", "small"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"go.mod":                   "module github.com/agn1kobi/job-finder\n\ngo 1.27\n",
		"internal/small/a.go":      "package small\n\nfunc One() int { return 1 }\n\nfunc Two() int { return 2 }\n",
		"internal/small/a_test.go": "package small\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) { One() }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	web := testWeb(t)
	web.code = codehealth.Code{Dir: dir}
	return web
}

func TestHealthPageMeasuresTheCode(t *testing.T) {
	page := send(webWithCode(t), "/health", nil).Body.String()
	for _, want := range []string{
		"5 lines, and 5 lines of tests",
		"⚠ This did not work",
		"⚠ All tests pass, and run 50% of the code",
		`<button name="package" value="internal/small">`,
		"</html>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not have %q:\n%s", want, page)
		}
	}
}

func TestMistakesInAnUnknownPackage(t *testing.T) {
	page := send(webWithCode(t), "/health/mistakes", url.Values{"package": {"<b>"}}).Body.String()
	if !strings.Contains(page, "there is no package") || strings.Contains(page, "<b>") {
		t.Errorf("got\n%s", page)
	}
}

func TestHealthPageWithoutTheCode(t *testing.T) {
	web := testWeb(t)
	web.code = codehealth.Code{Dir: t.TempDir()}
	if got := send(web, "/health", nil).Code; got != http.StatusNotFound {
		t.Errorf("got %d, want 404", got)
	}
}
