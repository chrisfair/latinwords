package whitaker

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

var englishStopwords = map[string]bool{
	"a": true, "an": true, "the": true, "of": true, "to": true, "in": true,
	"on": true, "at": true, "by": true, "for": true, "or": true, "and": true,
	"be": true, "as": true, "is": true, "it": true, "if": true, "no": true,
	"up": true, "so": true, "do": true, "into": true, "with": true, "from": true,
	"one": true, "who": true, "that": true, "this": true, "his": true, "her": true,
	"its": true, "own": true, "out": true, "off": true, "not": true, "are": true,
	"was": true, "has": true, "had": true, "etc": true, "esp": true, "also": true,
	"very": true, "more": true, "most": true, "some": true, "such": true,
	"something": true, "someone": true, "oneself": true, "person": true,
}

var englishIrregularStems = map[string]string{
	"men": "man", "women": "woman", "children": "child", "feet": "foot",
	"teeth": "tooth", "people": "person", "went": "go", "gone": "go",
	"came": "come", "saw": "see", "seen": "see", "gave": "give", "given": "give",
	"made": "make", "said": "say", "took": "take", "taken": "take",
	"knew": "know", "known": "know", "spoke": "speak", "spoken": "speak",
	"wrote": "write", "written": "write", "was": "be", "were": "be",
	"am": "be", "is": "be", "are": "be", "been": "be", "has": "have",
	"had": "have", "did": "do", "does": "do", "done": "do",
	"better": "good", "best": "good", "worse": "bad", "worst": "bad",
	"hearts": "heart", "souls": "soul", "hands": "hand", "eyes": "eye",
}

type engFuncWord struct {
	latin   string
	omitted bool
	note    string
}

var englishFunctionWords = map[string]engFuncWord{
	"the":     {omitted: true, note: "Latin has no articles"},
	"a":       {omitted: true, note: "Latin has no articles"},
	"an":      {omitted: true, note: "Latin has no articles"},
	"and":     {latin: "et"},
	"or":      {latin: "aut"},
	"but":     {latin: "sed"},
	"not":     {latin: "non"},
	"never":   {latin: "numquam"},
	"always":  {latin: "semper"},
	"now":     {latin: "nunc"},
	"today":   {latin: "hodie"},
	"yes":     {latin: "ita"},
	"in":      {latin: "in"},
	"into":    {latin: "in"},
	"to":      {latin: "ad"},
	"from":    {latin: "ab"},
	"with":    {latin: "cum"},
	"without": {latin: "sine"},
	"through": {latin: "per"},
	"by":      {latin: "per"},
	"of":      {latin: "de", note: "often expressed by Genitive case"},
	"on":      {latin: "in"},
	"upon":    {latin: "super"},
	"under":   {latin: "sub"},
	"before":  {latin: "ante"},
	"after":   {latin: "post"},
	"between": {latin: "inter"},
	"against": {latin: "contra"},
	"if":      {latin: "si"},
	"because": {latin: "quia"},
	"when":    {latin: "cum"},
	"while":   {latin: "dum"},
	"that":    {latin: "quod"},
	"i":       {latin: "ego"},
	"me":      {latin: "me"},
	"my":      {latin: "meus"},
	"mine":    {latin: "meus"},
	"we":      {latin: "nos"},
	"us":      {latin: "nos"},
	"our":     {latin: "noster"},
	"you":     {latin: "tu"},
	"thou":    {latin: "tu"},
	"thee":    {latin: "te"},
	"your":    {latin: "tuus"},
	"thy":     {latin: "tuus"},
	"he":      {latin: "is"},
	"him":     {latin: "eum"},
	"his":     {latin: "eius"},
	"its":     {latin: "eius"},
	"she":     {latin: "ea"},
	"her":     {latin: "eam"},
	"it":      {latin: "id"},
	"they":    {latin: "ii"},
	"them":    {latin: "eos"},
	"their":   {latin: "eorum"},
	"this":    {latin: "hic"},
	"who":     {latin: "qui"},
	"which":   {latin: "quod"},
	"what":    {latin: "quod"},
	"all":     {latin: "omnis"},
	"every":   {latin: "omnis"},
	"nothing": {latin: "nihil"},
	"am":      {latin: "sum"},
	"art":     {latin: "es"},
	"is":      {latin: "est"},
	"are":     {latin: "sunt"},
	"was":     {latin: "erat"},
	"were":    {latin: "erant"},
	"be":      {latin: "esse"},
	"will":    {latin: "erit"},
	"have":    {latin: "habeo"},
	"has":     {latin: "habet"},
	"had":     {latin: "habuit"},
	"do":      {latin: "facit"},
	"does":    {latin: "facit"},
	"did":     {latin: "fecit"},
}

