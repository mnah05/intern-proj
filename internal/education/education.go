package education

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/mnah05/intern-proj/internal/normalize"
)

var (
	// Extracts email addresses: anything matching standard email format
	reEmail = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)

	// Extracts phone numbers: optional country code + area code + number (at least 10 digits)
	rePhone = regexp.MustCompile(`(?:\+?\d{1,3}[-.\s]?)?\(?\d{3,5}\)?[-.\s]?\d{3,5}[-.\s]?\d{3,5}`)

	// Matches year ranges like "2021-2025" or "2021–2025" (en-dash)
	reYearRange = regexp.MustCompile(`(\d{4})\s*[-–]\s*(\d{4})`)

	// Matches a standalone 4-digit year (used to filter out year-only lines)
	reSingleYear = regexp.MustCompile(`\b(\d{4})\b`)

	// Matches "Expected Graduation: 2025" or "anticipated 2026"
	reExpectedGrad = regexp.MustCompile(`(?i)(?:expected|anticipated)\s*(?:graduation)?\s*[:.]?\s*(\d{4})`)

	// Matches "Graduated in 2024" or "completed: 2023" or "passed 2022"
	reGraduated = regexp.MustCompile(`(?i)(?:graduated|completed|passed)\s*(?:in|:)?\s*(\d{4})`)

	// Matches "Name: <value>" at the start of a line
	reNameLabel = regexp.MustCompile(`(?i)(?:^|\n)\s*name\s*:\s*(.+?)(?:\n|$)`)

	// Matches degree names like B.Tech, M.Tech, B.E., MBA, PhD, etc.
	// Optionally followed by a specialisation: "in CSE", "Computer Science", "Mechanical", etc.
	reDegree = regexp.MustCompile(`(?i)\b(B\.?Tech|M\.?Tech|B\.?E\.?|M\.?E\.?|B\.?Sc|M\.?Sc|B\.?Com|M\.?Com|BBA|MBA|PhD|M\.?Phil|BCA|MCA|B\.?Arch|M\.?Arch|LLB|LLM|MBBS|MD|MS|B\.?Pharm|M\.?Pharm|BDS|MDS|BHM|BPT|MPT|B\.?Ed|M\.?Ed|BA|MA)\b(?:\s+(?:in|of|\(|AI|CSE|IT|CS|ECE|EEE|ME|CE|CHEM|MECH|CIVIL|EC|EE|DS|ML|Computer(\s*Science)?|Information(\s*Technology)?|Electronics|Mechanical|Civil|Electrical|Chemical|Data(\s*Science)?|Artificial(\s*Intelligence)?|Machine(\s*Learning)?|Robotics|Biotech|Biotechnology|Aerospace|Automobile|Mathematics|Physics|Chemistry|Biology|Statistics|Economics|Finance|Marketing|HR|Operations|Supply(\s*Chain)?|Business(\s*Analytics)?|Digital(\s*Marketing)?|International(\s*Business)?))?\s*(?:\(?[^)]*\)?)?`)

	// Matches profile URLs
	reURL = regexp.MustCompile(`https?://[^\s]+`)

	// Matches "from <University>" or "at <University>" on a single line.
	// Used as a fallback when the university name is embedded in a sentence like "Graduated in 2024 from NIT Trichy"
	reFromUni = regexp.MustCompile(`(?i)(?:from|at)\s+([A-Za-z .]{3,}?)(?:,|\.|\s+\d|$)`)

	// Matches university-related keywords as whole words (using \b word boundaries).
	// Used to identify lines that contain a university/institute/college name.
	// IMPORTANT: \b boundaries prevent false matches like "Kavita" matching "vit".
	reUniKeyword = regexp.MustCompile(`(?i)\b(university|college|institute|iit|nit|iiit|iim|aiims|bits|vit|jntu|dtu|nsut)\b`)
)

type Contact struct {
	Email string `json:"email"`
	Phone string `json:"phone"`
	URL   string `json:"profile_url,omitempty"`
}

