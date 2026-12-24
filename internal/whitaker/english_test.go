package whitaker

import (
	"strings"
	"testing"
)

func TestLookupEnglishBasicAndFilters(t *testing.T) {
	eng := getTestEngine(t)

	// Empty query
	if empty := eng.LookupEnglish("   ", ""); empty.Found || len(empty.Matches) != 0 {
		t.Errorf("empty query = %+v", empty)
	}

	// Unknown query
	if unk := eng.LookupEnglish("xyzzyplughnonexistent", ""); unk.Found {
		t.Errorf("unknown query unexpectedly found: %+v", unk)
	}

	// Common English words -> expected core Latin lemmas
	for _, tc := range []struct {
		query   string
		pos     string
		wantSub string
	}{
		{"love", "", "am"},
		{"love", "V", "amo"},
		{"love", "verb", "amo"},
		{"love", "N", "amor"},
		{"love", "noun", "amor"},
		{"bread", "N", "panis"},
		{"king", "N", "rex"},
		{"god", "N", "deus"},
		{"peace", "N", "pax"},
		{"pray", "V", "or"},
		{"merciful", "ADJ", "misericor"},
		{"always", "ADV", "semper"},
		{"with", "PREP", "cum"},
		{"and", "CONJ", "et"},
	} {
		res := eng.LookupEnglish(tc.query, tc.pos)
		if !res.Found || len(res.Matches) == 0 {
			t.Errorf("LookupEnglish(%q, %q) not found", tc.query, tc.pos)
			continue
		}
		foundSub := false
		for _, m := range res.Matches[:min(5, len(res.Matches))] {
			if strings.Contains(strings.ToLower(m.Lemma), tc.wantSub) {
				foundSub = true
				break
			}
		}
		if !foundSub {
			t.Errorf("LookupEnglish(%q, %q) top 5 did not contain %q: %+v", tc.query, tc.pos, tc.wantSub, res.Matches[:min(5, len(res.Matches))])
		}
	}

	// Inflected English words & irregular stems
	for _, w := range []string{"kings", "loved", "praying", "cities", "children", "went", "better", "running", "wishes", "carried", "saved", "quickly", "begged"} {
		res := eng.LookupEnglish(w, "")
		if !res.Found {
			t.Errorf("expected inflected English word %q to match", w)
		}
	}

	// Direct check of English stemmer branches (including -es, -ied, -d, -ly, doubled consonant)
	for _, w := range []string{"churches", "carried", "begged", "loved", "running", "quickly"} {
		if cands := englishStemCandidates(w); len(cands) == 0 {
			t.Errorf("englishStemCandidates(%q) returned empty", w)
		}
	}

	// Multi-word queries
	for _, q := range []string{"chief priest", "good fortune", "holy spirit"} {
		res := eng.LookupEnglish(q, "")
		if !res.Found {
			t.Errorf("expected multi-word query %q to match", q)
		}
	}

	// Proper nouns (capitalized)
	if res := eng.LookupEnglish("Peter", ""); !res.Found {
		t.Errorf("expected Peter to be found")
	}
	if res := eng.LookupEnglish("Rome", ""); !res.Found {
		t.Errorf("expected Rome to be found")
	}

	// ParadigmForEntry works on EnglishLookup EntryID
	bread := eng.LookupEnglish("bread", "N")
	if !bread.Found {
		t.Fatalf("bread not found")
	}
	if !bread.Matches[0].CanInflect {
		t.Fatalf("expected top bread match to be inflectable: %+v", bread.Matches[0])
	}
	p, err := eng.ParadigmForEntry(bread.Matches[0].EntryID)
	if err != nil || p.Kind != "noun" {
		t.Errorf("ParadigmForEntry(%d) = (%+v, %v)", bread.Matches[0].EntryID, p.Kind, err)
	}
}

func TestEnglishHelpersCoverage(t *testing.T) {
	if got := stripAnnotatedNotes("love (strongly) [in ~ => truly]; favor"); got != "love  ; favor" {
		t.Errorf("stripAnnotatedNotes = %q", got)
	}
	if got := normalizeEnglish("  To Love, "); got != "love" {
		t.Errorf("normalizeEnglish = %q", got)
	}
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"ALL", ""},
		{"adjective", "ADJ"},
		{"adverb", "ADV"},
		{"preposition", "PREP"},
		{"conjunction", "CONJ"},
		{"pronoun", "PRON"},
		{"interjection", "INTERJ"},
		{"numeral", "NUM"},
		{"PACK", "PACK"},
	} {
		if got := normalizeEnglishPOS(tc.in); got != tc.want {
			t.Errorf("normalizeEnglishPOS(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	for i := 1; i <= 6; i++ {
		if ordinalDecl(i) == "" {
			t.Errorf("ordinalDecl(%d) empty", i)
		}
	}
	for _, pos := range []string{"N", "V", "ADJ", "ADV", "PREP", "CONJ", "PRON", "INTERJ", "NUM", "X"} {
		if got := describeEntryPOS(DictEntry{POS: pos, Which: 1}); got == "" {
			t.Errorf("describeEntryPOS(%q) empty", pos)
		}
	}
	if got := describeEntryPOS(DictEntry{POS: "V", Which: 0}); got != "Verb" {
		t.Errorf("describeEntryPOS(V 0) = %q", got)
	}
	if got := headwordFromLemma("rex, regis (M)"); got != "rex" {
		t.Errorf("headwordFromLemma = %q", got)
	}
	if got := findMatchedSense("love; cherish", ""); got != "" {
		t.Errorf("findMatchedSense empty = %q", got)
	}
	if got := findMatchedSense("love; cherish", "missingterm"); got != "love" {
		t.Errorf("findMatchedSense fallback = %q", got)
	}
}

func TestTranslateEnglishToLatin(t *testing.T) {
	eng := getTestEngine(t)

	empty := eng.TranslateEnglishToLatin("   ")
	if empty.WordCount != 0 || empty.Approximate != "" {
		t.Errorf("empty translation = %+v", empty)
	}

	tr := eng.TranslateEnglishToLatin("The Lord is my shepherd, and the xyzzyplugh waits.")
	if tr.WordCount != 9 {
		t.Errorf("WordCount = %d, want 9", tr.WordCount)
	}
	if tr.Matched < 7 {
		t.Errorf("Matched = %d/%d (%q)", tr.Matched, tr.WordCount, tr.Approximate)
	}
	if strings.Contains(strings.ToLower(tr.Approximate), " the ") || strings.Contains(tr.Approximate, "  ") {
		t.Errorf("unexpected article or double space in %q", tr.Approximate)
	}
	if !strings.Contains(tr.Approximate, "Dominus") && !strings.Contains(tr.Approximate, "dominus") {
		t.Errorf("expected Lord -> Dominus in %q", tr.Approximate)
	}
	if !strings.Contains(tr.Approximate, "est") {
		t.Errorf("expected is -> est in %q", tr.Approximate)
	}
	if !strings.Contains(tr.Approximate, "xyzzyplugh") {
		t.Errorf("expected unknown word passthrough in %q", tr.Approximate)
	}
	sawOmitted := false
	for _, tok := range tr.Tokens {
		if tok.IsWord && strings.ToLower(tok.Original) == "the" && tok.Omitted {
			sawOmitted = true
		}
	}
	if !sawOmitted {
		t.Errorf("expected 'the' to be marked omitted: %+v", tr.Tokens)
	}
}
