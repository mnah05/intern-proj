package models

type GraduateRequest struct {
	University     string `json:"university"`
	GraduationYear int    `json:"graduation_year"`
}

type Graduate struct {
	Name           string `json:"name"`
	Degree         string `json:"degree"`
	GraduationYear int    `json:"graduation_year"`
	Status         string `json:"status"`
	Email          string `json:"email"`
}

type GraduateResponse struct {
	Graduates          []Graduate `json:"graduates"`
	DuplicatesRemoved  int        `json:"duplicates_removed"`
	IncompleteProfiles int        `json:"incomplete_profiles"`
}
