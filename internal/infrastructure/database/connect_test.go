package database_test

import (
	"context"
	"testing"

	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

func connect(t *testing.T, url string) error {
	t.Helper()
	pool, err := database.Connect(context.Background(), url)
	if err == nil {
		t.Cleanup(pool.Close)
	}
	return err
}

func TestConnectRefusesAnotherComputerWithoutACheckedCertificate(t *testing.T) {
	for _, mode := range []string{"disable", "allow", "prefer", "require", "verify-ca"} {
		t.Run(mode, func(t *testing.T) {
			if connect(t, "postgres://app:secret@db.example/jobs?sslmode="+mode) == nil {
				t.Error("somebody in between could read everything")
			}
		})
	}
}

func TestConnectAcceptsACheckedCertificate(t *testing.T) {
	if err := connect(t, "postgres://app:secret@db.example/jobs?sslmode=verify-full"); err != nil {
		t.Error(err)
	}
}

func TestConnectAcceptsThisComputer(t *testing.T) {
	for _, host := range []string{"localhost", "127.0.0.1", "[::1]"} {
		t.Run(host, func(t *testing.T) {
			if err := connect(t, "postgres://app:secret@"+host+"/jobs"); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestConnectDoesNotWakeTheDatabase(t *testing.T) {
	if err := connect(t, "postgres://app:secret@127.0.0.1:1/jobs"); err != nil {
		t.Errorf("nothing listens there, so it tried to connect: %v", err)
	}
}
