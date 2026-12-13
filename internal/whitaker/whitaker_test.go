package whitaker

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

var (
	sharedOnce   sync.Once
	sharedEngine *Engine
	sharedErr    error
)

func getTestEngine(t *testing.T) *Engine {
	t.Helper()
	sharedOnce.Do(func() {
		sharedEngine, sharedErr = NewDefault()
	})
	if sharedErr != nil {
		t.Fatalf("NewDefault() failed: %v", sharedErr)
	}
	return sharedEngine
}

func TestLoaderAndStats(t *testing.T) {
	eng := getTestEngine(t)
	st := eng.Stats()
	if st["entries"] < 35000 {
		t.Fatalf("expected >35,000 DICTLINE.GEN entries, got %d", st["entries"])
	}
	if st["inflections"] < 1500 {
		t.Fatalf("expected >1,500 INFLECTS.LAT rules, got %d", st["inflections"])
	}
	if st["uniques"] < 50 {
		t.Fatalf("expected >50 UNIQUES.LAT entries, got %d", st["uniques"])
	}
	if st["tackons"] < 10 || st["prefixes"] < 50 || st["suffixes"] < 50 {
		t.Fatalf("unexpected addon counts: %+v", st)
	}

	// Verify LoadDir against real data/ directory
	dirEng, err := LoadDir(filepath.Join("..", "..", "data"))
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if dirEng.Stats()["entries"] != st["entries"] {
		t.Fatalf("LoadDir entry count mismatch")
	}

	// Verify LoadFS error paths when each required file is missing
	if _, err := LoadFS(fstest.MapFS{}); err == nil {
		t.Fatalf("expected error on missing DICTLINE.GEN")
	}
	if _, err := LoadFS(fstest.MapFS{"DICTLINE.GEN": &fstest.MapFile{Data: []byte("")}}); err == nil {
		t.Fatalf("expected error on missing INFLECTS.LAT")
	}
	if _, err := LoadFS(fstest.MapFS{
		"DICTLINE.GEN": &fstest.MapFile{Data: []byte("")},
		"INFLECTS.LAT": &fstest.MapFile{Data: []byte("")},
	}); err == nil {
		t.Fatalf("expected error on missing UNIQUES.LAT")
	}
	if _, err := LoadFS(fstest.MapFS{
		"DICTLINE.GEN": &fstest.MapFile{Data: []byte("")},
		"INFLECTS.LAT": &fstest.MapFile{Data: []byte("")},
		"UNIQUES.LAT":  &fstest.MapFile{Data: []byte("")},
	}); err == nil {
		t.Fatalf("expected error on missing ADDONS.LAT")
	}

	// EntryByID bounds
	if _, ok := eng.EntryByID(-1); ok {
		t.Fatalf("expected false for negative ID")
	}
	if _, ok := eng.EntryByID(9999999); ok {
		t.Fatalf("expected false for out-of-range ID")
	}
	if _, ok := eng.EntryByID(0); !ok {
		t.Fatalf("expected true for ID 0")
	}
}

func TestNormalizationAndDisplay(t *testing.T) {
	if got := NormalizeLatin("Cælum"); got != "caelum" {
		t.Errorf("NormalizeLatin(Cælum) = %q", got)
	}
	if got := NormalizeLatin("Cœli"); got != "coeli" {
		t.Errorf("NormalizeLatin(Cœli) = %q", got)
	}
	if got := NormalizeLatin("sanctificétur!"); got != "sanctificetur" {
		t.Errorf("NormalizeLatin(sanctificétur!) = %q", got)
	}
	if got := NormalizeLatin("Jésus Vívit ȳ"); got != "iesusuiuity" {
		t.Errorf("NormalizeLatin(Jésus Vívit ȳ) = %q", got)
	}
	if got := NormalizeLatin("áéíóú"); got != "aeiou" {
		t.Errorf("NormalizeLatin(áéíóú) = %q", got)
	}
	if got := DisplayLatin("  Dóminus!  "); got != "Dóminus" {
		t.Errorf("DisplayLatin = %q", got)
	}
}

