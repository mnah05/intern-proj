package education

import (
	"testing"
)

func TestExtractCandidate_FullBlock(t *testing.T) {
	raw := `Name: Priya Sharma
Email: priya.sharma@gmail.com
DIT University
M.Tech AI
2021-2025`
	c := ExtractCandidate(raw, 2025, 2026)
	if c.Name != "Priya Sharma" {
		t.Errorf("Name = %q, want %q", c.Name, "Priya Sharma")
	}
	if c.University != "DIT" {
		t.Errorf("University = %q, want %q", c.University, "DIT")
	}
	if c.Degree != "MTech AI" {
		t.Errorf("Degree = %q, want %q", c.Degree, "MTech AI")
	}
	if c.GraduationYear != 2025 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, 2025)
	}
	if c.Contact.Email != "priya.sharma@gmail.com" {
		t.Errorf("Email = %q, want %q", c.Contact.Email, "priya.sharma@gmail.com")
	}
	if c.GraduationStatus != "completed" {
		t.Errorf("GraduationStatus = %q, want %q", c.GraduationStatus, "completed")
	}
	if c.CandidateStatus != "complete" {
		t.Errorf("CandidateStatus = %q, want %q", c.CandidateStatus, "complete")
	}
}

func TestExtractCandidate_ExpectedGraduation(t *testing.T) {
	raw := `Name: Sneha Patel
Email: sneha.p@gmail.com
IIT Delhi
B.Tech Electrical
Expected Graduation: 2026`
	c := ExtractCandidate(raw, 2026, 2026)
	if c.Name != "Sneha Patel" {
		t.Errorf("Name = %q, want %q", c.Name, "Sneha Patel")
	}
	if c.University != "IIT Delhi" {
		t.Errorf("University = %q, want %q", c.University, "IIT Delhi")
	}
	if c.Degree != "BTech Electrical" {
		t.Errorf("Degree = %q, want %q", c.Degree, "BTech Electrical")
	}
	if c.GraduationYear != 2026 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, 2026)
	}
	if c.GraduationStatus != "expected" {
		t.Errorf("GraduationStatus = %q, want %q", c.GraduationStatus, "expected")
	}
	if c.CandidateStatus != "complete" {
		t.Errorf("CandidateStatus = %q, want %q", c.CandidateStatus, "complete")
	}
}

func TestExtractCandidate_MissingYear(t *testing.T) {
	raw := `Name: Ravi Kumar
Email: ravi.k@rediffmail.com
DIT University
MBA`
	c := ExtractCandidate(raw, 2025, 2026)
	if c.Name != "Ravi Kumar" {
		t.Errorf("Name = %q, want %q", c.Name, "Ravi Kumar")
	}
	if c.University != "DIT" {
		t.Errorf("University = %q, want %q", c.University, "DIT")
	}
	if c.Degree != "MBA" {
		t.Errorf("Degree = %q, want %q", c.Degree, "MBA")
	}
	if c.GraduationYear != -1 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, -1)
	}
	if c.GraduationStatus != "unknown" {
		t.Errorf("GraduationStatus = %q, want %q", c.GraduationStatus, "unknown")
	}
	if c.CandidateStatus != "incomplete" {
		t.Errorf("CandidateStatus = %q, want %q", c.CandidateStatus, "incomplete")
	}
}

func TestExtractCandidate_GraduatedStatement(t *testing.T) {
	raw := `Arjun Reddy
arjun.r@yahoo.com
Graduated in 2024 from NIT Trichy
B.Tech Mechanical`
	c := ExtractCandidate(raw, 2024, 2026)
	if c.Name != "Arjun Reddy" {
		t.Errorf("Name = %q, want %q", c.Name, "Arjun Reddy")
	}
	if c.University != "NIT Trichy" {
		t.Errorf("University = %q, want %q", c.University, "NIT Trichy")
	}
	if c.Degree != "BTech Mechanical" {
		t.Errorf("Degree = %q, want %q", c.Degree, "BTech Mechanical")
	}
	if c.GraduationYear != 2024 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, 2024)
	}
	if c.GraduationStatus != "completed" {
		t.Errorf("GraduationStatus = %q, want %q", c.GraduationStatus, "completed")
	}
}