func (e *Engine) buildEnglishIndex() {
	// Track best ref position per (term, entryID) to keep the inverted index compact and deduped.
	best := make(map[string]map[int]int, 32768)

	addRef := func(term string, ref englishRef) {
		if term == "" || len(term) < 2 && term != "i" {
			return
		}
		m, ok := best[term]
		if !ok {
			m = make(map[int]int, 2)
			best[term] = m
		}
		if idx, exists := m[ref.entryID]; exists {
			cur := e.englishIndex[term][idx]
			if refBetter(ref, cur) {
				e.englishIndex[term][idx] = ref
			}
			return
		}
		m[ref.entryID] = len(e.englishIndex[term])
		e.englishIndex[term] = append(e.englishIndex[term], ref)
	}

	for _, entry := range e.entries {
		cleaned := stripAnnotatedNotes(entry.Meaning)
		senses := strings.Split(cleaned, ";")
		for si, rawSense := range senses {
			senseIdx := uint8(si)
			if si > 255 {
				senseIdx = 255
			}
			parts := splitEnglishGlossParts(rawSense)
			for gi, rawGloss := range parts {
				norm := normalizeEnglish(rawGloss)
				if norm == "" {
					continue
				}
				isPrimary := si == 0 && gi == 0
				addRef(norm, englishRef{
					entryID:  entry.ID,
					senseIdx: senseIdx,
					exact:    true,
					primary:  isPrimary,
				})
				words := strings.Fields(norm)
				if len(words) > 1 {
					for _, w := range words {
						if len(w) < 2 || englishStopwords[w] {
							continue
						}
						addRef(w, englishRef{
							entryID:  entry.ID,
							senseIdx: senseIdx,
							exact:    false,
							primary:  false,
						})
					}
				}
			}
		}
	}
}

func refBetter(a, b englishRef) bool {
	if a.exact != b.exact {
		return a.exact
	}
	if a.primary != b.primary {
		return a.primary
	}
	return a.senseIdx < b.senseIdx
}

