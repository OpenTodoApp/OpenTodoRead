package server

import (
	"maps"
	"net/http"
	"slices"
)

// languages are those the AI can write in when one is asked for by name, and how it is told: nothing a caller writes
// reaches the prompt. They are apart from languageName, the languages Read itself speaks. The app has the same
// (web/src/reader/languages.ts).
var languages = map[string]string{
	"ar": "Arabic", "bg": "Bulgarian", "ca": "Catalan", "cs": "Czech", "da": "Danish", "de": "German", "el": "Greek",
	"en": "English", "es": "Spanish", "fi": "Finnish", "fr": "French", "he": "Hebrew", "hi": "Hindi", "hr": "Croatian",
	"hu": "Hungarian", "id": "Indonesian", "it": "Italian", "ja": "Japanese", "ko": "Korean", "nl": "Dutch",
	"no": "Norwegian", "pl": "Polish", "pt": "European Portuguese", "pt-BR": "Brazilian Portuguese", "ro": "Romanian",
	"ru": "Russian", "sk": "Slovak", "sv": "Swedish", "tr": "Turkish", "uk": "Ukrainian", "vi": "Vietnamese",
	"zh": "Simplified Chinese", "zh-TW": "Traditional Chinese",
}

// ofArticle asks for a summary in the article's own language.
const ofArticle = "original"

var errLanguage = &failure{http.StatusBadRequest, "language", "Give a language by its code, such as es or uk."}

// languageCodes are the codes of languages in order, for the tools that name them.
func languageCodes() []string { return slices.Sorted(maps.Keys(languages)) }

// target is the language to translate into: English when none is named.
func target(raw string) (string, error) {
	if raw == "" {
		return "en", nil
	}
	if languages[raw] == "" {
		return "", errLanguage
	}
	return raw, nil
}
