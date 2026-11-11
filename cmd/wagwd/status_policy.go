package main

import (
	"regexp"
	"strings"
)

var statusSpace = regexp.MustCompile(`\s+`)

// statusPolicyReason returns an empty reason when the image remains publishable.
func statusPolicyReason(body string) string {
	text := " " + statusSpace.ReplaceAllString(normalizeText(body), " ") + " "
	for _, phrase := range []string{
		" jangan dipost", " jangan di post", " jangan share", " jangan dishare",
		" jangan dibagikan", " tidak untuk dipost", " tidak untuk di post",
		" tidak untuk dibagikan", " tidak dibagikan", " dilarang dipost", " dilarang dibagikan",
		" tidak boleh dipost", " tidak boleh dibagikan", " mohon tidak dipost",
		" mohon jangan disebar", " jangan disebarluaskan", " jangan disebar ke luar", " tidak untuk publik",
	} {
		if strings.Contains(text, phrase) {
			return "explicit_prohibition"
		}
	}
	if strings.Contains(text, " jangan hanya ") || strings.Contains(text, " jangan cuma ") || strings.Contains(text, " tidak hanya ") || strings.Contains(text, " tidak cuma ") {
		return ""
	}
	for _, phrase := range []string{" status pribadi ", " story pribadi ", " media sosial pribadi ", " akun pribadi ", " posting juga di status ", " unggah juga ke status "} {
		if strings.Contains(text, phrase) {
			return ""
		}
	}
	for _, phrase := range []string{" hanya untuk internal ", " khusus internal ", " untuk internal saja ", " internal saja ", " hanya untuk unit ", " khusus unit ", " cukup sebarkan ke unit ", " cukup bagikan ke unit ", " cukup dibagikan ke unit ", " hanya disebarkan ke unit ", " ke unit kerja masing masing ", " ke unit masing masing "} {
		if strings.Contains(text, phrase) {
			return "internal_only"
		}
	}
	return ""
}