// stripAnnotatedNotes removes bracketed [...] and parenthetical (...) commentary
// so grammar notes do not pollute English-to-Latin word lookups.
func stripAnnotatedNotes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	parenDepth := 0
	bracketDepth := 0
	for _, r := range s {
		switch r {
		case '(':
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		default:
			if parenDepth == 0 && bracketDepth == 0 {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func splitEnglishGlossParts(sense string) []string {
	var out []string
	cur := strings.Builder{}
	for _, r := range sense {
		if r == ',' || r == '/' {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func normalizeEnglish(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	lastSpace := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '\'' {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	res := strings.TrimSpace(b.String())
	res = strings.Trim(res, "-'")
	for _, prefix := range []string{"to ", "a ", "an ", "the ", "be "} {
		if strings.HasPrefix(res, prefix) && len(res) > len(prefix) {
			res = strings.TrimSpace(res[len(prefix):])
			break
		}
	}
	return res
}

func normalizeEnglishPOS(pos string) string {
	switch strings.ToUpper(strings.TrimSpace(pos)) {
	case "", "ALL":
		return ""
	case "N", "NOUN":
		return "N"
	case "V", "VERB":
		return "V"
	case "ADJ", "ADJECTIVE":
		return "ADJ"
	case "ADV", "ADVERB":
		return "ADV"
	case "PREP", "PREPOSITION":
		return "PREP"
	case "CONJ", "CONJUNCTION":
		return "CONJ"
	case "PRON", "PRONOUN":
		return "PRON"
	case "INTERJ", "INTERJECTION":
		return "INTERJ"
	case "NUM", "NUMERAL":
		return "NUM"
	default:
		return strings.ToUpper(strings.TrimSpace(pos))
	}
}

func englishStemCandidates(norm string) []string {
	var out []string
	seen := map[string]bool{norm: true}
	add := func(s string) {
		if s != "" && len(s) >= 2 && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	if irr, ok := englishIrregularStems[norm]; ok {
		add(irr)
	}
	if strings.HasSuffix(norm, "ies") && len(norm) > 4 {
		add(norm[:len(norm)-3] + "y")
	}
	if strings.HasSuffix(norm, "es") && len(norm) > 4 {
		add(norm[:len(norm)-2])
	}
	if strings.HasSuffix(norm, "s") && !strings.HasSuffix(norm, "ss") && len(norm) > 3 {
		add(norm[:len(norm)-1])
	}
	if strings.HasSuffix(norm, "ied") && len(norm) > 4 {
		add(norm[:len(norm)-3] + "y")
	}
	if strings.HasSuffix(norm, "ed") && len(norm) > 4 {
		base := norm[:len(norm)-2]
		add(base)
		add(base + "e")
		if len(base) >= 3 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1])
		}
	}
	if strings.HasSuffix(norm, "d") && len(norm) > 3 {
		add(norm[:len(norm)-1])
	}
	if strings.HasSuffix(norm, "ing") && len(norm) > 5 {
		base := norm[:len(norm)-3]
		add(base)
		add(base + "e")
		if len(base) >= 3 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1])
		}
	}
	if strings.HasSuffix(norm, "ly") && len(norm) > 4 {
		add(norm[:len(norm)-2])
	}
	return out
}

// LookupEnglish finds ranked Latin dictionary entries matching an English word or phrase.
func (e *Engine) LookupEnglish(query, posFilter string) EnglishLookup {
	norm := normalizeEnglish(query)
	pos := normalizeEnglishPOS(posFilter)
	res := EnglishLookup{
		Query:      strings.TrimSpace(query),
		Normalized: norm,
		POSFilter:  pos,
		Matches:    []EnglishMatch{},
	}
	if norm == "" {
		return res
	}

	capQuery := isCapitalized(strings.TrimSpace(query))
	scores := make(map[int]int)
	bestTerm := make(map[int]string)

	recordRefs := func(refs []englishRef, term string, penalty int) {
		for _, ref := range refs {
			entry := e.entries[ref.entryID]
			if pos != "" && entry.POS != pos {
				continue
			}
			sc := freqWeight(entry.Freq)*2 + penalty
			if ref.exact {
				sc += 80
			}
			if ref.primary {
				sc += 35
			}
			si := int(ref.senseIdx)
			if si > 3 {
				si = 3
			}
			sc -= si * 10
			switch entry.POS {
			case "N", "V", "ADJ", "ADV", "PREP", "CONJ", "PRON":
				sc += 15
			}
			if entry.Kind == "P" && !capQuery {
				sc -= 35
			}
			if cur, ok := scores[entry.ID]; !ok || sc > cur {
				scores[entry.ID] = sc
				bestTerm[entry.ID] = term
			}
		}
	}

	// 1. Direct lookup on normalized query
	if refs, ok := e.englishIndex[norm]; ok {
		recordRefs(refs, norm, 0)
	}

	// 2. Fallback: stem candidates for single-word queries, or multi-word intersection
	if len(scores) == 0 {
		words := strings.Fields(norm)
		if len(words) == 1 {
			for _, cand := range englishStemCandidates(norm) {
				if refs, ok := e.englishIndex[cand]; ok {
					recordRefs(refs, cand, -12)
				}
			}
		} else {
			var content []string
			for _, w := range words {
				if len(w) >= 2 && !englishStopwords[w] {
					content = append(content, w)
				}
			}
			if len(content) > 0 {
				counts := make(map[int]int)
				for _, w := range content {
					seen := make(map[int]bool)
					refs := e.englishIndex[w]
					if len(refs) == 0 {
						for _, c := range englishStemCandidates(w) {
							refs = append(refs, e.englishIndex[c]...)
						}
					}
					for _, ref := range refs {
						if !seen[ref.entryID] {
							seen[ref.entryID] = true
							counts[ref.entryID]++
						}
					}
				}
				for id, cnt := range counts {
					if cnt < len(content) {
						continue
					}
					entry := e.entries[id]
					if pos != "" && entry.POS != pos {
						continue
					}
					sc := freqWeight(entry.Freq)*2 + cnt*25
					if entry.Kind == "P" && !capQuery {
						sc -= 35
					}
					if strings.Contains(strings.ToLower(entry.Meaning), norm) {
						sc += 40
					}
					scores[id] = sc
					bestTerm[id] = norm
				}
			}
		}
	}

	matches := make([]EnglishMatch, 0, len(scores))
	for id, sc := range scores {
		entry := e.entries[id]
		lemma := FormatLemma(entry)
		matches = append(matches, EnglishMatch{
			EntryID:      entry.ID,
			Lemma:        lemma,
			Headword:     headwordFromLemma(lemma),
			POS:          entry.POS,
			POSLabel:     describeEntryPOS(entry),
			Meaning:      entry.Meaning,
			MatchedSense: findMatchedSense(entry.Meaning, bestTerm[id]),
			Frequency:    FrequencyLabel(entry.Freq),
			CanInflect:   CanBuildParadigm(entry),
			Score:        sc,
		})
	}

	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].EntryID < matches[j].EntryID
	})
	if len(matches) > 15 {
		matches = matches[:15]
	}

	res.Matches = matches
	res.Found = len(matches) > 0
	return res
}

