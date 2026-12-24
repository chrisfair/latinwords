package whitaker

import (
	"fmt"
	"sort"
	"strings"
)

// Analyze parses a single Latin word using Whitaker's UNIQUES, INFLECTS, DICTLINE, and ADDONS.
func (e *Engine) Analyze(word string) WordAnalysis {
	norm := NormalizeLatin(word)
	res := WordAnalysis{
		Input:      strings.TrimSpace(word),
		Normalized: norm,
		Matches:    []ParseMatch{},
	}
	if norm == "" {
		return res
	}

	var matches []ParseMatch

	// 1. Direct lookup (UNIQUES, stem+ending, syncopated perfects, secondary tackons)
	matches = append(matches, e.analyzeCore(norm, "", "")...)

	// 2. Core enclitic stripping (-que "and", -ne question, -ve "or", -cum "with")
	//    recursively runs analyzeCore so combos like estne, suntque, eiusdemque, abieruntque resolve.
	if len(norm) >= 4 {
		for _, tk := range e.tackons {
			if !isCoreTackon(tk.Text) || !strings.HasSuffix(norm, tk.Text) {
				continue
			}
			base := norm[:len(norm)-len(tk.Text)]
			minLen := 2
			if tk.Text == "cum" {
				minLen = 1
			}
			if len(base) < minLen {
				continue
			}
			matches = append(matches, e.analyzeCore(base, tk.Text, "")...)
		}
	}

	// 3. Ecclesiastical orthography fallback (ae <-> e, oe <-> ae) when nothing matched yet.
	if len(matches) == 0 {
		for _, alt := range ecclesOrthographyVariants(norm) {
			sub := e.analyzeCore(alt, "", "")
			for i := range sub {
				sub[i].Score -= 5
			}
			matches = append(matches, sub...)
			if len(matches) == 0 && len(alt) >= 4 {
				for _, tk := range e.tackons {
					if !isCoreTackon(tk.Text) || !strings.HasSuffix(alt, tk.Text) {
						continue
					}
					base := alt[:len(alt)-len(tk.Text)]
					if len(base) < 2 {
						continue
					}
					sub = e.analyzeCore(base, tk.Text, "")
					for i := range sub {
						sub[i].Score -= 5
					}
					matches = append(matches, sub...)
				}
			}
		}
	}

	// 4. Prefix fallback (only if no direct/enclitic/orthography matches found)
	if len(matches) == 0 && len(norm) >= 5 {
		for _, px := range e.prefixes {
			if len(px.Text) < 2 || !strings.HasPrefix(norm, px.Text) {
				continue
			}
			base := norm[len(px.Text):]
			if len(base) < 3 {
				continue
			}
			sub := e.matchStemEnding(base, "", px.Text, 0)
			matches = append(matches, sub...)
			if len(matches) >= 8 {
				break
			}
		}
	}

	matches = dedupeAndRank(matches)
	if len(matches) > 12 {
		matches = matches[:12]
	}

	res.Matches = matches
	res.Found = len(matches) > 0
	return res
}

func (e *Engine) analyzeCore(norm, enclitic, prefix string) []ParseMatch {
	var out []ParseMatch
	out = append(out, e.matchUniques(norm, enclitic)...)
	out = append(out, e.matchStemEnding(norm, enclitic, prefix, 0)...)

	// Syncopated perfect verb forms (e.g. abiit -> abiuit, audierunt -> audiuerunt, nosti -> nouisti).
	if len(out) == 0 {
		out = append(out, e.matchSyncopated(norm, enclitic, prefix)...)
	}

	// Secondary tackons (-dem, -ce, -modi, -cumque, -cunque, -met, -pte, -cine).
	// Allow len(base) >= 1 for -dem so "idem" (i + dem) resolves cleanly.
	if len(norm) >= 4 {
		for _, tk := range e.tackons {
			if isCoreTackon(tk.Text) || len(tk.Text) == 0 || !strings.HasSuffix(norm, tk.Text) {
				continue
			}
			minBase := 2
			if tk.Text == "dem" || tk.Text == "ce" {
				minBase = 1
			}
			base := norm[:len(norm)-len(tk.Text)]
			if len(base) < minBase {
				continue
			}
			if len(out) > 0 && tk.Text != "dem" && tk.Text != "modi" {
				continue
			}
			effEnc := tk.Text
			if enclitic != "" {
				effEnc = tk.Text + "+" + enclitic
			}
			if tk.Text == "dem" && strings.HasPrefix(tk.Rule, "PRON") {
				var filtered []ParseMatch
				for _, m := range e.matchStemEnding(base, effEnc, prefix, 0) {
					if m.POS == "PRON" {
						filtered = append(filtered, m)
					}
				}
				out = append(out, filtered...)
			} else {
				out = append(out, e.matchStemEnding(base, effEnc, prefix, 0)...)
			}
			// Handle chained tackons like hujuscemodi (huius + -ce + -modi)
			if len(out) == 0 && (tk.Text == "modi" || tk.Text == "dem") {
				for _, tk2 := range e.tackons {
					if isCoreTackon(tk2.Text) || len(tk2.Text) == 0 || !strings.HasSuffix(base, tk2.Text) {
						continue
					}
					b2 := base[:len(base)-len(tk2.Text)]
					if len(b2) < 1 {
						continue
					}
					chain := tk2.Text + "+" + effEnc
					out = append(out, e.matchStemEnding(b2, chain, prefix, 0)...)
				}
			}
		}
	}
	return out
}

