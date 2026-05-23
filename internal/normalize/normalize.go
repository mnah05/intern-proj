package normalize

import (
	"regexp"
	"strings"
)

var (
	rePunct  = regexp.MustCompile(`[^\w\s]`) // anything that is not a letter/digit/space → remove
	reSpaces = regexp.MustCompile(`\s+`)     // multiple whitespace chars → collapse to one space
	reDot    = regexp.MustCompile(`\.`)      // literal dot → remove entirely (so D.I.T → dit, not d i t)
)

// Short forms → full forms. Applied word-by-word before alias lookup.
// Example: "univ" becomes "university", "inst" becomes "institute"
var abbreviations = map[string]string{
	"univ":     "university",
	"inst":     "institute",
	"instt":    "institute",
	"col":      "college",
	"dept":     "department",
	"engg":     "engineering",
	"tech":     "technology",
	"mgmt":     "management",
	"med":      "medical",
	"pharm":    "pharmacy",
	"banglore": "bangalore",
	"&":        "and",
}

// These carry no identifying value. If the full string fails alias lookup,
// we strip these and try the alias table again.
// Example: "dit university" → strip "university" → "dit" → alias match
var fillerWords = map[string]bool{
	"university": true,
	"college":    true,
	"institute":  true,
	"of":         true,
	"the":        true,
	"and":        true,
	"for":        true,
}

