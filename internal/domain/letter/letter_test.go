package letter

import (
	"strings"
	"testing"
)

func TestTheQuestionHasTheWholeJob(t *testing.T) {
	got := Question("Example", "Tester", "You test things.")
	for _, want := range []string{"Company: Example", "Role: Tester", "You test things."} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is not in %q", want, got)
		}
	}
}

func TestNoQuestionWithoutAJob(t *testing.T) {
	if got := Question("Example", "Tester", ""); got != "" {
		t.Errorf("got %q", got)
	}
}