func (e *Engine) matchUniques(norm, enclitic string) []ParseMatch {
	uniqs, ok := e.uniques[norm]
	if !ok {
		return nil
	}
	out := make([]ParseMatch, 0, len(uniqs))
	for _, u := range uniqs {
		gram, expl, raw := DescribeUnique(u)
		meaning := u.Meaning
		shortGloss := ShortGloss(u.Meaning)
		split := ""
		if enclitic != "" {
			meaning = formatEncliticMeaning(enclitic, meaning)
			shortGloss = formatEncliticGloss(enclitic, shortGloss)
			split = fmt.Sprintf("%s + -%s", norm, displayEnclitic(enclitic))
		}
		out = append(out, ParseMatch{
			EntryID:     -1,
			Lemma:       u.Word,
			StemSplit:   split,
			POS:         u.POS,
			Grammar:     gram,
			Explanation: expl,
			RawWhitaker: raw,
			Meaning:     meaning,
			ShortGloss:  shortGloss,
			Enclitic:    enclitic,
			Frequency:   FrequencyLabel(u.Freq),
			CanInflect:  false,
			Score:       scoreEntry(u.Freq, "X", u.POS, true, enclitic != "", false),
		})
	}
	return out
}

func (e *Engine) matchSyncopated(norm, enclitic, prefix string) []ParseMatch {
	rules := []struct {
		from   string
		to     string
		minIdx int
	}{
		{"istis", "iuistis", 1},
		{"isti", "iuisti", 1},
		{"issent", "iuissent", 1},
		{"issetis", "iuissetis", 1},
		{"issemus", "iuissemus", 1},
		{"isset", "iuisset", 1},
		{"isses", "iuisses", 1},
		{"issem", "iuissem", 1},
		{"isse", "iuisse", 1},
		{"ierunt", "iuerunt", 0},
		{"ierant", "iuerant", 0},
		{"ierat", "iuerat", 0},
		{"ierint", "iuerint", 0},
		{"ierit", "iuerit", 0},
		{"ieris", "iueris", 0},
		{"ierim", "iuerim", 0},
		{"iero", "iuero", 0},
		{"iit", "iuit", 0},
		{"ii", "iui", 0},
		{"astis", "auistis", 1},
		{"asti", "auisti", 1},
		{"assent", "auissent", 1},
		{"asset", "auisset", 1},
		{"asse", "auisse", 1},
		{"arunt", "auerunt", 1},
		{"arant", "auerant", 1},
		{"arat", "auerat", 1},
		{"arint", "auerint", 1},
		{"arit", "auerit", 1},
		{"estis", "euistis", 1},
		{"esti", "euisti", 1},
		{"essent", "euissent", 1},
		{"esset", "euisset", 1},
		{"esse", "euisse", 1},
		{"erunt", "euerunt", 1},
		{"erant", "euerant", 1},
		{"erat", "euerat", 1},
		{"ostis", "ouistis", 1},
		{"osti", "ouisti", 1},
		{"ossent", "ouissent", 1},
		{"osset", "ouisset", 1},
		{"osse", "ouisse", 1},
		{"orunt", "ouerunt", 1},
		{"orant", "ouerant", 1},
		{"orat", "ouerat", 1},
	}
	var out []ParseMatch
	seen := map[string]bool{}
	for _, r := range rules {
		idx := strings.LastIndex(norm, r.from)
		if idx < r.minIdx {
			continue
		}
		// Only expand suffix/tail forms so unrelated interior substrings don't fire.
		if idx+len(r.from) != len(norm) && !strings.HasPrefix(r.from, "i") {
			continue
		}
		cand := norm[:idx] + r.to + norm[idx+len(r.from):]
		if seen[cand] {
			continue
		}
		seen[cand] = true
		// Restrict syncope matches to stemKey 3 (perfect active stem) to avoid false noun/present hits.
		out = append(out, e.matchStemEnding(cand, enclitic, prefix, 3)...)
	}
	return out
}

