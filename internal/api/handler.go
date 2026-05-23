package api

import (
	"encoding/json"
	"net/http"

	"github.com/mnah05/intern-proj/internal/education"
	"github.com/mnah05/intern-proj/internal/models"
	"github.com/mnah05/intern-proj/internal/normalize"
	"github.com/mnah05/intern-proj/internal/provider"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != "POST" {
		http.Error(w, `{"error":"only POST accepted"}`, http.StatusMethodNotAllowed)
		return
	}

	var req models.GraduateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid JSON body"}`, http.StatusBadRequest)
		return
	}

	if req.University == "" {
		http.Error(w, `{"error":"university is required"}`, http.StatusBadRequest)
		return
	}
	if req.GraduationYear <= 0 {
		http.Error(w, `{"error":"graduation_year must be a positive year"}`, http.StatusBadRequest)
		return
	}

	currentYear := 2026 // matches the hardcoded value in education.Pipeline
	rawInputs := provider.GetMockCandidates()
	targetYear := req.GraduationYear

	// Each call to ExtractCandidate runs the full extraction pipeline:
	//   split lines → extract name/email/phone/URL/years → find university → normalise → degree → status
	var allCandidates []education.Candidate
	for _, raw := range rawInputs {
		allCandidates = append(allCandidates, education.ExtractCandidate(raw, targetYear, currentYear))
	}

	totalBeforeDedup := len(allCandidates)
	allCandidates = education.Deduplicate(allCandidates)
	duplicatesRemoved := totalBeforeDedup - len(allCandidates)

	// Keeps candidates where graduation_year == target OR status is "unknown"
	allCandidates = education.FilterByYear(allCandidates, targetYear)

	// Normalise the requested university, then keep only candidates with matching normalised uni.
	requestUni := normalize.Normalize(req.University)
	var matched []education.Candidate
	for _, c := range allCandidates {
		if c.University == requestUni {
			matched = append(matched, c)
		}
	}
	allCandidates = matched

	// Count candidates with CandidateStatus == "incomplete" (missing graduation year).
	var graduates []models.Graduate
	incompleteCount := 0
	for _, c := range allCandidates {
		if c.CandidateStatus == "incomplete" {
			incompleteCount++
		}
		email := c.Contact.Email
		graduates = append(graduates, models.Graduate{
			Name:           c.Name,
			Degree:         c.Degree,
			GraduationYear: c.GraduationYear,
			Status:         c.GraduationStatus,
			Email:          email,
		})
	}

	resp := models.GraduateResponse{
		Graduates:          graduates,
		DuplicatesRemoved:  duplicatesRemoved,
		IncompleteProfiles: incompleteCount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