func TestExtractCandidate_DotAbbreviation(t *testing.T) {
	raw := `Rahul Verma
rahul.verma@yahoo.com
D.I.T University
B.Tech CSE
2021-2025`
	c := ExtractCandidate(raw, 2025, 2026)
	if c.Name != "Rahul Verma" {
		t.Errorf("Name = %q, want %q", c.Name, "Rahul Verma")
	}
	if c.University != "DIT" {
		t.Errorf("University = %q, want %q", c.University, "DIT")
	}
	if c.Degree != "BTech CSE" {
		t.Errorf("Degree = %q, want %q", c.Degree, "BTech CSE")
	}
	if c.GraduationYear != 2025 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, 2025)
	}
}

func TestExtractCandidate_MissingContact(t *testing.T) {
	raw := `Kavita Singh
DIT University
B.Tech CSE
2021-2025`
	c := ExtractCandidate(raw, 2025, 2026)
	if c.Name != "Kavita Singh" {
		t.Errorf("Name = %q, want %q", c.Name, "Kavita Singh")
	}
	if c.University != "DIT" {
		t.Errorf("University = %q, want %q", c.University, "DIT")
	}
	if c.Degree != "BTech CSE" {
		t.Errorf("Degree = %q, want %q", c.Degree, "BTech CSE")
	}
	if c.GraduationYear != 2025 {
		t.Errorf("GraduationYear = %d, want %d", c.GraduationYear, 2025)
	}
	if c.Contact.Email != "" {
		t.Errorf("Email = %q, want %q", c.Contact.Email, "")
	}
}

func TestDedupKey(t *testing.T) {
	c1 := &Candidate{Name: "Priya Sharma", University: "DIT", GraduationYear: 2025}
	c2 := &Candidate{Name: "priya sharma", University: "dit", GraduationYear: 2025}
	if c1.DedupKey() != c2.DedupKey() {
		t.Errorf("DedupKey mismatch: %q != %q", c1.DedupKey(), c2.DedupKey())
	}
	c3 := &Candidate{Name: "Priya Sharma", University: "DIT", GraduationYear: 2024}
	if c1.DedupKey() == c3.DedupKey() {
		t.Errorf("DedupKey should differ for different years")
	}
}

func TestDeduplicate(t *testing.T) {
	candidates := []Candidate{
		{Name: "Priya Sharma", University: "DIT", GraduationYear: 2025},
		{Name: "Priya Sharma", University: "DIT", GraduationYear: 2025},
		{Name: "Rahul Verma", University: "DIT", GraduationYear: 2025},
		{Name: "Ananya Gupta", University: "DIT", GraduationYear: 2025},
	}
	result := Deduplicate(candidates)
	if len(result) != 3 {
		t.Errorf("Deduplicate returned %d items, want %d", len(result), 3)
	}
}

func TestFilterByYear(t *testing.T) {
	candidates := []Candidate{
		{Name: "Priya Sharma", GraduationYear: 2025, GraduationStatus: "completed"},
		{Name: "Rahul Verma", GraduationYear: 2024, GraduationStatus: "completed"},
		{Name: "Ravi Kumar", GraduationYear: -1, GraduationStatus: "unknown"},
		{Name: "Sneha Patel", GraduationYear: 2026, GraduationStatus: "expected"},
	}
	result := FilterByYear(candidates, 2025)
	if len(result) != 2 {
		t.Errorf("FilterByYear returned %d items, want %d", len(result), 2)
	}
	for _, c := range result {
		if c.GraduationYear != 2025 && c.GraduationStatus != "unknown" {
			t.Errorf("unexpected candidate: %+v", c)
		}
	}
}