func TestAnalyzeRealLiturgicalAndClassicalWords(t *testing.T) {
	eng := getTestEngine(t)

	// Empty input
	if res := eng.Analyze("   "); res.Found || len(res.Matches) != 0 {
		t.Fatalf("expected empty analysis for whitespace")
	}

	// Unknown nonsense word
	if res := eng.Analyze("xyzzyplugh"); res.Found {
		t.Fatalf("expected nonsense word not found")
	}

	cases := []struct {
		word         string
		wantPOS      string
		wantGramSub  string
		wantGlossSub string
	}{
		{"sanctificétur", "V", "Subjunctive", "sanctify"},
		{"panem", "N", "Accusative", "bread"},
		{"dimítte", "V", "Imperative", ""},
		{"Dóminus", "N", "Nominative", "owner"},
		{"in", "PREP", "Preposition", "in"},
		{"et", "CONJ", "Conjunction", "and"},
		{"omnis", "ADJ", "Adjective", "each"},
		{"loquitur", "V", "Deponent", "speak"},
		{"dixitque", "V", "Perfect", ""}, // enclitic -que
		{"agatur", "V", "Subjunctive", ""}, // UNIQUES.LAT
	}

	for _, tc := range cases {
		res := eng.Analyze(tc.word)
		if !res.Found {
			t.Errorf("Analyze(%q): expected found=true", tc.word)
			continue
		}
		matchedPOS := false
		matchedGram := false
		for _, m := range res.Matches {
			if m.POS == tc.wantPOS {
				matchedPOS = true
			}
			if strings.Contains(m.Grammar, tc.wantGramSub) {
				matchedGram = true
			}
		}
		if !matchedPOS {
			t.Errorf("Analyze(%q): no match with POS=%q (got %+v)", tc.word, tc.wantPOS, res.Matches[0])
		}
		if !matchedGram {
			t.Errorf("Analyze(%q): no match containing grammar %q (top=%q)", tc.word, tc.wantGramSub, res.Matches[0].Grammar)
		}
		if tc.wantGlossSub != "" && !strings.Contains(strings.ToLower(res.Matches[0].Meaning), tc.wantGlossSub) {
			t.Errorf("Analyze(%q): top meaning %q did not contain %q", tc.word, res.Matches[0].Meaning, tc.wantGlossSub)
		}
	}

	// Verify enclitic meanings for -que, -ve, -ne, -cum
	if got := formatEncliticMeaning("que", "said"); !strings.Contains(got, "and said") {
		t.Errorf("enclitic que: %q", got)
	}
	if got := formatEncliticMeaning("ue", "said"); !strings.Contains(got, "or said") {
		t.Errorf("enclitic ue: %q", got)
	}
	if got := formatEncliticMeaning("ne", "said"); !strings.Contains(got, "[question]") {
		t.Errorf("enclitic ne: %q", got)
	}
	if got := formatEncliticMeaning("cum", "us"); !strings.Contains(got, "with us") {
		t.Errorf("enclitic cum: %q", got)
	}
	if got := formatEncliticMeaning("met", "self"); !strings.Contains(got, "-met") {
		t.Errorf("enclitic default: %q", got)
	}

	// Prefix fallback path (synthetic prefixed word not directly in DICTLINE)
	prefRes := eng.Analyze("superamare")
	if !prefRes.Found {
		t.Errorf("expected prefix fallback to resolve superamare")
	}
}

