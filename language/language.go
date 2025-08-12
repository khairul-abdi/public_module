package language

var languages = map[string]string{
	"en": "English",
	"id": "Indonesian",
	"es": "Spanish",
	// Add more as needed
}

// Name returns the language name for a given code
func Name(code string) string {
	if name, ok := languages[code]; ok {
		return name
	}
	return "Unknown"
}

// Code returns the code for a given language name
func Code(name string) string {
	for code, lang := range languages {
		if lang == name {
			return code
		}
	}
	return ""
}
