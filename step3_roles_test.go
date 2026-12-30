package main

import "testing"

func TestStep3TypeOf(t *testing.T) {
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
	}
	for title, want := range tests {
		t.Run(title, func(t *testing.T) {
			if got := TypeOf(title); got != want {
				t.Errorf("TypeOf(%q) = %v, want %v", title, got, want)
			}
		})
	}
}

func TestStep3LevelFits(t *testing.T) {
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
