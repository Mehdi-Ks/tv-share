package main

import (
	"strconv"
	"strings"
	"testing"
)

func srtOf(lines ...string) string {
	var b strings.Builder
	for i, l := range lines {
		b.WriteString(strconv.Itoa(i+1) + "\n00:00:01,000 --> 00:00:02,000\n" + l + "\n\n")
	}
	return b.String()
}

func TestForeignCheck(t *testing.T) {
	described := []string{"[speaks Chakobsa]", "[Stilgar speaking Chakobsa]", "- [Jessica vomits]\n- [speaks Chakobsa]",
		"[shouts in Chakobsa]", "[speaking in Chakobsa]", "[male voice in alien language]", "(SPEAKING KOREAN)",
		"[sentinel leader speaks Chakobsa]", "<i>[whispers in Spanish]</i>"}
	translated := []string{"[in Chakobsa] You question the prophecy?", "[whispering in Chakobsa]\nWill you always be with me?"}
	normal := []string{"[in English] Quiet.", "[gunshots in distance]", "[Jessica gags]", "[crowd chanting in unison]",
		"Don't let it out.", "[Irulan] Imperial Diary.", "[CONTINUES SPEAKING]"}

	bad := checkForeignText(srtOf(append(append([]string{}, described...), normal...)...))
	if bad.Described != len(described) || bad.Translated != 0 || !bad.Warn || len(bad.Examples) != 3 {
		t.Errorf("describing subtitles: %+v", bad)
	}
	if bad.Examples[0] != "[speaks Chakobsa]" {
		t.Errorf("examples: %q", bad.Examples)
	}

	// The film leaves some lines untranslated on purpose: as many translated as described is fine.
	mixed := append(append([]string{}, described...), translated...)
	mixed = append(mixed, translated...)
	mixed = append(mixed, translated...)
	mixed = append(mixed, translated...)
	mixed = append(mixed, translated...)
	if c := checkForeignText(srtOf(mixed...)); c.Warn || c.Translated != 10 {
		t.Errorf("mostly translated subtitles should not warn: %+v", c)
	}
	if c := checkForeignText(srtOf(normal...)); c.Described != 0 || c.Translated != 0 || c.Warn {
		t.Errorf("ordinary subtitles: %+v", c)
	}
	if c := checkForeignText(srtOf(described[:5]...)); c.Warn {
		t.Errorf("a handful of lines should not warn: %+v", c)
	}
}

func TestOSResultOrder(t *testing.T) {
	plain, hi, fpo := OSResult{Downloads: 10}, OSResult{HI: true, Downloads: 900}, OSResult{FPO: true, Downloads: 5000}
	if !(osRank(plain) < osRank(hi) && osRank(hi) < osRank(fpo)) {
		t.Error("plain, then hard of hearing, then foreign parts only")
	}
}
