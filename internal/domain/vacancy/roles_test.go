package vacancy

import (
	"testing"
)

func TestTypeOf(t *testing.T) {
	tests := map[string]RoleType{
		"Software Engineer":          Software,
		"Senior Backend Developer":   Software,
		"Back-end Developer":         Software,
		"Full Stack Developer":       Software,
		"Frontend Engineer":          FrontendDevOps,
		"Front-end Developer":        FrontendDevOps,
		"Junior DevOps Engineer":     FrontendDevOps,
		"Data Engineer":              Data,
		"Embedded Software Engineer": Embedded,
		"PLC Software Engineer":      PLCScada,
		"SCADA Developer":            PLCScada,
		"IT Support Specialist":      Other,
		"Software Ontwikkelaar":      Software,
		"Ontwikkelaar":               Software,
		"Webontwikkelaar":            Software,
		"Programmeur":                Software,
		"Java Engineer":              Software,
		".NET Engineer":              Software,
		"C++ Engineer":               Software,
		"Test Engineer":              NearSoftware,
		"Product Engineer":           NearSoftware,
		"Test Automation Engineer":   PLCScada,
		"Planontwikkelaar Wonen":     Other,
	}
	for title, want := range tests {
		t.Run(title, func(t *testing.T) {
			if got := TypeOf(title); got != want {
				t.Errorf("TypeOf(%q) = %v, want %v", title, got, want)
			}
		})
	}
}

func TestLevelFits(t *testing.T) {
	tests := []struct {
		title string
		kind  RoleType
		want  bool
	}{
		{"Senior Backend Developer", Software, true},
		{"Senior PLC Engineer", PLCScada, true},
		{"Junior DevOps Engineer", FrontendDevOps, true},
		{"Frontend Engineer", FrontendDevOps, true},
		{"Medior Frontend Engineer", FrontendDevOps, false},
		{"SENIOR Frontend Engineer", FrontendDevOps, false},
		{"Medior Data Engineer", Data, true},
		{"Senior Data Engineer", Data, false},
		{"Senior Embedded Engineer", Embedded, false},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			if got := LevelFits(tt.title, tt.kind); got != tt.want {
				t.Errorf("LevelFits(%q) = %v, want %v", tt.title, got, tt.want)
			}
		})
	}
}

func TestIsWanted(t *testing.T) {
	for title, want := range map[string]bool{
		"Backend Engineer - Operator Team": true,
		"Lasrobot Operator":                false,
		"Hire a developer":                 false,
		"Software Developer":               true,
		"Senior Software Engineer":         true,
		"Software Product Developer":       true,
		"Business Developer":               false,
		"Product Developer Food":           false,
		"Gebiedsontwikkelaar":              false,
		"CAM Programmer":                   false,
		"Lasrobot Programmeur":             false,
		"Monteur Mechatronica":             false,
		"Afstudeerder Cloud Engineer":      false,
		"Staff Software Engineer":          false,
	} {
		t.Run(title, func(t *testing.T) {
			if got := IsWanted(title); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
