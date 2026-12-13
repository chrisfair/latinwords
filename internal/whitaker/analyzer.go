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

	// 1. Direct lookup in UNIQUES.LAT
	if uniqs, ok := e.uniques[norm]; ok {
		for _, u := range uniqs {
			gram, expl, raw := DescribeUnique(u)
			matches = append(matches, ParseMatch{
				EntryID:     -1,
				Lemma:       u.Word,
				POS:         u.POS,
				Grammar:     gram,
				Explanation: expl,
				RawWhitaker: raw,
				Meaning:     u.Meaning,
				ShortGloss:  ShortGloss(u.Meaning),
				Frequency:   FrequencyLabel(u.Freq),
				CanInflect:  false,
				Score:       scoreEntry(u.Freq, "X", u.POS, true, false, false),
			})
		}
	}

	// 2. Direct stem + ending lookup against INFLECTS.LAT and DICTLINE.GEN
	matches = append(matches, e.matchStemEnding(norm, "", "")...)

	// 3. Enclitic / tackon stripping (e.g. -que "and", -ne question, -ve "or", -cum "with")
	if len(norm) >= 4 {
		for _, tk := range e.tackons {
			if len(tk.Text) == 0 || !strings.HasSuffix(norm, tk.Text) {
				continue
			}
			base := norm[:len(norm)-len(tk.Text)]
			if len(base) < 2 {
				continue
			}
			// Prioritize core enclitics (-que, -ne, -ve, -cum) to avoid noisy false splits
			if !isCoreTackon(tk.Text) && len(matches) > 0 {
				continue
			}
			sub := e.matchStemEnding(base, tk.Text, "")
			matches = append(matches, sub...)
		}
	}

	// 4. Prefix fallback (only if no direct matches found)
	if len(matches) == 0 && len(norm) >= 5 {
		for _, px := range e.prefixes {
			if len(px.Text) < 2 || !strings.HasPrefix(norm, px.Text) {
				continue
			}
			base := norm[len(px.Text):]
			if len(base) < 3 {
				continue
			}
			sub := e.matchStemEnding(base, "", px.Text)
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

func isCoreTackon(tk string) bool {
	switch tk {
	case "que", "ne", "ue", "cum":
		return true
	default:
		return false
	}
}

func (e *Engine) matchStemEnding(normWord, enclitic, prefix string) []ParseMatch {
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
			entry := e.entries[ref.entryID]
			for _, inf := range infs {
				if inf.StemKey != ref.stemKey {
					continue
				}
				if !entryMatchesInflection(entry, inf) {
					continue
				}
				gram, expl, raw := DescribeInflection(entry, inf)
				split := ""
				if inf.Ending != "" {
					split = fmt.Sprintf("%s- + -%s", entry.Stems[ref.stemKey-1], inf.Ending)
				}
				meaning := entry.Meaning
				if enclitic != "" {
					meaning = formatEncliticMeaning(enclitic, meaning)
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
					ShortGloss:  ShortGloss(entry.Meaning),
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
	switch enclitic {
	case "que":
		return fmt.Sprintf("and %s (enclitic -que)", meaning)
	case "ue":
		return fmt.Sprintf("or %s (enclitic -ve)", meaning)
	case "ne":
		return fmt.Sprintf("[question] %s (enclitic -ne)", meaning)
	case "cum":
		return fmt.Sprintf("with %s (enclitic -cum)", meaning)
	default:
		return fmt.Sprintf("%s (-%s)", meaning, enclitic)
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