func TestParadigmsNounsAdjectivesPronounsVerbs(t *testing.T) {
	eng := getTestEngine(t)

	// 1st–5th declension nouns
	nounTests := []struct {
		word    string
		wantNom string
		wantGen string
	}{
		{"gratia", "gratia", "gratiae"},
		{"dominus", "dominus", "domini"},
		{"regnum", "regnum", "regni"},
		{"nomen", "nomen", "nominis"},
		{"spiritus", "spiritus", "spiritus"},
		{"fides", "fides", "fidei"},
	}
	for _, nt := range nounTests {
		p, err := eng.ParadigmForWord(nt.word)
		if err != nil {
			t.Errorf("ParadigmForWord(%q) error: %v", nt.word, err)
			continue
		}
		if p.Kind != "noun" || len(p.NounRows) != 6 {
			t.Errorf("ParadigmForWord(%q): kind=%q rows=%d", nt.word, p.Kind, len(p.NounRows))
			continue
		}
		if p.NounRows[0].Singular != nt.wantNom || p.NounRows[1].Singular != nt.wantGen {
			t.Errorf("ParadigmForWord(%q): nom=%q gen=%q, want %q / %q",
				nt.word, p.NounRows[0].Singular, p.NounRows[1].Singular, nt.wantNom, nt.wantGen)
		}
	}

	// Adjectives (1st/2nd and 3rd declension)
	for _, w := range []string{"magnus", "omnis"} {
		p, err := eng.ParadigmForWord(w)
		if err != nil {
			t.Errorf("ParadigmForWord(%q) error: %v", w, err)
			continue
		}
		if p.Kind != "adjective" || len(p.GenderTables["M"]) != 6 || len(p.GenderTables["F"]) != 6 || len(p.GenderTables["N"]) != 6 {
			t.Errorf("unexpected adjective paradigm for %q: %+v", w, p)
		}
	}

	// Pronouns
	if p, err := eng.ParadigmForWord("ille"); err != nil || p.Kind != "pronoun" {
		t.Errorf("ParadigmForWord(ille) = (%q, %v)", p.Kind, err)
	}

	// Regular verb (1st conj), 3rd conj, deponent verb, irregular sum
	for _, w := range []string{"sanctificetur", "dimitte", "loquitur", "sum"} {
		p, err := eng.ParadigmForWord(w)
		if err != nil {
			t.Errorf("ParadigmForWord(%q) error: %v", w, err)
			continue
		}
		if p.Kind != "verb" || len(p.VerbTables) < 4 {
			t.Errorf("ParadigmForWord(%q): kind=%q tables=%d", w, p.Kind, len(p.VerbTables))
			continue
		}
		if p.DefaultTense != "PRES" || p.DefaultMood != "IND" {
			t.Errorf("ParadigmForWord(%q): expected default PRES IND, got %s %s", w, p.DefaultTense, p.DefaultMood)
		}
	}

	// Indeclinable word & unknown word errors
	if _, err := eng.ParadigmForWord("et"); err == nil {
		t.Errorf("expected error for indeclinable conjunction 'et'")
	}
	if _, err := eng.ParadigmForWord("xyzzyplugh"); err == nil {
		t.Errorf("expected error for unknown word")
	}
	if _, err := eng.ParadigmForEntry(-1); err == nil {
		t.Errorf("expected error for invalid entry ID")
	}
}