// Candidate is a structured record representing one person's education profile.
type Candidate struct {
	Name             string  `json:"name"`
	University       string  `json:"university"`                 // canonical name (after normalize.Normalize)
	Degree           string  `json:"degree"`                     // e.g. "BTech CSE", "MTech AI"
	GraduationYear   int     `json:"graduation_year,omitempty"`  // -1 if unknown
	GraduationStatus string  `json:"graduation_status"`          // "completed" | "expected" | "unknown"
	CandidateStatus  string  `json:"candidate_status,omitempty"` // "complete" | "incomplete"
	Contact          Contact `json:"contact"`
	rawText          string  // original input — not exported, used for debugging
}

func (c *Candidate) DedupKey() string {
	return fmt.Sprintf("%s|%s|%d",
		strings.ToLower(strings.TrimSpace(c.Name)),
		strings.ToLower(c.University),
		c.GraduationYear)
}

// ---- Main extraction orchestrator ----

// ExtractCandidate parses a raw text block and returns a structured Candidate.
// This is the primary entry point for the extraction pipeline.
//
// Pipeline inside this function:
//
//  1. Split text into lines
//  2. Extract name (from "Name:" label or fallback heuristic)
//  3. Extract email, phone, URL from full text
//  4. Extract years (expected graduation → year range → single year)
//  5. Find university lines (lines containing university keywords)
//  6. Normalize university name via normalize.Normalize()
//  7. If no university found, try fallback methods (from/at patterns, line-by-line check)
//  8. Extract degree from non-email, non-year lines
//  9. Determine graduation status (completed / expected / unknown)
//  10. If name still empty, use fallback name extraction
func ExtractCandidate(raw string, targetYear int, currentYear int) Candidate {
	c := Candidate{rawText: raw}

	// Step 1: split into individual lines for line-by-line analysis
	lines := splitLines(raw)

	// Step 2: extract name from "Name:" label
	c.Name = extractName(raw, lines)

	// Step 3: extract contact info from the full raw text
	c.Contact.Email = extractEmail(raw)
	c.Contact.Phone = extractPhone(raw)
	c.Contact.URL = extractURL(raw)

	// Step 4: extract years — returns (start, end, isExpected)
	startYear, endYear, yearIsExpected := extractYears(raw)
	c.GraduationYear = endYear
	_ = startYear // start year is available but not currently used in output
	_ = yearIsExpected

	// Step 5 + 6: find lines that look like university names and normalize them
	uniLines := findUniversityLines(lines)
	uniText := strings.Join(uniLines, " ")
	c.University = normalize.Normalize(uniText)

	// Step 7: if normalisation returned empty or the same as input (no alias matched),
	// try harder to find the university via fallback methods
	if c.University == "" || c.University == uniText {
		c.University = findUniversityInText(raw, uniText)
	}

	// Step 8: extract degree from lines that are not email/year lines
	deg := extractDegree(raw, lines)
	if deg != "" {
		c.Degree = cleanDegree(deg)
	}

	// Step 9: determine if the candidate has graduated, is expected to, or is unknown
	c.GraduationStatus, c.CandidateStatus = determineStatus(c.GraduationYear, startYear, currentYear, targetYear, yearIsExpected)

	// Step 10: if no "Name:" label was found, try a heuristic fallback
	if c.Name == "" {
		c.Name = extractNameFallback(lines)
	}

	return c
}

// ---- Internal helper functions ----

// splitLines normalises line endings and splits a raw text block into lines.
func splitLines(raw string) []string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	return strings.Split(raw, "\n")
}

// extractEmail returns the first email address found in the raw text.
func extractEmail(raw string) string {
	return reEmail.FindString(raw)
}

// extractPhone returns the first phone number found (must be ≥ 10 digits).
func extractPhone(raw string) string {
	matches := rePhone.FindString(raw)
	if matches != "" && len(matches) >= 10 {
		return matches
	}
	return ""
}

// extractURL returns the first URL found in the raw text.
func extractURL(raw string) string {
	return reURL.FindString(raw)
}