func ecclesOrthographyVariants(norm string) []string {
	var out []string
	seen := map[string]bool{norm: true}
	add := func(v string) {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	if strings.Contains(norm, "ae") {
		add(strings.ReplaceAll(norm, "ae", "e"))
	}
	if strings.Contains(norm, "oe") {
		add(strings.ReplaceAll(norm, "oe", "ae"))
		add(strings.ReplaceAll(norm, "oe", "e"))
	}
	if strings.Contains(norm, "e") {
		// Common ecclesiastical spelling e -> ae (e.g. prefatio -> praefatio, celesti -> caelesti)
		if strings.HasPrefix(norm, "pre") {
			add("prae" + norm[3:])
		}
		add(strings.Replace(norm, "e", "ae", 1))
	}
	return out
}

func displayEnclitic(enclitic string) string {
	parts := strings.Split(enclitic, "+")
	for i, p := range parts {
		if p == "ue" {
			parts[i] = "ve"
		}
	}
	return strings.Join(parts, " + -")
}

func formatEncliticGloss(enclitic, gloss string) string {
	if gloss == "" {
		return gloss
	}
	parts := strings.Split(enclitic, "+")
	last := parts[len(parts)-1]
	switch last {
	case "que":
		return "and " + gloss
	case "ue":
		return "or " + gloss
	case "cum":
		return "with " + gloss
	default:
		return gloss
	}
}

func isCoreTackon(tk string) bool {
	switch tk {
	case "que", "ne", "ue", "cum":
		return true
	default:
		return false
	}
}

func (e *Engine) matchStemEnding(normWord, enclitic, prefix string, requiredStemKey int) []ParseMatch {
	var out []ParseMatch
	n := len(normWord)
	// Try every ending split from length 0 up to min(n, 10)
	maxEnd := n
	if maxEnd > 10 {
		maxEnd = 10
	}
	for endLen := 0; endLen <= maxEnd; endLen++ {
		stemPart := normWord[:n-endLen]
		endPart := normWord[n-endLen:]

		infs, ok := e.inflectByEnding[endPart]
		if !ok || len(infs) == 0 {
			continue
		}
		refs, ok := e.stemIndex[stemPart]
		if !ok || len(refs) == 0 {
			continue
		}

		for _, ref := range refs {
			if requiredStemKey != 0 && ref.stemKey != requiredStemKey {
				continue
			}
			entry := e.entries[ref.entryID]
			for _, inf := range infs {
				if inf.StemKey != ref.stemKey {
					continue
				}
				if enclitic == "cum" && entry.POS != "PRON" {
					continue
				}
				if !entryMatchesInflection(entry, inf) {
					continue
				}
				gram, expl, raw := DescribeInflection(entry, inf)
				split := ""
				if inf.Ending != "" {
					st := entry.Stems[ref.stemKey-1]
					if st == "" {
						split = inf.Ending
					} else {
						split = fmt.Sprintf("%s- + -%s", st, inf.Ending)
					}
				}
				meaning := entry.Meaning
				shortGloss := ShortGloss(entry.Meaning)
				if enclitic != "" {
					meaning = formatEncliticMeaning(enclitic, meaning)
					shortGloss = formatEncliticGloss(enclitic, shortGloss)
					disp := displayEnclitic(enclitic)
					if split != "" {
						split = fmt.Sprintf("%s + -%s", split, disp)
					} else {
						split = fmt.Sprintf("%s + -%s", normWord, disp)
					}
				}
				if prefix != "" {
					meaning = fmt.Sprintf("[%s-] %s", prefix, meaning)
				}
				out = append(out, ParseMatch{
					EntryID:     entry.ID,
					Lemma:       FormatLemma(entry),
					StemSplit:   split,
					POS:         inf.POS,
					Grammar:     gram,
					Explanation: expl,
					RawWhitaker: raw,
					Meaning:     meaning,
					ShortGloss:  shortGloss,
					Enclitic:    enclitic,
					Prefix:      prefix,
					Frequency:   FrequencyLabel(entry.Freq),
					CanInflect:  CanBuildParadigm(entry),
					Score:       scoreEntry(entry.Freq, inf.Freq, inf.POS, false, enclitic != "", prefix != ""),
				})
			}
		}
	}
	return out
}

func formatEncliticMeaning(enclitic, meaning string) string {
	parts := strings.Split(enclitic, "+")
	last := parts[len(parts)-1]
	switch last {
	case "que":
		return fmt.Sprintf("and %s (enclitic -%s)", meaning, displayEnclitic(enclitic))
	case "ue":
		return fmt.Sprintf("or %s (enclitic -%s)", meaning, displayEnclitic(enclitic))
	case "ne":
		return fmt.Sprintf("[question] %s (enclitic -%s)", meaning, displayEnclitic(enclitic))
	case "cum":
		return fmt.Sprintf("with %s (enclitic -%s)", meaning, displayEnclitic(enclitic))
	default:
		return fmt.Sprintf("%s (-%s)", meaning, displayEnclitic(enclitic))
	}
}

func entryMatchesInflection(entry DictEntry, inf Inflection) bool {
	// VPAR and SUPINE inflections apply to V dictionary entries
	if inf.POS == "VPAR" || inf.POS == "SUPINE" {
		if entry.POS != "V" {
			return false
		}
	} else if entry.POS != inf.POS {
		return false
	}

	// Which (declension / conjugation): 0 in inflection means wildcard
	if inf.Which != 0 && entry.Which != inf.Which {
		return false
	}
	// Variant: 0 in inflection means wildcard
	if inf.Variant != 0 && entry.Variant != inf.Variant {
		return false
	}

	// Gender compatibility for nouns
	if inf.POS == "N" && entry.Gender != "" && entry.Gender != "X" && inf.Gender != "" && inf.Gender != "X" {
		if !genderCompatible(entry.Gender, inf.Gender) {
			return false
		}
	}

	// Preposition case match
	if inf.POS == "PREP" && entry.PrepCase != "" && inf.Case != "" && entry.PrepCase != inf.Case {
		return false
	}

	// Deponent verbs only take passive endings (in finite V forms) and active/perfect participles
	if entry.POS == "V" && entry.Kind == "DEP" && inf.POS == "V" && inf.Voice == "ACTIVE" {
		return false
	}

	return true
}

func genderCompatible(entryGender, infGender string) bool {
	if entryGender == infGender || infGender == "X" || entryGender == "X" {
		return true
	}
	if infGender == "C" && (entryGender == "M" || entryGender == "F" || entryGender == "C") {
		return true
	}
	if entryGender == "C" && (infGender == "M" || infGender == "F") {
		return true
	}
	return false
}

func freqWeight(f string) int {
	switch f {
	case "A":
		return 60
	case "B":
		return 48
	case "C":
		return 36
	case "D":
		return 24
	case "E":
		return 14
	case "F":
		return 6
	default:
		return 10
	}
}

func scoreEntry(entryFreq, infFreq, pos string, isUnique, hasEnclitic, hasPrefix bool) int {
	score := freqWeight(entryFreq)*2 + freqWeight(infFreq)
	if isUnique {
		score += 25
	}
	if pos == "V" || pos == "N" || pos == "ADJ" || pos == "PRON" || pos == "PREP" || pos == "CONJ" {
		score += 10
	}
	if hasEnclitic {
		score -= 12
	}
	if hasPrefix {
		score -= 30
	}
	return score
}

func dedupeAndRank(matches []ParseMatch) []ParseMatch {
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		if matches[i].EntryID != matches[j].EntryID {
			return matches[i].EntryID < matches[j].EntryID
		}
		return matches[i].Grammar < matches[j].Grammar
	})
	seen := make(map[string]bool, len(matches))
	out := make([]ParseMatch, 0, len(matches))
	for _, m := range matches {
		key := fmt.Sprintf("%d|%s|%s|%s", m.EntryID, m.Grammar, m.Enclitic, m.Prefix)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, m)
	}
	return out
}
