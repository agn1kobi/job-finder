package letter

import (
	"strings"
	"testing"
)

func TestTheInstructionsNameTheJob(t *testing.T) {
	if got := Instructions("Example", "Tester"); !strings.Contains(got, "Tester at Example") {
		t.Errorf("got %q", got)
	}
}
