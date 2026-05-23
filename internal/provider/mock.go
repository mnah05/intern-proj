package provider

func GetMockCandidates() []string {
	return []string{
		// DIT graduates — 2025 batch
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

		// Duplicate of Priya Sharma (same name + same uni + same year)
		`Name: Priya Sharma
priya.sharma@gmail.com
DIT University
M.Tech AI
2021-2025`,

		// DIT graduate — 2024 batch
		`Neha Patel
neha.patel@gmail.com
Dhirubhai Institute of Technology
B.Tech Mechanical
2020-2024`,

		// IIT Bombay graduate — 2025 batch
		`Vikram Singh
vikram.singh@gmail.com
IIT Bombay
B.Tech Computer Science
2021-2025`,

		// IIT Bombay — duplicate via abbreviation
		`Vikram Singh
vikram.singh@gmail.com
IITB
B.Tech CSE
2021-2025`,

		// NIT Trichy — 2024 batch (from pattern in text)
		`Arjun Reddy
arjun.r@yahoo.com
Graduated in 2024 from NIT Trichy
B.Tech Mechanical`,

		// Expected graduation 2026 (future)
		`Sneha Patel
sneha.p@gmail.com
IIT Delhi
B.Tech Electrical
Expected Graduation: 2026`,

		// Missing graduation year — incomplete profile
		`Ravi Kumar
ravi.k@rediffmail.com
DIT University
MBA`,

		// Missing email — still included
		`Kavita Singh
DIT University
B.Tech CSE
2021-2025`,

		// City name variant
		`Amit Shah
amit.shah@gmail.com
IIT Mumbai
B.Tech
2021-2025`,

		// Full name expansion
		`Meera Joshi
meera.j@outlook.com
Indian Institute of Technology Bombay
M.Tech
2020-2024`,

		// Unknown university (should pass through with title case)
		`Test Candidate
test@example.com
Some Unknown College
B.Sc
2022-2025`,
	}
}
