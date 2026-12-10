package commentary

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Line is one commentary line about one beat, in both languages.
type Line struct {
	Beat string `json:"beat"`
	En   string `json:"en"`
	Ko   string `json:"ko"`
}

// termWords lists how each game term may be written. A line that uses one of
// these words is claiming the term happened, so it must be in the beat's Terms.
// Plain "go" and "stop" are everyday English words, so only their Korean
// forms count as claims.
var termWords = map[string][]string{
	"ppeok":     {"ppeok", "뻑"},
	"jjok":      {"jjok"},
	"ttadak":    {"ttadak", "따닥"},
	"sweep":     {"sweep", "swept", "sseul", "싹쓸이"},
	"steal":     {"steal", "stole", "stolen", "뺏"},
	"go":        {"고 선언", "고를 외", "고를 부르", "고를 불"}, // never bare "고": it is inside 최고, 고민...
	"stop":      {"스톱"},
	"go-bak":    {"go-bak", "go bak", "gobak", "고박"},
	"pi-bak":    {"pi-bak", "pi bak", "pibak", "피박"},
	"gwang-bak": {"gwang-bak", "gwang bak", "gwangbak", "광박"},
	"nagari":    {"nagari", "나가리"},
}

var digits = regexp.MustCompile(`\d+`)

// Check returns the problems with one line, or nil if it may be shown.
// It checks what can be checked without a second model: every number must
// be one of the beat's numbers, every game term must have happened by then,
// and the Korean line must be Korean.
func Check(l Line, b Beat) []string {
	var problems []string
	if strings.TrimSpace(l.En) == "" {
		problems = append(problems, "the English line is empty")
	}
	if hasHangul(l.En) {
		problems = append(problems, "the English line contains Korean; use English card names there")
	}
	if !hasHangul(l.Ko) {
		problems = append(problems, "the Korean line is not in Korean")
	}
	for _, text := range []string{l.En, l.Ko} {
		for _, d := range digits.FindAllString(text, -1) {
			n, _ := strconv.Atoi(d)
			if !slices.Contains(b.Numbers, n) {
				problems = append(problems, fmt.Sprintf("the number %d is not in the facts", n))
			}
		}
		lower := strings.ToLower(text)
		for term, words := range termWords {
			for _, w := range words {
				if strings.Contains(lower, w) && !slices.Contains(b.Terms, term) {
					problems = append(problems, fmt.Sprintf("it mentions %s (%q), which has not happened by this moment", term, w))
					break
				}
			}
		}
	}
	return dedupeByTerm(problems)
}

// dedupeByTerm keeps one problem per number or term, so "ppeok" in English
// and "뻑" in Korean are reported once.
func dedupeByTerm(problems []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range problems {
		key := p
		if i := strings.Index(p, " ("); i > 0 {
			key = p[:i]
		}
		if !seen[key] {
			seen[key] = true
			out = append(out, p)
		}
	}
	return out
}

func hasHangul(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}
