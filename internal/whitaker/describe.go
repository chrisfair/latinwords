package whitaker

import (
	"fmt"
	"strings"
)

var posNames = map[string]string{
	"N":      "Noun",
	"V":      "Verb",
	"VPAR":   "Participle",
	"ADJ":    "Adjective",
	"PRON":   "Pronoun",
	"PACK":   "Pronoun",
	"ADV":    "Adverb",
	"PREP":   "Preposition",
	"CONJ":   "Conjunction",
	"INTERJ": "Interjection",
	"NUM":    "Number",
	"SUPINE": "Supine",
}

var caseNames = map[string]struct {
	label string
	role  string
}{
	"NOM": {"Nominative", "subject"},
	"GEN": {"Genitive", `possession ("of ...")`},
	"DAT": {"Dative", `indirect object ("to / for ...")`},
	"ACC": {"Accusative", "direct object"},
	"ABL": {"Ablative", `"by / with / from / in ..."`},
	"VOC": {"Vocative", "direct address"},
	"LOC": {"Locative", `location ("at / in")`},
}

var numberNames = map[string]string{
	"S": "Singular",
	"P": "Plural",
}

var genderNames = map[string]string{
	"M": "Masculine",
	"F": "Feminine",
	"N": "Neuter",
	"C": "Masculine/Feminine",
}

var tenseNames = map[string]string{
	"PRES": "Present",
	"IMPF": "Imperfect",
	"FUT":  "Future",
	"PERF": "Perfect",
	"PLUP": "Pluperfect",
	"FUTP": "Future Perfect",
}

var voiceNames = map[string]string{
	"ACTIVE":  "Active",
	"PASSIVE": "Passive",
	"DEP":     "Deponent (active meaning)",
}

var moodNames = map[string]struct {
	label string
	hint  string
}{
	"IND": {"Indicative", "statement of fact"},
	"SUB": {"Subjunctive", `wish, prayer, or purpose ("may ...")`},
	"IMP": {"Imperative", "command or petition"},
	"INF": {"Infinitive", `"to ..."`},
	"PPL": {"Participle", "verbal adjective"},
}

var comparisonNames = map[string]string{
	"COMP":  `Comparative ("-er / more")`,
	"SUPER": `Superlative ("-est / most")`,
}

var freqNames = map[string]string{
	"A": "Very common",
	"B": "Common",
	"C": "Frequent",
	"D": "Lesser frequency",
	"E": "Uncommon",
	"F": "Very rare",
	"I": "Inscription",
	"M": "Graffiti",
	"N": "Pliny",
}

var ordinalLabels = map[int]string{
	1: "1st",
	2: "2nd",
	3: "3rd",
	4: "4th",
	5: "5th",
}

var personLabels = map[string]string{
	"1 S": `1st Person Singular ("I")`,
	"2 S": `2nd Person Singular ("you")`,
	"3 S": `3rd Person Singular ("he / she / it")`,
	"1 P": `1st Person Plural ("we")`,
	"2 P": `2nd Person Plural ("you all")`,
	"3 P": `3rd Person Plural ("they")`,
}

// FrequencyLabel returns a human-readable frequency label for Whitaker's single-letter code.
func FrequencyLabel(code string) string {
	if s, ok := freqNames[code]; ok {
		return s
	}
	return ""
}

