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

	// 4. Prefix fallback (only if no direct/enclitic/orthography matches found),
	//    including prefixed words with a trailing core enclitic (e.g. assumpsitque).
	if len(matches) == 0 && len(norm) >= 5 {
		matches = append(matches, e.matchPrefixed(norm, "")...)
		if len(matches) == 0 && len(norm) >= 6 {
			for _, tk := range e.tackons {
				if !isCoreTackon(tk.Text) || !strings.HasSuffix(norm, tk.Text) {
					continue
				}
				base := norm[:len(norm)-len(tk.Text)]
				if len(base) < 5 {
					continue
				}
				matches = append(matches, e.matchPrefixed(base, tk.Text)...)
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

func (e *Engine) matchPrefixed(norm, enclitic string) []ParseMatch {
	var out []ParseMatch
	for _, px := range e.prefixes {
		if len(px.Text) < 2 || !strings.HasPrefix(norm, px.Text) {
			continue
		}
		base := norm[len(px.Text):]
		if len(base) < 3 {
			continue
		}
		if px.Connect != "" && !strings.HasPrefix(base, px.Connect) {
			continue
		}
		sub := e.matchStemEnding(base, "", px.Text, 0)
		if len(sub) == 0 {
			sub = e.matchSyncopated(base, "", px.Text)
		}
		pxMeaning := describePrefix(px)
		for _, m := range sub {
			if !prefixMatchesPOS(px.Rule, m.POS) {
				continue
			}
			if enclitic == "cum" && m.POS != "PRON" {
				continue
			}
			m.Prefix = px.Text
			m.PrefixMeaning = pxMeaning
			m.Meaning = fmt.Sprintf("[%s] %s", pxMeaning, m.Meaning)
			m.ShortGloss = formatPrefixGloss(px.Text, m.POS, m.ShortGloss)
			if enclitic != "" {
				m.Enclitic = enclitic
				m.EncliticMeaning = describeEnclitic(enclitic)
				m.Meaning = formatEncliticMeaning(enclitic, m.Meaning)
				m.ShortGloss = formatEncliticGloss(enclitic, m.ShortGloss)
				disp := displayEnclitic(enclitic)
				if m.StemSplit != "" {
					m.StemSplit = fmt.Sprintf("%s + -%s", m.StemSplit, disp)
				} else {
					m.StemSplit = fmt.Sprintf("%s- + %s + -%s", px.Text, base, disp)
				}
				m.Score -= 12
			}
			out = append(out, m)
		}
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func prefixMatchesPOS(rule, pos string) bool {
	fields := strings.Fields(rule)
	if len(fields) == 0 {
		return true
	}
	switch fields[0] {
	case "PACK":
		return pos == "PRON"
	case "V":
		return pos == "V" || pos == "VPAR" || pos == "SUPINE"
	case "ADJ":
		return pos == "ADJ" || pos == "ADV"
	case "N":
		return pos == "N"
	default:
		return pos == "N" || pos == "ADJ" || pos == "ADV" || pos == "V" || pos == "VPAR" || pos == "SUPINE"
	}
}

func describePrefix(px Addon) string {
	m := strings.TrimSpace(px.Meaning)
	// Strip parenthetical examples if overly noisy? Keep Whitaker text clean.
	m = strings.TrimRight(m, ";")
	m = strings.TrimPrefix(m, "- ")
	m = strings.TrimSpace(strings.Join(strings.Fields(m), " "))
	if m == "" {
		return px.Text + "-"
	}
	return fmt.Sprintf("%s- = %s", px.Text, m)
}

func formatPrefixGloss(prefix, pos, gloss string) string {
	if gloss == "" {
		return gloss
	}
	low := strings.ToLower(gloss)
	switch prefix {
	case "in", "im", "il", "ir":
		if (pos == "ADJ" || pos == "ADV") && !strings.HasPrefix(low, "not ") && !strings.HasPrefix(low, "un") {
			return "not " + gloss
		}
	case "re":
		if !strings.HasPrefix(low, "re-") && !strings.Contains(low, "again") {
			return gloss + " again"
		}
	case "prae", "pre":
		return "before/fore- " + gloss
	case "ante":
		return "before " + gloss
	case "post":
		return "after " + gloss
	case "contra":
		return "against " + gloss
	case "circum":
		return "around " + gloss
	case "inter":
		return "between " + gloss
	case "trans":
		return "across " + gloss
	case "super":
		return "over " + gloss
	case "sub", "suc", "suf", "sug", "sup":
		return "under " + gloss
	case "ad", "ac", "af", "ag", "al", "ap", "ar", "as", "at":
		return "to/toward " + gloss
	case "ab", "abs":
		return "away from " + gloss
	case "ex", "ef", "e":
		return "out of " + gloss
	case "de":
		return "down/from " + gloss
	case "con", "com", "col", "cor", "co":
		return "together " + gloss
	case "per":
		return "through/thoroughly " + gloss
	case "dis", "di":
		return "apart " + gloss
	case "bene":
		return "well " + gloss
	case "male":
		return "badly " + gloss
	case "omni":
		return "all-" + gloss
	case "semi":
		return "half-" + gloss
	}
	return fmt.Sprintf("[%s-] %s", prefix, gloss)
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
		encMeaning := ""
		if enclitic != "" {
			encMeaning = describeEnclitic(enclitic)
			meaning = formatEncliticMeaning(enclitic, meaning)
			shortGloss = formatEncliticGloss(enclitic, shortGloss)
			split = fmt.Sprintf("%s + -%s", norm, displayEnclitic(enclitic))
		}
		out = append(out, ParseMatch{
			EntryID:         -1,
			Lemma:           u.Word,
			StemSplit:       split,
			POS:             u.POS,
			Grammar:         gram,
			Explanation:     expl,
			RawWhitaker:     raw,
			Meaning:         meaning,
			ShortGloss:      shortGloss,
			Enclitic:        enclitic,
			EncliticMeaning: encMeaning,
			Frequency:       FrequencyLabel(u.Freq),
			CanInflect:      false,
			Score:           scoreEntry(u.Freq, "X", u.POS, true, enclitic != "", false),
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
		{"issent", "iuissent", 0},
		{"issetis", "iuissetis", 0},
		{"issemus", "iuissemus", 0},
		{"isset", "iuisset", 0},
		{"isses", "iuisses", 0},
		{"issem", "iuissem", 0},
		{"isse", "iuisse", 0},
		{"ieramus", "iueramus", 0},
		{"ieratis", "iueratis", 0},
		{"ierunt", "iuerunt", 0},
		{"ierant", "iuerant", 0},
		{"ierat", "iuerat", 0},
		{"ieras", "iueras", 0},
		{"ieram", "iueram", 0},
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
		{"assetis", "auissetis", 1},
		{"assemus", "auissemus", 1},
		{"asset", "auisset", 1},
		{"asses", "auisses", 1},
		{"assem", "auissem", 1},
		{"asse", "auisse", 1},
		{"aramus", "aueramus", 1},
		{"aratis", "aueratis", 1},
		{"arunt", "auerunt", 1},
		{"arant", "auerant", 1},
		{"arat", "auerat", 1},
		{"aras", "aueras", 1},
		{"aram", "aueram", 1},
		{"arint", "auerint", 1},
		{"arit", "auerit", 1},
		{"aris", "aueris", 1},
		{"arim", "auerim", 1},
		{"aro", "auero", 1},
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
	// Attested Vulgate/ecclesiastical consonant and spelling variants
	if strings.Contains(norm, "th") {
		add(strings.ReplaceAll(norm, "th", "t"))
	}
	if strings.Contains(norm, "reper") {
		add(strings.Replace(norm, "reper", "repper", 1))
	}
	if strings.Contains(norm, "tranquil") && !strings.Contains(norm, "tranquill") {
		add(strings.Replace(norm, "tranquil", "tranquill", 1))
	}
	if strings.Contains(norm, "numul") {
		add(strings.Replace(norm, "numul", "nummul", 1))
	}
	if strings.Contains(norm, "agress") {
		add(strings.Replace(norm, "agress", "aggress", 1))
	}
	if strings.Contains(norm, "ll") {
		add(strings.Replace(norm, "ll", "l", 1))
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

func describeOneEnclitic(tk string) string {
	switch tk {
	case "que":
		return "-que = and (translated before the attached word)"
	case "ue":
		return "-ve = or (enclitic alternative)"
	case "ne":
		return "-ne = introduces a yes/no question"
	case "cum":
		return "-cum = with (attached to pronoun)"
	case "dem":
		return "-dem = the same (idem)"
	case "ce":
		return "-ce = emphatic demonstrative (this here)"
	case "modi":
		return "-modi = of this/that kind or sort"
	case "met":
		return "-met = emphatic self / very own"
	case "pte":
		return "-pte = emphatic own"
	case "cumque", "cunque":
		return "-" + tk + " = -ever / -soever"
	case "cine":
		return "-cine = emphatic question (this?)"
	case "nam":
		return "-nam = emphatic question (who/what in the world?)"
	case "dam":
		return "-dam = a certain (indefinite)"
	case "vis":
		return "-vis = -ever / whichever you please"
	case "libet", "lubet":
		return "-" + tk + " = any / whichever you will"
	case "piam":
		return "-piam = some / any (indefinite)"
	case "quam":
		return "-quam = any at all (indefinite)"
	case "est":
		return "-est = is (contraction)"
	case "familias":
		return "-familias = of the family/household (archaic genitive)"
	default:
		return "-" + tk + " = enclitic particle"
	}
}

func describeEnclitic(enclitic string) string {
	if enclitic == "" {
		return ""
	}
	parts := strings.Split(enclitic, "+")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		out = append(out, describeOneEnclitic(p))
	}
	return strings.Join(out, "; ")
}

func formatEncliticGloss(enclitic, gloss string) string {
	if gloss == "" || enclitic == "" {
		return gloss
	}
	parts := strings.Split(enclitic, "+")
	res := gloss
	for _, p := range parts {
		low := strings.ToLower(res)
		switch p {
		case "que":
			if !strings.HasPrefix(low, "and ") {
				res = "and " + res
			}
		case "ue":
			if !strings.HasPrefix(low, "or ") {
				res = "or " + res
			}
		case "cum":
			if !strings.HasPrefix(low, "with ") {
				res = "with " + res
			}
		case "ne":
			if !strings.HasSuffix(res, "?") {
				res = res + "?"
			}
		case "dem":
			if !strings.Contains(low, "same") {
				res = "the same " + res
			}
		case "modi":
			if !strings.Contains(low, "kind") && !strings.Contains(low, "sort") {
				res = "of " + res + " kind"
			}
		case "met", "pte":
			if !strings.Contains(low, "own") && !strings.Contains(low, "self") {
				res = res + " (own/self)"
			}
		case "cumque", "cunque", "vis", "libet", "lubet":
			if !strings.Contains(low, "ever") {
				res = res + "-ever"
			}
		case "cine":
			if !strings.HasSuffix(res, "?") {
				res = res + "?"
			}
		case "nam":
			if !strings.HasSuffix(res, "?") {
				res = res + " then?"
			}
		case "dam":
			if !strings.Contains(low, "certain") {
				res = "a certain " + res
			}
		case "piam", "quam":
			if !strings.HasPrefix(low, "any") && !strings.HasPrefix(low, "some") {
				res = "any " + res
			}
		case "est":
			if !strings.HasSuffix(low, " is") {
				res = res + " is"
			}
		case "familias":
			if !strings.Contains(low, "family") && !strings.Contains(low, "household") {
				res = res + " of the household"
			}
		}
	}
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
					if st == "" && stemPart != "" {
						st = stemPart
					}
					if st == "" {
						split = inf.Ending
					} else {
						split = fmt.Sprintf("%s- + -%s", st, inf.Ending)
					}
				}
				if prefix != "" {
					if split != "" {
						split = fmt.Sprintf("%s- + %s", prefix, split)
					} else {
						split = fmt.Sprintf("%s- + %s", prefix, normWord)
					}
				}
				meaning := entry.Meaning
				shortGloss := ShortGloss(entry.Meaning)
				encMeaning := ""
				if enclitic != "" {
					encMeaning = describeEnclitic(enclitic)
					meaning = formatEncliticMeaning(enclitic, meaning)
					shortGloss = formatEncliticGloss(enclitic, shortGloss)
					disp := displayEnclitic(enclitic)
					if split != "" {
						split = fmt.Sprintf("%s + -%s", split, disp)
					} else {
						split = fmt.Sprintf("%s + -%s", normWord, disp)
					}
				}
				out = append(out, ParseMatch{
					EntryID:         entry.ID,
					Lemma:           FormatLemma(entry),
					StemSplit:       split,
					POS:             inf.POS,
					Grammar:         gram,
					Explanation:     expl,
					RawWhitaker:     raw,
					Meaning:         meaning,
					ShortGloss:      shortGloss,
					Enclitic:        enclitic,
					EncliticMeaning: encMeaning,
					Prefix:          prefix,
					Frequency:       FrequencyLabel(entry.Freq),
					CanInflect:      CanBuildParadigm(entry),
					Score:           scoreEntry(entry.Freq, inf.Freq, inf.POS, false, enclitic != "", prefix != ""),
				})
			}
		}
	}
	return out
}

func formatEncliticMeaning(enclitic, meaning string) string {
	parts := strings.Split(enclitic, "+")
	res := meaning
	for _, p := range parts {
		low := strings.ToLower(res)
		switch p {
		case "que":
			if !strings.HasPrefix(low, "and ") {
				res = "and " + res
			}
		case "ue":
			if !strings.HasPrefix(low, "or ") {
				res = "or " + res
			}
		case "ne":
			if !strings.HasPrefix(low, "[question") {
				res = "[question?] " + res
			}
		case "cum":
			if !strings.HasPrefix(low, "with ") {
				res = "with " + res
			}
		case "dem":
			if !strings.Contains(low, "the same") {
				res = "the same: " + res
			}
		case "modi":
			if !strings.Contains(low, "kind") && !strings.Contains(low, "sort") {
				res = "of this/that kind: " + res
			}
		case "met", "pte":
			if !strings.Contains(low, "emphatic") {
				res = "[emphatic self/own] " + res
			}
		case "cumque", "cunque", "vis", "libet", "lubet":
			if !strings.Contains(low, "-ever") {
				res = "[generalized -ever] " + res
			}
		case "cine":
			if !strings.HasPrefix(low, "[question") {
				res = "[question: this?] " + res
			}
		case "nam":
			if !strings.HasPrefix(low, "[question") {
				res = "[emphatic question?] " + res
			}
		case "dam":
			if !strings.Contains(low, "a certain") {
				res = "a certain " + res
			}
		case "piam", "quam":
			if !strings.Contains(low, "indefinite") {
				res = "[indefinite any/some] " + res
			}
		case "est":
			if !strings.Contains(low, " is") {
				res = res + " is"
			}
		case "familias":
			if !strings.Contains(low, "household") {
				res = res + " of the household"
			}
		}
	}
	return fmt.Sprintf("%s (enclitic: %s)", res, describeEnclitic(enclitic))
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