func TestPipeline(t *testing.T) {
	inputs := []string{
		`Name: Priya Sharma
Email: priya.sharma@gmail.com
DIT University
M.Tech AI
2021-2025`,
		`Rahul Verma
rahul.verma@yahoo.com
D.I.T University
B.Tech CSE
2021-2025`,
		`Name: Ananya Gupta
ananya.g@outlook.com
DIT Univ.
B.Tech CSE
2021-2025`,
		`Name: Priya Sharma
priya.sharma@gmail.com
DIT University
M.Tech AI
2021-2025`,
		`Neha Patel
neha.patel@gmail.com
Dhirubhai Institute of Technology
B.Tech Mechanical
2020-2024`,
		`UnknownPerson
unknown@example.com
Some Unknown College
B.Sc
2022-2025`,
	}
	result := Pipeline(inputs, 2025)
	if len(result) == 0 {
		t.Fatal("Pipeline returned 0 candidates")
	}
	for _, c := range result {
		if c.GraduationYear != 2025 && c.GraduationStatus != "unknown" {
			t.Errorf("unexpected candidate in pipeline result: %+v", c)
		}
	}
}

func TestPipeline_DITVariants(t *testing.T) {
	inputs := []string{
		`Name: Priya Sharma
Email: priya.sharma@gmail.com
DIT University
M.Tech AI
2021-2025`,
		`Rahul Verma
rahul.verma@yahoo.com
D.I.T University
B.Tech CSE
2021-2025`,
		`Name: Ananya Gupta
ananya.g@outlook.com
DIT Univ.
B.Tech CSE
2021-2025`,
		`Neha Patel
neha.patel@gmail.com
Dhirubhai Institute of Technology
B.Tech Mechanical
2020-2024`,
		`Kavita Singh
DIT University
B.Tech CSE
2021-2025`,
	}
	result := Pipeline(inputs, 2025)
	if len(result) == 0 {
		t.Fatal("Pipeline returned 0 candidates for DIT variants")
	}
	expectedUni := "DIT"
	for _, c := range result {
		if c.University != expectedUni {
			t.Errorf("candidate %q has university %q, want %q", c.Name, c.University, expectedUni)
		}
	}
}

func TestPipeline_IITVariants(t *testing.T) {
	inputs := []string{
		`Vikram Singh
vikram.singh@gmail.com
IIT Bombay
B.Tech Computer Science
2021-2025`,
		`Vikram Singh
vikram.singh@gmail.com
IITB
B.Tech CSE
2021-2025`,
		`Amit Shah
amit.shah@gmail.com
IIT Mumbai
B.Tech
2021-2025`,
		`Meera Joshi
meera.j@outlook.com
Indian Institute of Technology Bombay
M.Tech
2020-2024`,
	}
	result := Pipeline(inputs, 2025)
	for _, c := range result {
		if c.University != "IIT Bombay" {
			t.Errorf("candidate %q has university %q, want %q", c.Name, c.University, "IIT Bombay")
		}
	}
}

func TestExtractEmail(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Email: test@example.com", "test@example.com"},
		{"Contact: foo.bar@baz.co.in", "foo.bar@baz.co.in"},
		{"Email: user@domain.org", "user@domain.org"},
		{"no email here", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := extractEmail(tt.input)
		if got != tt.expected {
			t.Errorf("extractEmail(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestExtractPhone(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Phone: 9876543210", "9876543210"},
		{"Call +91-9876543210", "+91-9876543210"},
		{"short: 12345", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := extractPhone(tt.input)
		if got != tt.expected {
			t.Errorf("extractPhone(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestDetermineStatus(t *testing.T) {
	tests := []struct {
		endYear     int
		startYear   int
		currentYear int
		targetYear  int
		isExpected  bool
		wantGrad    string
		wantStatus  string
	}{
		{-1, -1, 2026, 2025, false, "unknown", "incomplete"},
		{2025, 2021, 2026, 2025, true, "expected", "complete"},
		{2027, 2021, 2026, 2025, false, "expected", "complete"},
		{2025, 2021, 2026, 2025, false, "completed", "complete"},
		{2024, 2020, 2026, 2024, false, "completed", "complete"},
	}
	for _, tt := range tests {
		gotGrad, gotStatus := determineStatus(tt.endYear, tt.startYear, tt.currentYear, tt.targetYear, tt.isExpected)
		if gotGrad != tt.wantGrad || gotStatus != tt.wantStatus {
			t.Errorf("determineStatus(%d,%d,%d,%d,%v) = (%q,%q), want (%q,%q)",
				tt.endYear, tt.startYear, tt.currentYear, tt.targetYear, tt.isExpected,
				gotGrad, gotStatus, tt.wantGrad, tt.wantStatus)
		}
	}
}
