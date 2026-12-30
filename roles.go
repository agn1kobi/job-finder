package main

// TypeOf is step 3a. It returns the kind of role for a job title,
// or Other when nothing fits.
func TypeOf(title string) RoleType {
	return 0 // not solved yet
}

// LevelFits is step 3b. It is true when the level in the title fits the kind of role:
//
//	Software, PLCScada and Other: any level
//	FrontendDevOps: no medior and no senior
//	Data and Embedded: no senior
//
// A title that names no level always fits.
func LevelFits(title string, kind RoleType) bool {
	return false // not solved yet
}