// DescribeInflection produces a plain-English grammar description and usage hint for a parse.
func DescribeInflection(entry DictEntry, inf Inflection) (grammar string, explanation string, raw string) {
	parts := []string{}
	pos := posNames[inf.POS]
	if pos == "" {
		pos = inf.POS
	}

	if ord, ok := ordinalLabels[entry.Which]; ok && entry.Which >= 1 && entry.Which <= 5 {
		switch inf.POS {
		case "N", "ADJ":
			pos = fmt.Sprintf("%s (%s declension)", pos, ord)
		case "V", "VPAR":
			pos = fmt.Sprintf("%s (%s conjugation)", pos, ord)
		}
	}
	parts = append(parts, pos)

	if t, ok := tenseNames[inf.Tense]; ok {
		parts = append(parts, t)
	}
	voiceCode := inf.Voice
	if entry.Kind == "DEP" && (inf.POS == "V" || inf.POS == "VPAR") {
		voiceCode = "DEP"
	}
	if v, ok := voiceNames[voiceCode]; ok {
		parts = append(parts, v)
	}
	if m, ok := moodNames[inf.Mood]; ok && !(inf.POS == "VPAR" && inf.Mood == "PPL") {
		parts = append(parts, m.label)
	}
	if inf.Person >= 1 && inf.Person <= 3 && (inf.Number == "S" || inf.Number == "P") {
		parts = append(parts, personLabels[fmt.Sprintf("%d %s", inf.Person, inf.Number)])
	}
	if c, ok := caseNames[inf.Case]; ok {
		parts = append(parts, fmt.Sprintf("%s (%s)", c.label, c.role))
	}
	if inf.Person == 0 {
		if n, ok := numberNames[inf.Number]; ok {
			parts = append(parts, n)
		}
	}
	genderCode := inf.Gender
	if (genderCode == "" || genderCode == "X" || genderCode == "C") && entry.Gender != "" && entry.Gender != "X" {
		genderCode = entry.Gender
	}
	if g, ok := genderNames[genderCode]; ok {
		parts = append(parts, g)
	}
	if cmp, ok := comparisonNames[inf.Comparison]; ok {
		parts = append(parts, cmp)
	}
	if inf.POS == "PREP" && entry.PrepCase != "" {
		if c, ok := caseNames[entry.PrepCase]; ok {
			parts = append(parts, fmt.Sprintf("takes %s", c.label))
		}
	}

	grammar = strings.Join(parts, " · ")
	explanation = buildUsageExplanation(entry, inf)
	raw = formatRawWhitaker(entry, inf)
	return grammar, explanation, raw
}

// DescribeUnique produces a plain-English grammar description for a UNIQUES.LAT record.
func DescribeUnique(u UniqueEntry) (grammar string, explanation string, raw string) {
	e := DictEntry{POS: u.POS, Which: u.Which, Variant: u.Variant, Gender: u.Gender, Kind: u.Kind, Freq: u.Freq}
	inf := Inflection{
		POS:     u.POS,
		Which:   u.Which,
		Variant: u.Variant,
		Case:    u.Case,
		Number:  u.Number,
		Gender:  u.Gender,
		Tense:   u.Tense,
		Voice:   u.Voice,
		Mood:    u.Mood,
		Person:  u.Person,
	}
	return DescribeInflection(e, inf)
}

func buildUsageExplanation(entry DictEntry, inf Inflection) string {
	switch inf.POS {
	case "V":
		return ExplainVerbForm(inf.Tense, inf.Mood, inf.Voice, entry.Kind == "DEP")
	case "VPAR":
		if c, ok := caseNames[inf.Case]; ok {
			return fmt.Sprintf("Verbal adjective describing a noun in the %s case (%s).", c.label, c.role)
		}
		return "Verbal adjective (participle) combining verb tense/voice with noun case agreement."
	case "N":
		if c, ok := caseNames[inf.Case]; ok {
			return fmt.Sprintf("Functions as %s in the sentence.", c.role)
		}
	case "ADJ":
		if c, ok := caseNames[inf.Case]; ok {
			return fmt.Sprintf("Modifies a noun in the %s case (%s).", c.label, c.role)
		}
	case "PREP":
		if c, ok := caseNames[entry.PrepCase]; ok {
			return fmt.Sprintf("Preposition followed by a noun in the %s case.", c.label)
		}
	}
	return ""
}