// extractName looks for a "Name:" label at the start of a line and returns the captured value.
// Example: "Name: Priya Sharma" → "Priya Sharma"
func extractName(raw string, lines []string) string {
	m := reNameLabel.FindStringSubmatch(raw)
	if len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// extractNameFallback is used when no "Name:" label is present.
// It picks the first line that:
//   - Is not an email, phone number, URL, or years
//   - Has 2–4 words
//   - All characters are letters (a-z, A-Z)
//
// Example: "Kavita Singh" on the first line gets picked up as the name.
func extractNameFallback(lines []string) string {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// skip contact/year lines
		if reEmail.MatchString(line) || rePhone.MatchString(line) || reURL.MatchString(line) {
			continue
		}
		if reYearRange.MatchString(line) || reSingleYear.MatchString(line) {
			continue
		}
		// check: 2–4 words, all alphabetic
		words := strings.Fields(line)
		if len(words) >= 2 && len(words) <= 4 {
			allAlpha := true
			for _, w := range words {
				for _, r := range w {
					if !isLetter(r) {
						allAlpha = false
						break
					}
				}
				if !allAlpha {
					break
				}
			}
			if allAlpha {
				return line
			}
		}
	}
	return ""
}

// isLetter returns true if the rune is an ASCII letter.
func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// extractYears finds the graduation year from the raw text.
// Checks patterns in this priority order:
//
//  1. "Expected Graduation: 2025" → (start=-1, end=2025, isExpected=true)
//  2. "Graduated in 2024"        → (start=-1, end=2024, isExpected=false)
//  3. "2021-2025"                → (start=2021, end=2025, isExpected=false)
//  4. Nothing found              → (start=-1, end=-1, isExpected=false)
func extractYears(raw string) (int, int, bool) {
	if m := reExpectedGrad.FindStringSubmatch(raw); len(m) > 1 {
		y := parseInt(m[1])
		return -1, y, true
	}
	if m := reGraduated.FindStringSubmatch(raw); len(m) > 1 {
		y := parseInt(m[1])
		return -1, y, false
	}
	if m := reYearRange.FindStringSubmatch(raw); len(m) > 2 {
		return parseInt(m[1]), parseInt(m[2]), false
	}
	return -1, -1, false
}

// findUniversityLines scans each line for university-related keywords.
// Lines containing years, email, phone, "Name:", or degree names are skipped first.
// Remaining lines are checked for whole-word university keywords like "university",
// "institute", "iit", "nit", "vit", etc.
//
// Returns the matched lines joined — they get normalized together.
func findUniversityLines(lines []string) []string {
	var result []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip lines that contain years (year ranges, graduation statements)
		if reYearRange.MatchString(line) || reExpectedGrad.MatchString(line) || reGraduated.MatchString(line) {
			continue
		}
		// Skip lines that contain contact info
		if reEmail.MatchString(line) || rePhone.MatchString(line) {
			continue
		}
		// Skip "Name:" label lines
		if reNameLabel.MatchString(line) {
			continue
		}
		// Skip lines that are just degree names
		if reDegree.MatchString(line) {
			continue
		}
		// Check for university keywords as whole words (prevents false matches like "Kavita" matching "vit")
		if reUniKeyword.MatchString(line) {
			result = append(result, line)
		}
	}
	return result
}

// findUniversityInText is a fallback used when findUniversityLines returns nothing usable.
// It tries two strategies:
//
//	Pass 1: Look for "from <University>" or "at <University>" patterns on each line.
//	        This catches cases like "Graduated in 2024 from NIT Trichy".
//
//	Pass 2: For every remaining line (skipping email/year/name/degree lines),
//	        check if normalize.Normalize() produces a different result.
//	        If yes, the line contained a recognizable university name.
func findUniversityInText(raw, fallback string) string {
	if fallback != "" {
		return fallback
	}

	// Pass 1: look for "from X" or "at X" on each line
	for _, line := range splitLines(raw) {
		if m := reFromUni.FindStringSubmatch(line); len(m) > 1 {
			candidate := strings.TrimSpace(m[1])
			normed := normalize.Normalize(candidate)
			if normed != "" {
				return normed
			}
		}
	}

	// Pass 2: line-by-line fallback — run normalize on each line, see if it changes
	for _, line := range splitLines(raw) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip known non-university lines
		if reEmail.MatchString(line) || rePhone.MatchString(line) || reURL.MatchString(line) {
			continue
		}
		if reYearRange.MatchString(line) || reSingleYear.MatchString(line) || reExpectedGrad.MatchString(line) || reGraduated.MatchString(line) {
			continue
		}
		if reNameLabel.MatchString(line) {
			continue
		}
		if reDegree.MatchString(line) {
			continue
		}
		// If normalize changes the line, it found a recognizable university name
		normed := normalize.Normalize(line)
		if normed != "" && normed != line {
			return normed
		}
	}
	return ""
}

