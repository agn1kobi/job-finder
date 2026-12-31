package application

import (
	"fmt"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func BenchmarkApply(b *testing.B) {
	log := &Log{}
	var updates []mail.Update
	for i := range 400 {
		company, role := fmt.Sprintf("Example %d Group B.V.", i), "Medior Backend Developer (Java)"
		log.Applications = append(log.Applications, &Application{ID: fmt.Sprint(i + 1), Company: company, Role: role, Stage: Rejected, StageAt: "2026-12-30T00:00:00Z"})
		updates = append(updates, mail.Update{Company: company, Role: role, Result: mail.Rejected, Email: mail.Email{Date: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}})
	}
	for b.Loop() {
		log.Apply(updates)
	}
}