// ExplainVerbForm returns a concise plain-English explanation for any Tense + Mood + Voice combination.
func ExplainVerbForm(tense, mood, voice string, isDeponent bool) string {
	t := strings.ToUpper(tense)
	m := strings.ToUpper(mood)
	v := strings.ToUpper(voice)

	voiceNote := "Active voice: the subject performs the action."
	if isDeponent {
		voiceNote = `Deponent verb: uses passive endings, but translates actively ("does ...").`
	} else if v == "PASSIVE" {
		voiceNote = `Passive voice: the subject receives the action ("is / was / will be ...").`
	}

	if m == "IMP" {
		if isDeponent || v != "PASSIVE" {
			return `Imperative mood: direct command or prayer petition ("do ...", e.g. dimitte, "forgive!").`
		}
		return `Passive imperative: command addressed to the receiver ("be ...!").`
	}
	if m == "INF" {
		return `Infinitive: the basic "to ..." verb form. ` + voiceNote
	}
	if m == "SUB" {
		subMap := map[string]string{
			"PRES": `Present Subjunctive: expresses a prayer, wish, exhortation, or purpose ("may ... / let us ...").`,
			"IMPF": `Imperfect Subjunctive: past-time purpose or contrary-to-fact wish ("might / would ...").`,
			"PERF": `Perfect Subjunctive: completed wish or indirect question ("may have ...").`,
			"PLUP": `Pluperfect Subjunctive: past contrary-to-fact or prior subordinate action ("had / would have ...").`,
		}
		if s, ok := subMap[t]; ok {
			return s + " " + voiceNote
		}
		return "Subjunctive mood. " + voiceNote
	}
	indMap := map[string]string{
		"PRES": `Present Indicative: action happening now or an ongoing truth ("does / is doing").`,
		"IMPF": `Imperfect Indicative: ongoing or repeated past action ("was doing / used to do").`,
		"FUT":  `Future Indicative: action that will happen ("will do").`,
		"PERF": `Perfect Indicative: completed past action ("did / has done").`,
		"PLUP": `Pluperfect Indicative: action completed before another past event ("had done").`,
		"FUTP": `Future Perfect Indicative: action that will be completed before a future point ("will have done").`,
	}
	if s, ok := indMap[t]; ok {
		return s + " " + voiceNote
	}
	return voiceNote
}

func formatRawWhitaker(entry DictEntry, inf Inflection) string {
	tokens := []string{inf.POS}
	if entry.Which > 0 {
		tokens = append(tokens, fmt.Sprintf("%d %d", entry.Which, entry.Variant))
	}
	for _, s := range []string{inf.Case, inf.Tense, inf.Voice, inf.Mood} {
		if s != "" && s != "X" {
			tokens = append(tokens, s)
		}
	}
	if inf.Person > 0 {
		tokens = append(tokens, fmt.Sprintf("%d", inf.Person))
	}
	for _, s := range []string{inf.Number, inf.Gender, inf.Comparison} {
		if s != "" && s != "X" {
			tokens = append(tokens, s)
		}
	}
	return strings.Join(tokens, " ")
}

// FormatLemma builds a standard Latin dictionary headword string from a DictEntry's stems.
func FormatLemma(e DictEntry) string {
	s1, s2, s3, s4 := e.Stems[0], e.Stems[1], e.Stems[2], e.Stems[3]
	switch e.POS {
	case "N":
		return formatNounLemma(e)
	case "V":
		return formatVerbLemma(e)
	case "ADJ":
		return formatAdjLemma(e)
	default:
		parts := []string{}
		for _, s := range []string{s1, s2, s3, s4} {
			if s != "" && s != "zzz" && s != "-" && !containsStr(parts, s) {
				parts = append(parts, s)
			}
		}
		if len(parts) == 0 {
			return ""
		}
		return strings.Join(parts, ", ")
	}
}

