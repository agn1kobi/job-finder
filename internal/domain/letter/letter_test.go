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

func TestTheLetterGreetsTheTeamWithoutTheLegalForm(t *testing.T) {
	if got := Instructions("Example B.V.", "Tester"); !strings.Contains(got, `"Dear Example team,"`) {
		t.Errorf("got %q", got)
	}
}
