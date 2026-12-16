package locales

import "github.com/egoist/mygo/i18n"

// fallbackAutonyms provides native language names for locales whose autonyms
// are not included in CLDR's modern coverage table.
var fallbackAutonyms = map[string]string{
	"eo":  "Esperanto",
	"ku":  "Kurdî (Kurmancî)",
	"ckb": "کوردیی ناوەندی",
	"mt":  "Malti",
	"tg":  "тоҷикӣ",
}

// DisplayName returns the native display name (autonym) for a BCP 47 tag,
// falling back to known native names and finally the tag itself.
func DisplayName(tag string) string {
	if name := i18n.Autonym(tag); name != "" {
		return name
	}
	if name, ok := fallbackAutonyms[tag]; ok {
		return name
	}
	return tag
}