// extractDegree scans non-email, non-year lines for degree name patterns.
// Returns the first match found, or empty string if nothing matches.
func extractDegree(raw string, lines []string) string {
	for _, line := range lines {
		if reEmail.MatchString(line) || rePhone.MatchString(line) || reURL.MatchString(line) {
			continue
		}
		if reYearRange.MatchString(line) || reSingleYear.MatchString(line) {
			continue
		}
		if m := reDegree.FindString(line); m != "" {
			return m
		}
	}
	return ""
}

// cleanDegree normalises a degree string by removing dots and collapsing whitespace.
// Example: "M.Tech" → "MTech", "B.Tech CSE" → "BTech CSE"
func cleanDegree(d string) string {
	d = strings.TrimSpace(d)
	d = strings.ReplaceAll(d, ".", "")
	d = regexp.MustCompile(`\s+`).ReplaceAllString(d, " ")
	return d
}

// determineStatus sets the graduation status and candidate completeness based on the year.
//
//	| Condition                          | GraduationStatus | CandidateStatus |
//	|------------------------------------|------------------|-----------------|
//	| Year is -1 (unknown)               | "unknown"        | "incomplete"    |
//	| "Expected Graduation" label found  | "expected"       | "complete"      |
//	| End year > current year            | "expected"       | "complete"      |
//	| End year <= current year           | "completed"      | "complete"      |
func determineStatus(endYear, startYear, currentYear, targetYear int, isExpected bool) (string, string) {
	if endYear < 0 {
		return "unknown", "incomplete"
	}
	if isExpected {
		return "expected", "complete"
	}
	if endYear > currentYear {
		return "expected", "complete"
	}
	if endYear <= currentYear {
		return "completed", "complete"
	}
	return "unknown", "incomplete"
}

// parseInt converts a string like "2025" to an integer. Returns 0 on failure.
func parseInt(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}

// ---- Post-extraction pipeline functions ----

// FilterByYear keeps only candidates whose graduation year matches the target,
// OR whose graduation status is "unknown" (they could potentially be from the target year).
//
// This is intentionally inclusive — unknown-year candidates are surfaced rather than silently dropped.
func FilterByYear(candidates []Candidate, targetYear int) []Candidate {
	var result []Candidate
	for _, c := range candidates {
		if c.GraduationYear == targetYear || c.GraduationStatus == "unknown" {
			result = append(result, c)
		}
	}
	return result
}

// Deduplicate removes duplicate candidates using the DedupKey.
// First occurrence wins; subsequent candidates with the same key are dropped.
func Deduplicate(candidates []Candidate) []Candidate {
	seen := make(map[string]bool)
	var result []Candidate
	for _, c := range candidates {
		key := c.DedupKey()
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, c)
	}
	return result
}

// Pipeline is a convenience function that runs ExtractCandidate on every raw input,
// then deduplicates, then filters by year.
//
// Full pipeline:
//
//	raw inputs → ExtractCandidate → Deduplicate → FilterByYear → result
func Pipeline(inputs []string, targetYear int) []Candidate {
	currentYear := 2026
	var candidates []Candidate

	for _, raw := range inputs {
		c := ExtractCandidate(raw, targetYear, currentYear)
		candidates = append(candidates, c)
	}

	candidates = Deduplicate(candidates)
	candidates = FilterByYear(candidates, targetYear)

	return candidates
}