func TestDescribeAndShortGlossHelpers(t *testing.T) {
	if got := FrequencyLabel("A"); got != "Very common" {
		t.Errorf("FrequencyLabel(A) = %q", got)
	}
	if got := FrequencyLabel("Z"); got != "" {
		t.Errorf("FrequencyLabel(Z) = %q", got)
	}

	// ExplainVerbForm coverage across all moods, voices, and tenses
	for _, mood := range []string{"IND", "SUB", "IMP", "INF", "OTHER"} {
		for _, voice := range []string{"ACTIVE", "PASSIVE"} {
			for _, tense := range []string{"PRES", "IMPF", "FUT", "PERF", "PLUP", "FUTP", "X"} {
				s := ExplainVerbForm(tense, mood, voice, false)
				if s == "" {
					t.Errorf("empty ExplainVerbForm(%s,%s,%s)", tense, mood, voice)
				}
			}
		}
	}
	if !strings.Contains(ExplainVerbForm("PRES", "IND", "PASSIVE", true), "Deponent") {
		t.Errorf("expected Deponent note")
	}

	// ShortGloss cleaning
	if got := ShortGloss("[idiom => foo] large/great/big (size), vast; huge;"); got != "large" {
		t.Errorf("ShortGloss = %q", got)
	}
	if got := ShortGloss(""); got != "" {
		t.Errorf("ShortGloss empty = %q", got)
	}

	// FormatLemma edge cases (deponent, 2nd conj, 4th conj, 3rd adj variants)
	if got := FormatLemma(DictEntry{POS: "V", Which: 2, Variant: 1, Stems: [4]string{"mon", "mon", "monu", "monit"}}); got != "moneo, monere, monui, monitus" {
		t.Errorf("FormatLemma 2nd conj = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "V", Which: 3, Variant: 4, Stems: [4]string{"aud", "aud", "audiv", "audit"}}); got != "audio, audire, audivi, auditus" {
		t.Errorf("FormatLemma 4th conj = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "V", Which: 1, Variant: 1, Kind: "DEP", Stems: [4]string{"oper", "oper", "zzz", "operat"}}); got != "operor, operari, operatus sum" {
		t.Errorf("FormatLemma 1st dep = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "V", Which: 2, Variant: 1, Kind: "DEP", Stems: [4]string{"ver", "ver", "zzz", "verit"}}); got != "vereor, vereri, veritus sum" {
		t.Errorf("FormatLemma 2nd dep = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "V", Which: 3, Variant: 4, Kind: "DEP", Stems: [4]string{"part", "part", "zzz", "partit"}}); got != "partior, partiri, partitus sum" {
		t.Errorf("FormatLemma 4th dep = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "N", Which: 4, Variant: 2, Gender: "N", Stems: [4]string{"corn", "corn"}}); got != "cornu, cornus (N)" {
		t.Errorf("FormatLemma 4th neut = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "ADJ", Which: 3, Variant: 3, Stems: [4]string{"acer", "acr"}}); got != "acer, acris, acre" {
		t.Errorf("FormatLemma 3rd adj v3 = %q", got)
	}
}

func TestTranslateParagraphAndSamples(t *testing.T) {
	eng := getTestEngine(t)

	samples := SampleTexts()
	if len(samples) < 4 {
		t.Fatalf("expected at least 4 built-in samples, got %d", len(samples))
	}

	for _, s := range samples {
		tr := eng.TranslateParagraph(s.Text)
		if tr.WordCount == 0 || tr.Matched == 0 {
			t.Errorf("sample %q produced 0 matches", s.ID)
		}
		ratio := float64(tr.Matched) / float64(tr.WordCount)
		if ratio < 0.80 {
			t.Errorf("sample %q match ratio too low: %d/%d (%.1f%%)", s.ID, tr.Matched, tr.WordCount, ratio*100)
		}
		if strings.TrimSpace(tr.Approximate) == "" {
			t.Errorf("sample %q produced empty approximate translation", s.ID)
		}
	}

	// Verify unknown word preservation & punctuation preservation
	tr := eng.TranslateParagraph("Pater noster, xyzzyplugh!")
	if tr.WordCount != 3 || tr.Matched != 2 {
		t.Errorf("unexpected counts: %d/%d", tr.Matched, tr.WordCount)
	}
	if !strings.Contains(tr.Approximate, "xyzzyplugh!") {
		t.Errorf("expected unknown word + punctuation preserved, got %q", tr.Approximate)
	}

	// Verify contextualGloss framing across grammatical roles & enclitics
	if got := contextualGloss(ParseMatch{POS: "N", Grammar: "Noun · Genitive", ShortGloss: "God"}); got != "of God" {
		t.Errorf("genitive gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "N", Grammar: "Noun · Dative", ShortGloss: "us"}); got != "to us" {
		t.Errorf("dative gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "N", Grammar: "Noun · Ablative", ShortGloss: "heaven"}); got != "by/in heaven" {
		t.Errorf("ablative gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "V", Grammar: "Verb · Subjunctive", ShortGloss: "pray"}); got != "may pray" {
		t.Errorf("active subjunctive gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "V", Grammar: "Verb · Infinitive", ShortGloss: "praise"}); got != "to praise" {
		t.Errorf("infinitive gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "V", Grammar: "Verb", ShortGloss: "said", Enclitic: "que"}); got != "and said" {
		t.Errorf("enclitic que gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "N", Grammar: "Noun", ShortGloss: "good", Enclitic: "ue"}); got != "or good" {
		t.Errorf("enclitic ue gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "PRON", Grammar: "Pronoun", ShortGloss: "you", Enclitic: "cum"}); got != "with you" {
		t.Errorf("enclitic cum gloss = %q", got)
	}
	if got := contextualGloss(ParseMatch{POS: "N", Lemma: "deus"}); got != "deus" {
		t.Errorf("empty ShortGloss fallback = %q", got)
	}
	if isCapitalized("") {
		t.Errorf("empty string should not be capitalized")
	}
	if got := capitalizeFirst(""); got != "" {
		t.Errorf("capitalizeFirst empty = %q", got)
	}
}

func TestParserDefensiveEdgeCases(t *testing.T) {
	// Malformed or short lines in parseDictLine / parseInflectLine / parseTailStemEnding
	if _, ok := parseDictLine("short", 0); ok {
		t.Errorf("short dict line should be rejected")
	}
	if _, ok := parseDictLine(strings.Repeat(" ", 120), 0); ok {
		t.Errorf("blank POS dict line should be rejected")
	}
	for _, bad := range []string{
		"SHORT",
		"N 1 1",
		"ADJ 1 1",
		"NUM 1 1",
		"V 1 1",
		"VPAR 1 1",
		"ADV",
		"PREP",
		"UNKNOWN 1 1 X",
		"CONJ bad 0",
		"CONJ 1 3", // missing ending when endLen > 0
	} {
		if _, ok := parseInflectLine(bad); ok {
			t.Errorf("expected parseInflectLine(%q) to fail", bad)
		}
	}

	// Synthetic minimal FS exercising comments, short lines, UNIQUES N/V, and non-core addons
	minFS := fstest.MapFS{
		"DICTLINE.GEN": &fstest.MapFile{Data: []byte(
			"short line\n" +
				"et                                                                          CONJ                    X X X A O and;\n",
		)},
		"INFLECTS.LAT": &fstest.MapFile{Data: []byte(
			"-- comment\n" +
				"CONJ 1 0 X A\n" +
				"BADLINE\n",
		)},
		"UNIQUES.LAT": &fstest.MapFile{Data: []byte(
			"-- comment\n" +
				"domus\n" +
				"N 4 1 NOM S F X X X A O\n" +
				"house; home;\n",
		)},
		"ADDONS.LAT": &fstest.MapFile{Data: []byte(
			"-- comment\n" +
				"IGNORED\n" +
				"TACKON que\n" +
				"TACKON rule\n" +
				"and\n",
		)},
	}
	mini, err := LoadFS(minFS)
	if err != nil {
		t.Fatalf("LoadFS minimal failed: %v", err)
	}
	if res := mini.Analyze("domus"); !res.Found || res.Matches[0].POS != "N" {
		t.Errorf("expected unique noun domus, got %+v", res)
	}
	if _, err := mini.ParadigmForEntry(0); err == nil {
		t.Errorf("expected error for indeclinable CONJ entry")
	}

	// Additional helper edge cases
	if got := ShortGloss("only [unclosed bracket"); got != "only" {
		t.Errorf("ShortGloss unclosed bracket = %q", got)
	}
	if got := ShortGloss(";;;"); got != "" {
		t.Errorf("ShortGloss semicolons = %q", got)
	}
	if !genderCompatible("C", "M") || genderCompatible("M", "F") {
		t.Errorf("genderCompatible unexpected result")
	}
	if aux := perfectPassiveAux("FUTP", "SUB"); aux != nil {
		t.Errorf("expected nil aux for FUTP SUB, got %v", aux)
	}
	if aux := perfectPassiveAux("PRES", "IND"); aux != nil {
		t.Errorf("expected nil aux for PRES IND, got %v", aux)
	}
	if got := FormatLemma(DictEntry{POS: "N", Which: 2, Variant: 3, Gender: "M", Stems: [4]string{"puer", "puer"}}); got != "puer, pueri (M)" {
		t.Errorf("FormatLemma 2nd v3 = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "N", Which: 9, Stems: [4]string{"alpha"}}); got != "alpha" {
		t.Errorf("FormatLemma default noun = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "ADJ", Which: 1, Variant: 2, Stems: [4]string{"pulcher", "pulchr"}}); got != "pulcher, pulchra, pulchrum" {
		t.Errorf("FormatLemma adj 1 v2 = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "ADJ", Which: 3, Variant: 1, Stems: [4]string{"felix", "felic"}}); got != "felix, felicis" {
		t.Errorf("FormatLemma adj 3 v1 = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "ADJ", Which: 9, Stems: [4]string{"tot"}}); got != "tot" {
		t.Errorf("FormatLemma adj default = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "V", Which: 9, Stems: [4]string{"inquam", "inquit"}}); got != "inquam, inquit" {
		t.Errorf("FormatLemma verb default = %q", got)
	}
	if got := FormatLemma(DictEntry{POS: "CONJ"}); got != "" {
		t.Errorf("FormatLemma empty stems = %q", got)
	}
	if got := buildUsageExplanation(DictEntry{POS: "VPAR"}, Inflection{POS: "VPAR"}); !strings.Contains(got, "participle") {
		t.Errorf("VPAR explanation = %q", got)
	}
}