// Maps every known variant → canonical university name.
// Both the full expanded string and the filler-stripped version are checked here.
// Covers: all IITs, NITs, IIITs, IIMs, AIIMS, central/state/deemed/private universities.
var aliasTable = map[string]string{
	// IITs
	"iit":                     "IIT",
	"iit bombay":             "IIT Bombay",
	"iit mumbai":             "IIT Bombay",
	"iitb":                   "IIT Bombay",
	"indian institute of technology bombay":    "IIT Bombay",
	"iit delhi":             "IIT Delhi",
	"iitd":                  "IIT Delhi",
	"indian institute of technology delhi":     "IIT Delhi",
	"iit madras":            "IIT Madras",
	"iit chennai":           "IIT Madras",
	"iitm":                  "IIT Madras",
	"indian institute of technology madras":    "IIT Madras",
	"iit kanpur":            "IIT Kanpur",
	"iitk":                  "IIT Kanpur",
	"indian institute of technology kanpur":    "IIT Kanpur",
	"iit kharagpur":         "IIT Kharagpur",
	"iitkgp":                "IIT Kharagpur",
	"indian institute of technology kharagpur": "IIT Kharagpur",
	"iit roorkee":           "IIT Roorkee",
	"iitr":                  "IIT Roorkee",
	"indian institute of technology roorkee":   "IIT Roorkee",
	"iit guwahati":          "IIT Guwahati",
	"iitg":                  "IIT Guwahati",
	"indian institute of technology guwahati":  "IIT Guwahati",
	"iit hyderabad":         "IIT Hyderabad",
	"iith":                  "IIT Hyderabad",
	"iit jodhpur":           "IIT Jodhpur",
	"iitj":                  "IIT Jodhpur",
	"iit bhilai":            "IIT Bhilai",
	"iit bhubaneswar":      "IIT Bhubaneswar",
	"iit bbsr":              "IIT Bhubaneswar",
	"iit indore":            "IIT Indore",
	"iiti":                  "IIT Indore",
	"iit mandi":             "IIT Mandi",
	"iit palakkad":          "IIT Palakkad",
	"iit patna":             "IIT Patna",
	"iit gandhinagar":       "IIT Gandhinagar",
	"iit dhanbad":           "IIT (ISM) Dhanbad",
	"ism dhanbad":           "IIT (ISM) Dhanbad",
	"indian school of mines dhanbad": "IIT (ISM) Dhanbad",
	"iit ism dhanbad":       "IIT (ISM) Dhanbad",
	"iit ropar":             "IIT Ropar",
	"iit tirupati":          "IIT Tirupati",
	"iit goa":               "IIT Goa",
	"iit dharwad":           "IIT Dharwad",
	"iit jammu":             "IIT Jammu",

	// NITs
	"nit":                     "NIT",
	"nit trichy":             "NIT Trichy",
	"nit tiruchirappalli":    "NIT Trichy",
	"national institute of technology trichy":       "NIT Trichy",
	"nit surathkal":         "NIT Surathkal",
	"nitk":                  "NIT Surathkal",
	"nit karnataka":         "NIT Surathkal",
	"national institute of technology karnataka":    "NIT Surathkal",
	"nit warangal":          "NIT Warangal",
	"nitw":                  "NIT Warangal",
	"national institute of technology warangal":     "NIT Warangal",
	"nit calicut":           "NIT Calicut",
	"nitc":                  "NIT Calicut",
	"national institute of technology calicut":      "NIT Calicut",
	"nit durgapur":          "NIT Durgapur",
	"nitdgp":                "NIT Durgapur",
	"nit rourkela":          "NIT Rourkela",
	"nitrkl":                "NIT Rourkela",
	"nit kurukshetra":       "NIT Kurukshetra",
	"nit kkr":               "NIT Kurukshetra",
	"nit allahabad":         "NIT Allahabad",
	"nit bhopal":            "NIT Bhopal",
	"nit manipal":           "NIT Manipal",
	"nit patna":             "NIT Patna",
	"nit raipur":            "NIT Raipur",
	"nit srinagar":          "NIT Srinagar",
	"nit silchar":           "NIT Silchar",
	"nit jaipur":            "NIT Jaipur",
	"nit delhi":             "NIT Delhi",
	"nit agartala":          "NIT Agartala",
	"nit puducherry":        "NIT Puducherry",
	"nit nagpur":            "NIT Nagpur",
	"nit hamirpur":          "NIT Hamirpur",
	"nit mizoram":           "NIT Mizoram",
	"nit goa":               "NIT Goa",
	"nit meghalaya":         "NIT Meghalaya",
	"nit sikkim":            "NIT Sikkim",
	"nit arunachal pradesh": "NIT Arunachal Pradesh",
	"nit nagaland":          "NIT Nagaland",
	"nit uttarakhand":       "NIT Uttarakhand",
	"nit manipur":           "NIT Manipur",
	"nit tripura":           "NIT Tripura",
	"nit andhra pradesh":    "NIT Andhra Pradesh",

	// IIITs
	"iiit":                    "IIIT",
	"iiit hyderabad":         "IIIT Hyderabad",
	"iiith":                  "IIIT Hyderabad",
	"iiit bangalore":         "IIIT Bangalore",
	"iiitb":                  "IIIT Bangalore",
	"iiit allahabad":         "IIIT Allahabad",
	"iiita":                  "IIIT Allahabad",
	"iiit delhi":             "IIIT Delhi",
	"iiitd":                  "IIIT Delhi",
	"iiit kanchipuram":       "IIIT Kanchipuram",
	"iiit kalyani":           "IIIT Kalyani",
	"iiit kota":              "IIIT Kota",
	"iiit bhubaneswar":      "IIIT Bhubaneswar",
	"iiit lucknow":           "IIIT Lucknow",
	"iiit manipur":           "IIIT Manipur",
	"iiit nagpur":            "IIIT Nagpur",
	"iiit pune":              "IIIT Pune",
	"iiit ranchi":            "IIIT Ranchi",
	"iiit surat":             "IIIT Surat",
	"iiit vadodara":          "IIIT Vadodara",
	"iiit kottayam":          "IIIT Kottayam",
	"iiit dharwad":           "IIIT Dharwad",
	"iiit guwahati":          "IIIT Guwahati",
	"iiit sonepat":           "IIIT Sonepat",
	"iiit jammu":             "IIIT Jammu",
	"iiit sricity":           "IIIT Sri City",

	// IIMs
	"iim":                    "IIM",
	"iim ahmedabad":          "IIM Ahmedabad",
	"iima":                   "IIM Ahmedabad",
	"iim bangalore":          "IIM Bangalore",
	"iimb":                   "IIM Bangalore",
	"iim calcutta":           "IIM Calcutta",
	"iim kolkata":            "IIM Calcutta",
	"iimc":                   "IIM Calcutta",
	"iim lucknow":            "IIM Lucknow",
	"iiml":                   "IIM Lucknow",
	"iim indore":             "IIM Indore",
	"iimi":                   "IIM Indore",
	"iim kozhikode":          "IIM Kozhikode",
	"iimk":                   "IIM Kozhikode",
	"iim shillong":           "IIM Shillong",
	"iims":                   "IIM Shillong",
	"iim rohtak":             "IIM Rohtak",
	"iim udaipur":            "IIM Udaipur",
	"iim ranchi":             "IIM Ranchi",
	"iim raipur":             "IIM Raipur",
	"iim tiruchirappalli":    "IIM Tiruchirappalli",
	"iim trichy":             "IIM Tiruchirappalli",
	"iim kashipur":           "IIM Kashipur",
	"iim sambalpur":          "IIM Sambalpur",
	"iim bodh gaya":          "IIM Bodh Gaya",
	"iim amritsar":           "IIM Amritsar",
	"iim nagpur":             "IIM Nagpur",
	"iim sirmaur":            "IIM Sirmaur",
	"iim jammu":              "IIM Jammu",
	"iim mumbai":             "IIM Mumbai",

	// AIIMS
	"aiims":                  "AIIMS",
	"aiims delhi":            "AIIMS Delhi",
	"aiims new delhi":        "AIIMS Delhi",
	"aiims rishikesh":        "AIIMS Rishikesh",
	"aiims bhopal":           "AIIMS Bhopal",
	"aiims bhubaneswar":     "AIIMS Bhubaneswar",
	"aiims jodhpur":          "AIIMS Jodhpur",
	"aiims patna":            "AIIMS Patna",
	"aiims raipur":           "AIIMS Raipur",
	"aiims nagpur":           "AIIMS Nagpur",
	"aiims gorakhpur":        "AIIMS Gorakhpur",
	"aiims bathinda":         "AIIMS Bathinda",
	"aiims kalyani":          "AIIMS Kalyani",
	"aiims deoghar":          "AIIMS Deoghar",
	"aiims guwahati":         "AIIMS Guwahati",
	"aiims mangalagiri":      "AIIMS Mangalagiri",

	// Central Universities (DU, JNU, BHU, etc.)
	"du":                               "University of Delhi",
	"delhi university":                 "University of Delhi",
	"jnu":                              "Jawaharlal Nehru University",
	"jawaharlal nehru university":      "Jawaharlal Nehru University",
	"bhu":                              "Banaras Hindu University",
	"banaras hindu university":         "Banaras Hindu University",
	"amu":                              "Aligarh Muslim University",
	"aligarh muslim university":        "Aligarh Muslim University",
	"jamia":                            "Jamia Millia Islamia",
	"jamia millia islamia":             "Jamia Millia Islamia",
	"jmi":                              "Jamia Millia Islamia",
	"hcru":                             "University of Hyderabad",
	"hyderabad central university":     "University of Hyderabad",
	"hyderabad university":             "University of Hyderabad",
	"tezpur university":                "Tezpur University",
	"pondicherry university":           "Pondicherry University",
	"visva bharati":                    "Visva-Bharati University",
	"visvabharati":                     "Visva-Bharati University",

	// Important State / Deemed / Private
	"anna university":                  "Anna University",
	"anna univ":                        "Anna University",
	"jntu":                             "JNTU Hyderabad",
	"jawaharlal nehru technological university":    "JNTU Hyderabad",
	"jntuh":                            "JNTU Hyderabad",
	"jntu hyderabad":                   "JNTU Hyderabad",
	"osmania university":               "Osmania University",
	"ou":                               "Osmania University",
	"pune university":                  "Savitribai Phule Pune University",
	"sppu":                             "Savitribai Phule Pune University",
	"university of pune":               "Savitribai Phule Pune University",
	"mumbai university":                "University of Mumbai",
	"university of mumbai":             "University of Mumbai",
	"calcutta university":              "University of Calcutta",
	"university of calcutta":           "University of Calcutta",
	"madras university":                "University of Madras",
	"university of madras":             "University of Madras",
	"bangalore university":             "Bangalore University",
	"mangalore university":             "Mangalore University",
	"kerala university":                "University of Kerala",
	"university of kerala":             "University of Kerala",
	"mg university":                    "Mahatma Gandhi University",
	"mahatma gandhi university":        "Mahatma Gandhi University",
	"gu":                               "University of Gauhati",
	"gauhati university":               "University of Gauhati",
	"panjab university":                "Panjab University",
	"chandigarh university":            "Chandigarh University",
	"cu":                               "Chandigarh University",
	"amrita university":                "Amrita University",
	"amrita vishwa vidyapeetham":       "Amrita University",
	"vit":                              "VIT",
	"vit vellore":                      "VIT Vellore",
	"vellore institute of technology":  "VIT Vellore",
	"vit chennai":                      "VIT Chennai",
	"bits":                             "BITS Pilani",
	"bits pilani":                      "BITS Pilani",
	"birla institute of technology and science":     "BITS Pilani",
	"bits hyderabad":                   "BITS Hyderabad",
	"bits goa":                         "BITS Goa",
	"bits dubai":                       "BITS Dubai",
	"manipal university":               "Manipal Academy of Higher Education",
	"manipal academy of higher education":           "Manipal Academy of Higher Education",
	"mahe":                             "Manipal Academy of Higher Education",
	"manipal institute of technology":  "Manipal Academy of Higher Education",
	"dit":                              "DIT",
	"dit university":                   "DIT",
	"dhirubhai institute of technology": "DIT",
	"thapar university":                "Thapar Institute of Engineering and Technology",
	"thapar institute of engineering and technology": "Thapar Institute of Engineering and Technology",
	"thapar":                           "Thapar Institute of Engineering and Technology",
	"lnmiit":                           "LNMIIT Jaipur",
	"lnmiit jaipur":                    "LNMIIT Jaipur",
	"lal bahadur shastri institute of technology":   "LNMIIT Jaipur",
	"christ university":                "Christ University",
	"christ bangalore":                 "Christ University",
	"srcc":                             "SRCC",
	"shri ram college of commerce":     "SRCC",
	"lsr":                              "Lady Shri Ram College for Women",
	"lady shri ram college":            "Lady Shri Ram College for Women",
	"vgsom":                            "IIT Kharagpur",
	"vinod gupta school of management": "IIT Kharagpur",
	"som iit kharagpur":                "IIT Kharagpur",
	"doeacc":                           "DOEACC",
	"nielit":                           "NIELIT",
	"nif":                              "NIFT",
	"nift":                             "NIFT",
	"national institute of fashion technology":        "NIFT",
	"nid":                              "National Institute of Design",
	"national institute of design":     "National Institute of Design",
	"iisc":                             "IISc Bangalore",
	"iisc bangalore":                   "IISc Bangalore",
	"indian institute of science":      "IISc Bangalore",
	"isi":                              "Indian Statistical Institute",
	"indian statistical institute":     "Indian Statistical Institute",
	"tiss":                             "Tata Institute of Social Sciences",
	"tata institute of social sciences": "Tata Institute of Social Sciences",
	"tifr":                             "Tata Institute of Fundamental Research",
	"tata institute of fundamental research":          "Tata Institute of Fundamental Research",
	"ncert":                            "NCERT",
	"ignou":                            "IGNOU",
	"indira gandhi national open university":          "IGNOU",
	"nsut":                             "NSUT Delhi",
	"nsut delhi":                       "NSUT Delhi",
	"netaji subhas university of technology":          "NSUT Delhi",
	"dtu":                              "DTU Delhi",
	"dtu delhi":                        "DTU Delhi",
	"delhi technological university":   "DTU Delhi",
	"iiitd delhi":                      "IIIT Delhi",
	"igdtuw":                           "IGDTUW Delhi",
	"indira gandhi delhi technical university for women": "IGDTUW Delhi",
	"rvce":                             "RV College of Engineering",
	"rv college of engineering":        "RV College of Engineering",
	"bmsce":                            "BMS College of Engineering",
	"bms college of engineering":       "BMS College of Engineering",
	"pes university":                   "PES University",
	"pes institute of technology":      "PES University",
	"pesit":                            "PES University",
	"reva university":                  "REVA University",
	"dayananda sagar university":       "Dayananda Sagar University",
	"dsce":                             "Dayananda Sagar College of Engineering",
	"ms ramaiah institute of technology": "MS Ramaiah Institute of Technology",
	"msrit":                            "MS Ramaiah Institute of Technology",
	"ramaiah institute of technology":  "MS Ramaiah Institute of Technology",
	"presidency university bangalore":  "Presidency University Bangalore",
	"jss academy of technical education": "JSS Academy of Technical Education",
	"jssate":                           "JSS Academy of Technical Education",
	"coep":                             "College of Engineering Pune",
	"college of engineering pune":      "College of Engineering Pune",
	"pict":                             "PICT Pune",
	"pune institute of computer technology":           "PICT Pune",
	"viit":                             "VIIT Pune",
	"vishwakarma institute of information technology": "VIIT Pune",
	"walchand college of engineering":  "Walchand College of Engineering Sangli",
	"walchand":                         "Walchand College of Engineering Sangli",
	"mit pune":                         "MIT Pune",
	"maharastra institute of technology": "MIT Pune",
	"sgpgi":                            "SGPGI Lucknow",
	"sanjay gandhi postgraduate institute of medical sciences": "SGPGI Lucknow",
	"pgimer":                           "PGIMER Chandigarh",
	"post graduate institute of medical education and research": "PGIMER Chandigarh",
	"nimhans":                          "NIMHANS Bangalore",
	"national institute of mental health and neuro sciences": "NIMHANS Bangalore",
	"afmc":                             "Armed Forces Medical College",
	"armed forces medical college":     "Armed Forces Medical College",
}