func headwordFromLemma(lemma string) string {
	hw := lemma
	if idx := strings.IndexByte(hw, ','); idx >= 0 {
		hw = hw[:idx]
	}
	if idx := strings.IndexByte(hw, '('); idx >= 0 {
		hw = hw[:idx]
	}
	return strings.TrimSpace(hw)
}

func describeEntryPOS(e DictEntry) string {
	switch e.POS {
	case "N":
		return fmt.Sprintf("Noun (%s)", ordinalDecl(e.Which))
	case "V":
		if e.Which > 0 {
			return fmt.Sprintf("Verb (%s conj.)", ordinalDecl(e.Which))
		}
		return "Verb"
	case "ADJ":
		return "Adjective"
	case "ADV":
		return "Adverb"
	case "PREP":
		return "Preposition"
	case "CONJ":
		return "Conjunction"
	case "PRON":
		return "Pronoun"
	case "INTERJ":
		return "Interjection"
	case "NUM":
		return "Numeral"
	default:
		return e.POS
	}
}

func ordinalDecl(n int) string {
	switch n {
	case 1:
		return "1st"
	case 2:
		return "2nd"
	case 3:
		return "3rd"
	case 4:
		return "4th"
	case 5:
		return "5th"
	default:
		return "indecl."
	}
}

func findMatchedSense(meaning, term string) string {
	if term == "" {
		return ""
	}
	for _, s := range strings.Split(meaning, ";") {
		st := strings.TrimSpace(s)
		if st != "" && strings.Contains(strings.ToLower(st), term) {
			return st
		}
	}
	return ShortGloss(meaning)
}

// TranslateEnglishToLatin performs a word-for-word English-to-Latin dictionary translation.
// It omits English articles, maps core function words, and returns clickable Latin lemmas.
func (e *Engine) TranslateEnglishToLatin(text string) EnglishTranslation {
	rawTokens := tokenizeParagraph(text)
	tokens := make([]EnglishTranslatedToken, 0, len(rawTokens))
	var approx strings.Builder
	wordCount := 0
	matched := 0
	pendingSpace := ""

	appendWord := func(word string) {
		if approx.Len() > 0 {
			cur := approx.String()
			if !strings.HasSuffix(cur, " ") && !strings.HasSuffix(cur, "\n") && !strings.HasSuffix(cur, "\t") {
				if pendingSpace != "" {
					approx.WriteString(pendingSpace)
				} else {
					approx.WriteByte(' ')
				}
			}
		}
		approx.WriteString(word)
		pendingSpace = ""
	}

	for _, tok := range rawTokens {
		if !tok.isWord {
			if strings.TrimSpace(tok.text) == "" {
				pendingSpace = tok.text
			} else {
				// Punctuation attaches cleanly without preceding orphaned space.
				approx.WriteString(strings.TrimLeft(tok.text, " \t"))
				pendingSpace = ""
			}
			tokens = append(tokens, EnglishTranslatedToken{
				Original: tok.text,
				IsWord:   false,
			})
			continue
		}

		wordCount++
		low := strings.ToLower(tok.text)
		tt := EnglishTranslatedToken{
			Original: tok.text,
			IsWord:   true,
			EntryID:  -1,
		}

		if fw, ok := englishFunctionWords[low]; ok {
			if fw.omitted {
				tt.Omitted = true
				tt.Note = fw.note
				matched++
				tokens = append(tokens, tt)
				continue
			}
			lat := fw.latin
			if isCapitalized(tok.text) {
				lat = capitalizeFirst(lat)
			}
			tt.Latin = lat
			tt.Note = fw.note
			tt.Lookup = e.LookupEnglish(tok.text, "")
			if ana := e.Analyze(fw.latin); ana.Found {
				top := ana.Matches[0]
				tt.EntryID = top.EntryID
				tt.Lemma = top.Lemma
				tt.POSLabel = top.POS
				tt.CanInflect = top.CanInflect
			}
			matched++
			appendWord(lat)
			tokens = append(tokens, tt)
			continue
		}

		lookup := e.LookupEnglish(tok.text, "")
		tt.Lookup = lookup
		if lookup.Found {
			top := lookup.Matches[0]
			lat := top.Headword
			if isCapitalized(tok.text) {
				lat = capitalizeFirst(lat)
			}
			tt.Latin = lat
			tt.Lemma = top.Lemma
			tt.POSLabel = top.POSLabel
			tt.EntryID = top.EntryID
			tt.CanInflect = top.CanInflect
			matched++
			appendWord(lat)
		} else {
			tt.Latin = tok.text
			appendWord(tok.text)
		}
		tokens = append(tokens, tt)
	}

	return EnglishTranslation{
		Source:      text,
		Approximate: strings.TrimSpace(approx.String()),
		Tokens:      tokens,
		WordCount:   wordCount,
		Matched:     matched,
	}
}