func containsStr(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

func formatNounLemma(e DictEntry) string {
	s1, s2 := e.Stems[0], e.Stems[1]
	if s2 == "" || s2 == "zzz" {
		s2 = s1
	}
	nom, gen := s1, s2
	switch e.Which {
	case 1:
		if e.Variant == 8 {
			nom, gen = s1+"as", s2+"ae"
		} else if e.Variant == 7 {
			nom, gen = s1+"es", s2+"ae"
		} else if e.Variant == 6 {
			nom, gen = s1+"e", s2+"es"
		} else {
			nom, gen = s1+"a", s2+"ae"
		}
	case 2:
		if e.Variant == 2 || e.Gender == "N" {
			nom, gen = s1+"um", s2+"i"
		} else if e.Variant == 3 {
			nom, gen = s1, s2+"i"
		} else {
			nom, gen = s1+"us", s2+"i"
		}
	case 3:
		nom, gen = s1, s2+"is"
	case 4:
		if e.Variant == 2 || e.Gender == "N" {
			nom, gen = s1+"u", s2+"us"
		} else {
			nom, gen = s1+"us", s2+"us"
		}
	case 5:
		nom, gen = s1+"es", s2+"ei"
	case 9:
		if e.Gender != "" && e.Gender != "X" {
			return fmt.Sprintf("%s (%s, indecl.)", s1, e.Gender)
		}
		return s1 + " (indecl.)"
	default:
		return s1
	}
	if e.Gender != "" && e.Gender != "X" {
		return fmt.Sprintf("%s, %s (%s)", nom, gen, e.Gender)
	}
	return fmt.Sprintf("%s, %s", nom, gen)
}

func formatVerbLemma(e DictEntry) string {
	s1, s2, s3, s4 := e.Stems[0], e.Stems[1], e.Stems[2], e.Stems[3]
	if e.Which == 5 && e.Variant == 1 && s1 == "s" {
		return "sum, esse, fui, futurus"
	}
	isDep := e.Kind == "DEP"
	var p1, p2 string
	switch e.Which {
	case 1:
		if isDep {
			p1, p2 = s1+"or", s2+"ari"
		} else {
			p1, p2 = s1+"o", s2+"are"
		}
	case 2:
		if isDep {
			p1, p2 = s1+"eor", s2+"eri"
		} else {
			p1, p2 = s1+"eo", s2+"ere"
		}
	case 3:
		if e.Variant == 4 {
			if isDep {
				p1, p2 = s1+"ior", s2+"iri"
			} else {
				p1, p2 = s1+"io", s2+"ire"
			}
		} else if isDep {
			p1, p2 = s1+"or", s2+"i"
		} else {
			p1, p2 = s1+"o", s2+"ere"
		}
	case 6:
		if e.Variant == 1 {
			p1, p2 = s1+"o", s2+"re"
		} else {
			p1, p2 = s1, s2
		}
	default:
		p1, p2 = s1, s2
	}
	parts := []string{p1}
	if p2 != "" && p2 != p1 {
		parts = append(parts, p2)
	}
	if !isDep && s3 != "" && s3 != "zzz" && s3 != "-" {
		parts = append(parts, s3+"i")
	}
	if s4 != "" && s4 != "zzz" && s4 != "-" {
		if isDep {
			parts = append(parts, s4+"us sum")
		} else {
			parts = append(parts, s4+"us")
		}
	}
	return strings.Join(parts, ", ")
}

func formatAdjLemma(e DictEntry) string {
	s1, s2 := e.Stems[0], e.Stems[1]
	if s2 == "" || s2 == "zzz" {
		s2 = s1
	}
	switch e.Which {
	case 0:
		if e.Comparison == "COMP" {
			return fmt.Sprintf("%sor, %sus", s1, s1)
		}
		if e.Comparison == "SUPER" {
			return fmt.Sprintf("%smus, %sma, %smum", s1, s1, s1)
		}
	case 1, 2:
		if e.Variant == 2 {
			return fmt.Sprintf("%s, %sa, %sum", s1, s2, s2)
		}
		return fmt.Sprintf("%sus, %sa, %sum", s1, s2, s2)
	case 3:
		switch e.Variant {
		case 1:
			return fmt.Sprintf("%s, %sis", s1, s2)
		case 2:
			return fmt.Sprintf("%sis, %se", s1, s2)
		case 3:
			return fmt.Sprintf("%s, %sis, %se", s1, s2, s2)
		}
	}
	return s1
}

// ShortGloss extracts a concise first English gloss from Whitaker's semicolon-separated definition.
func ShortGloss(meaning string) string {
	m := strings.TrimSpace(meaning)
	if m == "" {
		return ""
	}
	// Strip parenthetical clarifications and bracketed idioms for clean interlinear glossing
	for {
		start := strings.IndexByte(m, '[')
		if start < 0 {
			break
		}
		end := strings.IndexByte(m[start:], ']')
		if end < 0 {
			m = strings.TrimSpace(m[:start])
			break
		}
		m = strings.TrimSpace(m[:start] + " " + m[start+end+1:])
	}
	// Pick first non-empty semicolon clause
	for _, seg := range strings.Split(m, ";") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		// Pick first comma sub-gloss if very long
		if comma := strings.IndexByte(seg, ','); comma > 0 {
			seg = strings.TrimSpace(seg[:comma])
		}
		// Strip trailing parenthetical if any
		if p := strings.IndexByte(seg, '('); p > 0 {
			seg = strings.TrimSpace(seg[:p])
		}
		// Pick first slash alternative if any (e.g. "large/great/big" -> "large")
		if sl := strings.IndexByte(seg, '/'); sl > 0 {
			seg = strings.TrimSpace(seg[:sl])
		}
		if seg != "" {
			return seg
		}
	}
	return strings.TrimRight(m, "; ")
}
