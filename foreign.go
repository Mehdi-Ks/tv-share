package main

// Subtitles for the hard of hearing sometimes describe the lines spoken in another language
// ("[speaks Chakobsa]") instead of translating them. checkForeign counts those lines so the page
// can warn before such subtitles are built into a movie.

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ForeignCheck is what the page needs to decide whether to warn.
type ForeignCheck struct {
	Described  int      `json:"described"`  // lines that only say another language is spoken
	Translated int      `json:"translated"` // lines in another language that come with their words
	Examples   []string `json:"examples"`   // a few of the described ones, e.g. "[speaks Chakobsa]"
	Warn       bool     `json:"warn"`
}

var (
	reCueTime   = regexp.MustCompile(`\d+:\d+:\d+[,.]\d+\s*-->`)
	reBracketed = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)`)
	reMarkup    = regexp.MustCompile(`<[^>]+>|\{[^}]*\}`)
	// "speaks Chakobsa", "Stilgar speaking Chakobsa", "in Korean", "shouts in Spanish", "continues in French"
	reInLanguage = regexp.MustCompile(`\b(?:[Ss]peak\w*|[Ss]ays?|[Ss]aid|[Ss]hout\w*|[Ww]hisper\w*|[Cc]hant\w*|[Ss]ing\w*|[Mm]utter\w*|[Yy]ell\w*|[Cc]ontinues\w*|[Rr]epl\w+|[Ii]n)\s+(?:in\s+)?(?:a\s+|an\s+)?([A-Z][\w'-]+)`)
	// "alien language", "in a foreign language", "native tongue"
	reVagueLanguage = regexp.MustCompile(`(?i)\b(?:foreign|alien|native|another|unknown)\s+(?:language|tongue)\b`)
	notALanguage    = map[string]bool{"English": true, "Speaking": true, "Distance": true, "Unison": true, "Softly": true,
		"Quietly": true, "Background": true, "Turn": true, "Reverse": true, "Silence": true, "Pain": true}
)

// foreignNote returns the bracketed note if it says a foreign language is spoken, else "".
func foreignNote(cue string) string {
	for _, b := range reBracketed.FindAllString(cue, -1) {
		inner := b[1 : len(b)-1]
		if strings.ToUpper(inner) == inner { // "[SPEAKS FREMEN]": give the words capitals only at the start
			inner = titleWords(strings.ToLower(inner))
		}
		if reVagueLanguage.MatchString(inner) {
			return b
		}
		for _, m := range reInLanguage.FindAllStringSubmatch(inner, -1) {
			if !notALanguage[m[1]] {
				return b
			}
		}
	}
	return ""
}

func titleWords(s string) string {
	w := strings.Fields(s)
	for i, x := range w {
		w[i] = strings.ToUpper(x[:1]) + x[1:]
	}
	return strings.Join(w, " ")
}

// checkForeignText looks at every line of an .srt file's text.
func checkForeignText(srt string) ForeignCheck {
	c := ForeignCheck{Examples: []string{}}
	srt = strings.TrimPrefix(strings.ReplaceAll(srt, "\r\n", "\n"), string(rune(0xFEFF))) // byte order mark
	for _, block := range strings.Split(srt, "\n\n") {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		var text []string
		for _, l := range lines {
			if reCueTime.MatchString(l) || strings.TrimSpace(l) == "" || isDigits(strings.TrimSpace(l)) {
				continue
			}
			text = append(text, reMarkup.ReplaceAllString(l, ""))
		}
		cue := strings.Join(text, " ")
		note := foreignNote(cue)
		if note == "" {
			continue
		}
		rest := strings.Trim(reBracketed.ReplaceAllString(cue, ""), " -–—:.…♪")
		if letters(rest) >= 2 {
			c.Translated++
			continue
		}
		c.Described++
		if len(c.Examples) < 3 && !contains(c.Examples, note) {
			c.Examples = append(c.Examples, note)
		}
	}
	// Some lines are left untranslated in the film itself; warn only when most of them are.
	c.Warn = c.Described >= 8 && c.Translated*2 < c.Described
	return c
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func letters(s string) int {
	n := 0
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r > 127 {
			n++
		}
	}
	return n
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// CheckSubtitles says whether a subtitle file describes foreign-language lines instead of translating them.
func (a *App) CheckSubtitles(subPath string) (ForeignCheck, error) {
	if !strings.EqualFold(filepath.Ext(subPath), ".srt") {
		return ForeignCheck{}, fmt.Errorf("not a subtitle file")
	}
	f, err := os.Open(subPath)
	if err != nil {
		return ForeignCheck{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 8<<20))
	if err != nil {
		return ForeignCheck{}, err
	}
	return checkForeignText(string(b)), nil
}
