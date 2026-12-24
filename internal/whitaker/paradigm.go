package whitaker

import (
	"errors"
	"fmt"
	"strings"
)

var caseOrder = []string{"NOM", "GEN", "DAT", "ACC", "ABL", "VOC"}
var tenseOrder = []string{"PRES", "IMPF", "FUT", "PERF", "PLUP", "FUTP"}
var moodOrder = []string{"IND", "SUB", "IMP"}
var voiceOrder = []string{"ACTIVE", "PASSIVE"}

// CanBuildParadigm reports whether full declension/conjugation generation is supported for entry.
func CanBuildParadigm(e DictEntry) bool {
	switch e.POS {
	case "N":
		return e.Which >= 1 && e.Which <= 5
	case "ADJ":
		return (e.Which >= 1 && e.Which <= 3) || (e.Which == 0 && (e.Comparison == "COMP" || e.Comparison == "SUPER"))
	case "V":
		return (e.Which >= 1 && e.Which <= 3) || (e.Which == 5 && e.Variant == 1) || (e.Which == 6 && e.Variant == 1)
	case "PRON":
		return e.Which >= 1 && e.Which <= 6
	default:
		return false
	}
}

// ParadigmForWord analyzes a Latin word and returns the full declension or conjugation of its top inflectable match.
func (e *Engine) ParadigmForWord(word string) (Paradigm, error) {
	analysis := e.Analyze(word)
	if !analysis.Found {
		return Paradigm{}, fmt.Errorf("word %q not found in Whitaker's dictionary", word)
	}
	for _, m := range analysis.Matches {
		if m.EntryID >= 0 && m.CanInflect {
			return e.ParadigmForEntry(m.EntryID)
		}
	}
	return Paradigm{}, fmt.Errorf("word %q (%s) is indeclinable", word, analysis.Matches[0].POS)
}

// ParadigmForEntry generates the complete declension or conjugation for a DICTLINE.GEN entry ID.
func (e *Engine) ParadigmForEntry(entryID int) (Paradigm, error) {
	entry, ok := e.EntryByID(entryID)
	if !ok {
		return Paradigm{}, errors.New("dictionary entry not found")
	}
	if !CanBuildParadigm(entry) {
		return Paradigm{}, fmt.Errorf("entry %q (%s) is indeclinable", FormatLemma(entry), entry.POS)
	}

	switch entry.POS {
	case "N":
		return e.buildNounParadigm(entry), nil
	case "ADJ":
		return e.buildAdjParadigm(entry), nil
	case "PRON":
		return e.buildPronounParadigm(entry), nil
	case "V":
		return e.buildVerbParadigm(entry), nil
	default:
		return Paradigm{}, errors.New("unsupported part of speech")
	}
}

func (e *Engine) bestNominalForm(entry DictEntry, pos, gramCase, number, gender, comp string) string {
	var best string
	bestScore := -1
	for _, inf := range e.inflectByPOS[pos] {
		if inf.Case != gramCase || inf.Number != number {
			continue
		}
		if inf.Which != 0 && inf.Which != entry.Which {
			continue
		}
		if inf.Variant != 0 && inf.Variant != entry.Variant {
			continue
		}
		if pos == "ADJ" && comp != "" && inf.Comparison != comp {
			if !(comp == "POS" && inf.Comparison == "") {
				continue
			}
		}
		if !genderCompatible(gender, inf.Gender) {
			continue
		}
		if inf.StemKey < 1 || inf.StemKey > 4 {
			continue
		}
		stem := entry.Stems[inf.StemKey-1]
		isSumEmptyStem := entry.POS == "V" && entry.Which == 5 && entry.Variant == 1 && entry.Stems[0] == "s" && inf.StemKey == 2
		if !isSumEmptyStem && (stem == "" || stem == "zzz" || stem == "-") {
			continue
		}
		score := freqWeight(inf.Freq)
		if inf.Variant == entry.Variant && inf.Variant != 0 {
			score += 30
		}
		if inf.Gender == gender {
			score += 20
		}
		if inf.Age == "X" {
			score += 10
		}
		if score > bestScore {
			bestScore = score
			best = stem + inf.Ending
		}
	}
	return best
}

func (e *Engine) buildNounParadigm(entry DictEntry) Paradigm {
	gender := entry.Gender
	if gender == "" || gender == "X" {
		gender = "M"
	}
	rows := make([]CaseRow, 0, len(caseOrder))
	for _, c := range caseOrder {
		meta := caseNames[c]
		sg := e.bestNominalForm(entry, "N", c, "S", gender, "")
		pl := e.bestNominalForm(entry, "N", c, "P", gender, "")
		if sg == "" && c == "VOC" {
			sg = e.bestNominalForm(entry, "N", "NOM", "S", gender, "")
		}
		if pl == "" && c == "VOC" {
			pl = e.bestNominalForm(entry, "N", "NOM", "P", gender, "")
		}
		rows = append(rows, CaseRow{
			Case:     c,
			Label:    meta.label,
			RoleHint: meta.role,
			Singular: fallbackDash(sg),
			Plural:   fallbackDash(pl),
		})
	}
	ord := ordinalLabels[entry.Which]
	gName := genderNames[gender]
	return Paradigm{
		EntryID:  entry.ID,
		Kind:     "noun",
		Lemma:    FormatLemma(entry),
		Title:    fmt.Sprintf("%s Declension %s Noun", ord, gName),
		Meaning:  entry.Meaning,
		NounRows: rows,
	}
}

