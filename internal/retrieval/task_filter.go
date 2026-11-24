package retrieval

// nonCodeLanguages are indexed for explicit search but left out of task context:
// changelogs, docs, manifests and build files crowd out the code an agent edits.
var nonCodeLanguages = map[string]struct{}{
	"markdown":   {},
	"json":       {},
	"yaml":       {},
	"toml":       {},
	"makefile":   {},
	"dockerfile": {},
	"gomod":      {},
	"gosum":      {},
	"gitignore":  {},
	"plain_text": {},
}

func isCodeLanguage(language string) bool {
	_, nonCode := nonCodeLanguages[language]

	return !nonCode
}

func codeOnly(values []SearchResult) []SearchResult {
	result := make([]SearchResult, 0, len(values))
	for _, value := range values {
		if isCodeLanguage(value.Language) {
			result = append(result, value)
		}
	}

	return result
}