// Normalize converts any variant of a university/college name into a canonical form.
// Pipeline:
//
//	Step 1 — Trim + lowercase
//	Step 2 — Remove dots (D.I.T → dit) then all other punctuation
//	Step 3 — Collapse whitespace
//	Step 4 — Expand abbreviations (univ → university, inst → institute)
//	Step 5 — Look up the full string in alias table → return canonical if found
//	Step 6 — Strip filler words (university, college, of, the, etc.) and re-check alias table
//	Step 7 — If still no match, return title-cased expanded string as fallback
func Normalize(input string) string {
	s := strings.TrimSpace(input)
	if s == "" {
		return ""
	}

	// Step 1: lowercase everything so matching is case-insensitive
	s = strings.ToLower(s)

	// Step 2: remove dots entirely (so D.I.T → dit, not d i t)
	s = reDot.ReplaceAllString(s, "")
	// remove remaining punctuation (colons, commas, hyphens, etc.)
	s = rePunct.ReplaceAllString(s, "")

	// Step 3: collapse multiple spaces into one
	s = reSpaces.ReplaceAllString(s, " ")
	s = strings.TrimSpace(s)

	// Step 4: expand known abbreviations (univ → university, inst → institute)
	parts := strings.Fields(s)
	expanded := make([]string, 0, len(parts))
	for _, p := range parts {
		if repl, ok := abbreviations[p]; ok {
			expanded = append(expanded, repl)
		} else {
			expanded = append(expanded, p)
		}
	}
	s = strings.Join(expanded, " ")

	// Step 5: try the alias table with the full expanded string
	if canon, ok := aliasTable[s]; ok {
		return canon
	}

	// Step 6: strip filler words (university, college, of, the, etc.)
	// and try the alias table again. Catches cases like "dit university" → "dit"
	noFiller := make([]string, 0, len(expanded))
	for _, p := range expanded {
		if !fillerWords[p] {
			noFiller = append(noFiller, p)
		}
	}
	if len(noFiller) > 0 {
		cleaned := strings.Join(noFiller, " ")
		if canon, ok := aliasTable[cleaned]; ok {
			return canon
		}
	}

	// Step 7: no alias matched → return title-cased form as a reasonable fallback
	return titleCase(strings.Join(expanded, " "))
}

// titleCase capitalises the first letter of each word.
// Example: "indian institute of science" → "Indian Institute Of Science"
func titleCase(s string) string {
	parts := strings.Fields(s)
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}