func (e *Engine) buildAdjParadigm(entry DictEntry) Paradigm {
	comp := "POS"
	if entry.Which == 0 && (entry.Comparison == "COMP" || entry.Comparison == "SUPER") {
		comp = entry.Comparison
	}
	genders := map[string][]CaseRow{}
	for _, g := range []string{"M", "F", "N"} {
		rows := make([]CaseRow, 0, len(caseOrder))
		for _, c := range caseOrder {
			meta := caseNames[c]
			sg := e.bestNominalForm(entry, "ADJ", c, "S", g, comp)
			pl := e.bestNominalForm(entry, "ADJ", c, "P", g, comp)
			if sg == "" && c == "VOC" {
				sg = e.bestNominalForm(entry, "ADJ", "NOM", "S", g, comp)
			}
			if pl == "" && c == "VOC" {
				pl = e.bestNominalForm(entry, "ADJ", "NOM", "P", g, comp)
			}
			rows = append(rows, CaseRow{
				Case:     c,
				Label:    meta.label,
				RoleHint: meta.role,
				Singular: fallbackDash(sg),
				Plural:   fallbackDash(pl),
			})
		}
		genders[g] = rows
	}
	title := "1st/2nd Declension Adjective"
	if entry.Which == 3 {
		title = "3rd Declension Adjective"
	} else if comp == "COMP" {
		title = "Comparative Adjective"
	} else if comp == "SUPER" {
		title = "Superlative Adjective"
	}
	return Paradigm{
		EntryID:      entry.ID,
		Kind:         "adjective",
		Lemma:        FormatLemma(entry),
		Title:        title,
		Meaning:      entry.Meaning,
		GenderTables: genders,
	}
}

func (e *Engine) buildPronounParadigm(entry DictEntry) Paradigm {
	genders := map[string][]CaseRow{}
	for _, g := range []string{"M", "F", "N"} {
		rows := make([]CaseRow, 0, len(caseOrder))
		for _, c := range caseOrder {
			meta := caseNames[c]
			sg := e.bestNominalForm(entry, "PRON", c, "S", g, "")
			pl := e.bestNominalForm(entry, "PRON", c, "P", g, "")
			rows = append(rows, CaseRow{
				Case:     c,
				Label:    meta.label,
				RoleHint: meta.role,
				Singular: fallbackDash(sg),
				Plural:   fallbackDash(pl),
			})
		}
		genders[g] = rows
	}
	return Paradigm{
		EntryID:      entry.ID,
		Kind:         "pronoun",
		Lemma:        FormatLemma(entry),
		Title:        "Pronoun Declension",
		Meaning:      entry.Meaning,
		GenderTables: genders,
	}
}

func (e *Engine) bestVerbForm(entry DictEntry, tense, voice, mood string, person int, number string) string {
	var best string
	bestScore := -1
	for _, inf := range e.inflectByPOS["V"] {
		if inf.Tense != tense || inf.Voice != voice || inf.Mood != mood || inf.Person != person || inf.Number != number {
			continue
		}
		if inf.Which != 0 && inf.Which != entry.Which {
			continue
		}
		if inf.Variant != 0 && inf.Variant != entry.Variant {
			continue
		}
		if inf.StemKey < 1 || inf.StemKey > 4 {
			continue
		}
		stem := entry.Stems[inf.StemKey-1]
		isSumEmptyStem := entry.POS == "V" && entry.Which == 5 && entry.Variant == 1 && entry.Stems[0] == "s" && inf.StemKey == 2
		if !isSumEmptyStem && (stem == "" || stem == "zzz" || stem == "-") {
			continue
		}
		score := freqWeight(inf.Freq)
		if inf.Variant == entry.Variant && inf.Variant != 0 {
			score += 30
		}
		if inf.Age == "X" {
			score += 10
		}
		if score > bestScore {
			bestScore = score
			best = stem + inf.Ending
		}
	}
	return best
}

