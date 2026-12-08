package kb

import (
	"html"
	"io/fs"
	"regexp"
	"strings"

	"kzzirgb/assets"
)

var reText = regexp.MustCompile(`<(tc_\w+)>([^<]*)</`)

// Strings reads the original interface strings of a language ("sc" or "en"):
// text.xml and led.xml, by their tc_ IDs.
func Strings(lang string) map[string]string {
	out := map[string]string{}
	for _, name := range []string{"text/" + lang + ".xml", "text/led_" + lang + ".xml"} {
		b, err := fs.ReadFile(assets.FS, name)
		if err != nil {
			continue
		}
		for _, m := range reText.FindAllStringSubmatch(string(b), -1) {
			out[m[1]] = strings.TrimSpace(html.UnescapeString(m[2]))
		}
	}
	return out
}
