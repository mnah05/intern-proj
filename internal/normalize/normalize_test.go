package normalize

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// IITs
		{"IIT Bombay", "IIT Bombay"},
		{"iit bombay", "IIT Bombay"},
		{"IITB", "IIT Bombay"},
		{"IIT Mumbai", "IIT Bombay"},
		{"Indian Institute of Technology Bombay", "IIT Bombay"},
		{"IIT Delhi", "IIT Delhi"},
		{"I.I.T. Delhi", "IIT Delhi"},
		{"IITD", "IIT Delhi"},
		{"Indian Institute of Technology Delhi", "IIT Delhi"},
		{"IIT Madras", "IIT Madras"},
		{"IIT Chennai", "IIT Madras"},
		{"IITM", "IIT Madras"},
		{"Indian Institute of Technology Madras", "IIT Madras"},
		{"IIT Kanpur", "IIT Kanpur"},
		{"IITK", "IIT Kanpur"},
		{"Indian Institute of Technology Kanpur", "IIT Kanpur"},
		{"IIT Kharagpur", "IIT Kharagpur"},
		// Note: "IIT Kharagpur (VGSOM)" handled via vgsom alias
		{"IITKGP", "IIT Kharagpur"},
		{"Indian Institute of Technology Kharagpur", "IIT Kharagpur"},
		{"IIT Roorkee", "IIT Roorkee"},
		{"IITR", "IIT Roorkee"},
		{"Indian Institute of Technology Roorkee", "IIT Roorkee"},
		{"IIT Guwahati", "IIT Guwahati"},
		{"IITG", "IIT Guwahati"},
		{"Indian Institute of Technology Guwahati", "IIT Guwahati"},
		{"IIT Hyderabad", "IIT Hyderabad"},
		{"IITH", "IIT Hyderabad"},
		{"IIT Jodhpur", "IIT Jodhpur"},
		{"IITJ", "IIT Jodhpur"},
		{"IIT Bhubaneswar", "IIT Bhubaneswar"},
		{"IIT BBSR", "IIT Bhubaneswar"},
		{"IIT Indore", "IIT Indore"},
		{"IITI", "IIT Indore"},
		{"IIT Mandi", "IIT Mandi"},
		{"IIT Palakkad", "IIT Palakkad"},
		{"IIT Patna", "IIT Patna"},
		{"IIT Gandhinagar", "IIT Gandhinagar"},
		{"IIT Dhanbad", "IIT (ISM) Dhanbad"},
		{"ISM Dhanbad", "IIT (ISM) Dhanbad"},
		{"Indian School of Mines Dhanbad", "IIT (ISM) Dhanbad"},
		{"IIT ISM Dhanbad", "IIT (ISM) Dhanbad"},
		{"IIT Ropar", "IIT Ropar"},
		{"IIT Tirupati", "IIT Tirupati"},
		{"IIT Goa", "IIT Goa"},
		{"IIT Dharwad", "IIT Dharwad"},
		{"IIT Jammu", "IIT Jammu"},
		{"IIT Bhilai", "IIT Bhilai"},

		// NITs
		{"NIT Trichy", "NIT Trichy"},
		{"NIT Tiruchirappalli", "NIT Trichy"},
		{"National Institute of Technology Trichy", "NIT Trichy"},
		{"NIT Surathkal", "NIT Surathkal"},
		{"NITK", "NIT Surathkal"},
		{"NIT Karnataka", "NIT Surathkal"},
		{"National Institute of Technology Karnataka", "NIT Surathkal"},
		{"NIT Warangal", "NIT Warangal"},
		{"NITW", "NIT Warangal"},
		{"National Institute of Technology Warangal", "NIT Warangal"},
		{"NIT Calicut", "NIT Calicut"},
		{"NITC", "NIT Calicut"},
		{"National Institute of Technology Calicut", "NIT Calicut"},
		{"NIT Durgapur", "NIT Durgapur"},
		{"NITDGP", "NIT Durgapur"},
		{"NIT Rourkela", "NIT Rourkela"},
		{"NITRKL", "NIT Rourkela"},
		{"NIT Kurukshetra", "NIT Kurukshetra"},
		{"NIT KKR", "NIT Kurukshetra"},
		{"NIT Allahabad", "NIT Allahabad"},
		{"NIT Bhopal", "NIT Bhopal"},
		{"NIT Patna", "NIT Patna"},
		{"NIT Raipur", "NIT Raipur"},
		{"NIT Srinagar", "NIT Srinagar"},
		{"NIT Silchar", "NIT Silchar"},
		{"NIT Delhi", "NIT Delhi"},
		{"NIT Nagpur", "NIT Nagpur"},

		// IIITs
		{"IIIT Hyderabad", "IIIT Hyderabad"},
		{"IIITH", "IIIT Hyderabad"},
		{"IIIT Bangalore", "IIIT Bangalore"},
		{"IIITB", "IIIT Bangalore"},
		{"IIIT Allahabad", "IIIT Allahabad"},
		{"IIITA", "IIIT Allahabad"},
		{"IIIT Delhi", "IIIT Delhi"},
		{"IIITD", "IIIT Delhi"},
		{"IIIT Kanchipuram", "IIIT Kanchipuram"},
		{"IIIT Kalyani", "IIIT Kalyani"},
		{"IIIT Kota", "IIIT Kota"},
		{"IIIT Bhubaneswar", "IIIT Bhubaneswar"},
		{"IIIT Lucknow", "IIIT Lucknow"},
		{"IIIT Manipur", "IIIT Manipur"},
		{"IIIT Nagpur", "IIIT Nagpur"},
		{"IIIT Pune", "IIIT Pune"},
		{"IIIT Ranchi", "IIIT Ranchi"},
		{"IIIT Surat", "IIIT Surat"},
		{"IIIT Vadodara", "IIIT Vadodara"},
		{"IIIT Kottayam", "IIIT Kottayam"},
		{"IIIT Dharwad", "IIIT Dharwad"},
		{"IIIT Guwahati", "IIIT Guwahati"},
		{"IIIT Sonepat", "IIIT Sonepat"},
		{"IIIT Jammu", "IIIT Jammu"},
		{"IIIT Sricity", "IIIT Sri City"},

		// IIMs
		{"IIM Ahmedabad", "IIM Ahmedabad"},
		{"IIMA", "IIM Ahmedabad"},
		{"IIM Bangalore", "IIM Bangalore"},
		{"IIMB", "IIM Bangalore"},
		{"IIM Calcutta", "IIM Calcutta"},
		{"IIM Kolkata", "IIM Calcutta"},
		{"IIMC", "IIM Calcutta"},
		{"IIM Lucknow", "IIM Lucknow"},
		{"IIML", "IIM Lucknow"},
		{"IIM Indore", "IIM Indore"},
		{"IIMI", "IIM Indore"},
		{"IIM Kozhikode", "IIM Kozhikode"},
		{"IIMK", "IIM Kozhikode"},
		{"IIM Shillong", "IIM Shillong"},
		{"IIMS", "IIM Shillong"},
		{"IIM Rohtak", "IIM Rohtak"},
		{"IIM Udaipur", "IIM Udaipur"},
		{"IIM Ranchi", "IIM Ranchi"},
		{"IIM Raipur", "IIM Raipur"},
		{"IIM Tiruchirappalli", "IIM Tiruchirappalli"},
		{"IIM Trichy", "IIM Tiruchirappalli"},
		{"IIM Kashipur", "IIM Kashipur"},
		{"IIM Sambalpur", "IIM Sambalpur"},
		{"IIM Bodh Gaya", "IIM Bodh Gaya"},
		{"IIM Amritsar", "IIM Amritsar"},
		{"IIM Nagpur", "IIM Nagpur"},
		{"IIM Sirmaur", "IIM Sirmaur"},
		{"IIM Jammu", "IIM Jammu"},
		{"IIM Mumbai", "IIM Mumbai"},

		// AIIMS
		{"AIIMS Delhi", "AIIMS Delhi"},
		{"AIIMS New Delhi", "AIIMS Delhi"},
		{"AIIMS Rishikesh", "AIIMS Rishikesh"},
		{"AIIMS Bhopal", "AIIMS Bhopal"},
		{"AIIMS Bhubaneswar", "AIIMS Bhubaneswar"},
		{"AIIMS Jodhpur", "AIIMS Jodhpur"},
		{"AIIMS Patna", "AIIMS Patna"},
		{"AIIMS Raipur", "AIIMS Raipur"},
		{"AIIMS Nagpur", "AIIMS Nagpur"},
		{"AIIMS Gorakhpur", "AIIMS Gorakhpur"},
		{"AIIMS Bathinda", "AIIMS Bathinda"},
		{"AIIMS Kalyani", "AIIMS Kalyani"},
		{"AIIMS Deoghar", "AIIMS Deoghar"},
		{"AIIMS Guwahati", "AIIMS Guwahati"},
		{"AIIMS Mangalagiri", "AIIMS Mangalagiri"},

		// Central Universities
		{"DU", "University of Delhi"},
		{"Delhi University", "University of Delhi"},
		{"JNU", "Jawaharlal Nehru University"},
		{"Jawaharlal Nehru University", "Jawaharlal Nehru University"},
		{"BHU", "Banaras Hindu University"},
		{"Banaras Hindu University", "Banaras Hindu University"},
		{"AMU", "Aligarh Muslim University"},
		{"Aligarh Muslim University", "Aligarh Muslim University"},
		{"Jamia", "Jamia Millia Islamia"},
		{"Jamia Millia Islamia", "Jamia Millia Islamia"},
		{"JMI", "Jamia Millia Islamia"},
		{"HCRU", "University of Hyderabad"},
		{"Hyderabad Central University", "University of Hyderabad"},
		{"Hyderabad University", "University of Hyderabad"},
		{"Tezpur University", "Tezpur University"},
		{"Pondicherry University", "Pondicherry University"},
		{"Visva-Bharati", "Visva-Bharati University"},
		{"Visvabharati", "Visva-Bharati University"},

		// State / Deemed / Private
		{"Anna University", "Anna University"},
		{"JNTU", "JNTU Hyderabad"},
		{"JNTU Hyderabad", "JNTU Hyderabad"},
		{"JNTUH", "JNTU Hyderabad"},
		{"Osmania University", "Osmania University"},
		{"OU", "Osmania University"},
		{"Pune University", "Savitribai Phule Pune University"},
		{"SPPU", "Savitribai Phule Pune University"},
		{"University of Pune", "Savitribai Phule Pune University"},
		{"Mumbai University", "University of Mumbai"},
		{"University of Mumbai", "University of Mumbai"},
		{"Bangalore University", "Bangalore University"},
		{"VIT", "VIT"},
		{"VIT Vellore", "VIT Vellore"},
		{"Vellore Institute of Technology", "VIT Vellore"},
		{"VIT Chennai", "VIT Chennai"},
		{"BITS Pilani", "BITS Pilani"},
		{"BITS", "BITS Pilani"},
		{"Birla Institute of Technology and Science", "BITS Pilani"},
		{"BITS Hyderabad", "BITS Hyderabad"},
		{"BITS Goa", "BITS Goa"},
		{"Manipal University", "Manipal Academy of Higher Education"},
		{"Manipal Academy of Higher Education", "Manipal Academy of Higher Education"},
		{"MAHE", "Manipal Academy of Higher Education"},
		{"Manipal Institute of Technology", "Manipal Academy of Higher Education"},
		{"Thapar University", "Thapar Institute of Engineering and Technology"},
		{"Thapar", "Thapar Institute of Engineering and Technology"},
		{"LNMIIT", "LNMIIT Jaipur"},
		{"LNMIIT Jaipur", "LNMIIT Jaipur"},
		{"Christ University", "Christ University"},
		{"Christ Bangalore", "Christ University"},
		{"SRCC", "SRCC"},
		{"Shri Ram College of Commerce", "SRCC"},
		{"LSR", "Lady Shri Ram College for Women"},
		{"Lady Shri Ram College", "Lady Shri Ram College for Women"},
		{"IISc", "IISc Bangalore"},
		{"IISc Bangalore", "IISc Bangalore"},
		{"Indian Institute of Science", "IISc Bangalore"},
		{"ISI", "Indian Statistical Institute"},
		{"Indian Statistical Institute", "Indian Statistical Institute"},
		{"TISS", "Tata Institute of Social Sciences"},
		{"TIFR", "Tata Institute of Fundamental Research"},
		{"NCERT", "NCERT"},
		{"IGNOU", "IGNOU"},
		{"Indira Gandhi National Open University", "IGNOU"},
		{"NSUT", "NSUT Delhi"},
		{"NSUT Delhi", "NSUT Delhi"},
		{"Netaji Subhas University of Technology", "NSUT Delhi"},
		{"DTU", "DTU Delhi"},
		{"DTU Delhi", "DTU Delhi"},
		{"Delhi Technological University", "DTU Delhi"},
		{"IGDTUW", "IGDTUW Delhi"},
		{"Indira Gandhi Delhi Technical University for Women", "IGDTUW Delhi"},
		{"RVCE", "RV College of Engineering"},
		{"RV College of Engineering", "RV College of Engineering"},
		{"BMS College of Engineering", "BMS College of Engineering"},
		{"PES University", "PES University"},
		{"REVA University", "REVA University"},
		{"COEP", "College of Engineering Pune"},
		{"College of Engineering Pune", "College of Engineering Pune"},
		{"PICT", "PICT Pune"},
		{"Pune Institute of Computer Technology", "PICT Pune"},
		{"VIIT", "VIIT Pune"},
		{"Vishwakarma Institute of Information Technology", "VIIT Pune"},
		{"Walchand College of Engineering", "Walchand College of Engineering Sangli"},
		{"Walchand", "Walchand College of Engineering Sangli"},
		{"AIIMS", "AIIMS"},
		{"IIIT", "IIIT"},
		{"IIT", "IIT"},
		{"NIT", "NIT"},
		{"IIM", "IIM"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Normalize(tt.input)
			if got != tt.expected {
				t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestNormalizeEdgeCases(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		// DIT variants
		{"DIT", "DIT"},
		{"dit", "DIT"},
		{"DIT University", "DIT"},
		{"D.I.T", "DIT"},
		{"D.I.T University", "DIT"},
		{"Dhirubhai Institute of Technology", "DIT"},
		{"dit univ", "DIT"},
		{"DIT Univ.", "DIT"},
		{"DIT College", "DIT"},
		{"dit college", "DIT"},
		{"DIT Institute", "DIT"},
		{"DIT Inst", "DIT"},

		// Edge: empty / whitespace
		{"", ""},
		{"   ", ""},

		// Edge: single token
		{"IIT", "IIT"},
		{"NIT", "NIT"},
		{"DU", "University of Delhi"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Normalize(tt.input)
			if got != tt.expected {
				t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestNormalizeUnknown(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Some Unknown College", "Some Unknown College"},
		{"Random University Name", "Random University Name"},
		{"XYZ Institute of Technology", "Xyz Institute Of Technology"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Normalize(tt.input)
			if got != tt.expected {
				t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestNormalizeCaseConsistency(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "iit bombay", expected: "IIT Bombay"},
		{input: "IIT Bombay", expected: "IIT Bombay"},
		{input: "iitb", expected: "IIT Bombay"},
		{input: "IITB", expected: "IIT Bombay"},
		{input: "iit delhi", expected: "IIT Delhi"},
		{input: "IIT Delhi", expected: "IIT Delhi"},
		{input: "iitd", expected: "IIT Delhi"},
		{input: "IITD", expected: "IIT Delhi"},
		{input: "nit trichy", expected: "NIT Trichy"},
		{input: "NIT Trichy", expected: "NIT Trichy"},
		{input: "nit warangal", expected: "NIT Warangal"},
		{input: "NIT Warangal", expected: "NIT Warangal"},
		{input: "du", expected: "University of Delhi"},
		{input: "DU", expected: "University of Delhi"},
		{input: "jnu", expected: "Jawaharlal Nehru University"},
		{input: "JNU", expected: "Jawaharlal Nehru University"},
		{input: "bhu", expected: "Banaras Hindu University"},
		{input: "BHU", expected: "Banaras Hindu University"},
		{input: "iiit hyderabad", expected: "IIIT Hyderabad"},
		{input: "IIIT Hyderabad", expected: "IIIT Hyderabad"},
		{input: "iiith", expected: "IIIT Hyderabad"},
		{input: "IIITH", expected: "IIIT Hyderabad"},
		{input: "iim ahmedabad", expected: "IIM Ahmedabad"},
		{input: "IIM Ahmedabad", expected: "IIM Ahmedabad"},
		{input: "iima", expected: "IIM Ahmedabad"},
		{input: "IIMA", expected: "IIM Ahmedabad"},
		{input: "aiims delhi", expected: "AIIMS Delhi"},
		{input: "AIIMS Delhi", expected: "AIIMS Delhi"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Normalize(tt.input)
			if got != tt.expected {
				t.Errorf("Normalize(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