func (e *Engine) buildVerbParadigm(entry DictEntry) Paradigm {
	isDep := entry.Kind == "DEP"
	isSum := entry.Which == 5 && entry.Variant == 1 && entry.Stems[0] == "s"

	voices := voiceOrder
	defaultVoice := "ACTIVE"
	if isDep {
		voices = []string{"PASSIVE"}
		defaultVoice = "PASSIVE"
	} else if isSum {
		voices = []string{"ACTIVE"}
	}

	var tables []VerbTable
	for _, mood := range moodOrder {
		for _, voice := range voices {
			tenses := tenseOrder
			if mood == "IMP" {
				tenses = []string{"PRES"}
			} else if mood == "SUB" {
				tenses = []string{"PRES", "IMPF", "PERF", "PLUP"}
			}
			for _, tense := range tenses {
				rows := e.buildVerbRows(entry, tense, voice, mood)
				if len(rows) == 0 {
					continue
				}
				vLabel := voiceNames[voice]
				if isDep {
					vLabel = "Deponent (active sense)"
				}
				tables = append(tables, VerbTable{
					Tense:       tense,
					TenseLabel:  tenseNames[tense],
					Mood:        mood,
					MoodLabel:   moodNames[mood].label,
					Voice:       voice,
					VoiceLabel:  vLabel,
					Explanation: ExplainVerbForm(tense, mood, voice, isDep),
					Rows:        rows,
				})
			}
		}
	}

	title := "Irregular Verb"
	if !isSum {
		ord := ordinalLabels[entry.Which]
		if entry.Which == 3 && entry.Variant == 4 {
			ord = "4th"
		}
		if isDep {
			title = fmt.Sprintf("%s Conjugation Deponent Verb", ord)
		} else {
			title = fmt.Sprintf("%s Conjugation Verb", ord)
		}
	}

	return Paradigm{
		EntryID:      entry.ID,
		Kind:         "verb",
		Lemma:        FormatLemma(entry),
		Title:        title,
		Meaning:      entry.Meaning,
		IsDeponent:   isDep,
		VerbTables:   tables,
		DefaultTense: "PRES",
		DefaultMood:  "IND",
		DefaultVoice: defaultVoice,
	}
}

func (e *Engine) buildVerbRows(entry DictEntry, tense, voice, mood string) []PersonRow {
	if mood == "IMP" {
		f2s := e.bestVerbForm(entry, tense, voice, mood, 2, "S")
		f2p := e.bestVerbForm(entry, tense, voice, mood, 2, "P")
		if f2s == "" && f2p == "" {
			return nil
		}
		return []PersonRow{
			{Person: "2nd sg.", Pronoun: "you", Form: fallbackDash(f2s)},
			{Person: "2nd pl.", Pronoun: "you all", Form: fallbackDash(f2p)},
		}
	}

	// Compound Perfect Passive system (4th stem + auxiliary sum/eram/ero/sim/essem)
	if voice == "PASSIVE" && (tense == "PERF" || tense == "PLUP" || tense == "FUTP") {
		s4 := entry.Stems[3]
		if s4 == "" || s4 == "zzz" || s4 == "-" {
			return nil
		}
		aux := perfectPassiveAux(tense, mood)
		if len(aux) != 6 {
			return nil
		}
		specs := personSpecs()
		rows := make([]PersonRow, 6)
		for i, sp := range specs {
			ppl := s4 + "us"
			if i >= 3 {
				ppl = s4 + "i"
			}
			rows[i] = PersonRow{
				Person:  sp.label,
				Pronoun: sp.pronoun,
				Form:    ppl + " " + aux[i],
			}
		}
		return rows
	}

	specs := personSpecs()
	rows := make([]PersonRow, 0, 6)
	foundAny := false
	for _, sp := range specs {
		form := e.bestVerbForm(entry, tense, voice, mood, sp.person, sp.number)
		if form != "" {
			foundAny = true
		}
		rows = append(rows, PersonRow{
			Person:  sp.label,
			Pronoun: sp.pronoun,
			Form:    fallbackDash(form),
		})
	}
	if !foundAny {
		return nil
	}
	return rows
}

type personSpec struct {
	person  int
	number  string
	label   string
	pronoun string
}

func personSpecs() []personSpec {
	return []personSpec{
		{1, "S", "1st sg.", "I"},
		{2, "S", "2nd sg.", "you"},
		{3, "S", "3rd sg.", "he / she / it"},
		{1, "P", "1st pl.", "we"},
		{2, "P", "2nd pl.", "you all"},
		{3, "P", "3rd pl.", "they"},
	}
}

func perfectPassiveAux(tense, mood string) []string {
	if mood == "SUB" {
		switch tense {
		case "PERF":
			return []string{"sim", "sis", "sit", "simus", "sitis", "sint"}
		case "PLUP":
			return []string{"essem", "esses", "esset", "essemus", "essetis", "essent"}
		}
		return nil
	}
	switch tense {
	case "PERF":
		return []string{"sum", "es", "est", "sumus", "estis", "sunt"}
	case "PLUP":
		return []string{"eram", "eras", "erat", "eramus", "eratis", "erant"}
	case "FUTP":
		return []string{"ero", "eris", "erit", "erimus", "eritis", "erunt"}
	}
	return nil
}

func fallbackDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}
