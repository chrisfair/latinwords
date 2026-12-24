package whitaker

import (
	"strings"
	"unicode"
)

// TranslateParagraph tokenizes a Latin paragraph, analyzes each word, and produces
// both a word-by-word interlinear breakdown and an approximate English rendering.
func (e *Engine) TranslateParagraph(text string) ParagraphTranslation {
	rawTokens := tokenizeParagraph(text)
	tokens := make([]TranslatedToken, 0, len(rawTokens))
	var approx strings.Builder
	wordCount := 0
	matched := 0

	for _, tok := range rawTokens {
		if !tok.isWord {
			tokens = append(tokens, TranslatedToken{
				Original: tok.text,
				IsWord:   false,
			})
			approx.WriteString(tok.text)
			continue
		}

		wordCount++
		analysis := e.Analyze(tok.text)
		tt := TranslatedToken{
			Original: tok.text,
			IsWord:   true,
			Analysis: analysis,
		}

		if analysis.Found {
			matched++
			top := analysis.Matches[0]
			gloss := contextualGloss(top)
			if isCapitalized(tok.text) && len(gloss) > 0 {
				gloss = capitalizeFirst(gloss)
			}
			tt.Gloss = gloss
			tt.Grammar = top.Grammar
			tt.EntryID = top.EntryID
			tt.Lemma = top.Lemma
			tt.CanInflect = top.CanInflect
			approx.WriteString(gloss)
		} else {
			tt.Gloss = tok.text
			approx.WriteString(tok.text)
		}
		tokens = append(tokens, tt)
	}

	return ParagraphTranslation{
		Source:      text,
		Approximate: strings.TrimSpace(approx.String()),
		Tokens:      tokens,
		WordCount:   wordCount,
		Matched:     matched,
	}
}

type rawTok struct {
	text   string
	isWord bool
}

func tokenizeParagraph(text string) []rawTok {
	var out []rawTok
	runes := []rune(text)
	i := 0
	for i < len(runes) {
		isLetter := unicode.IsLetter(runes[i])
		j := i + 1
		for j < len(runes) && unicode.IsLetter(runes[j]) == isLetter {
			j++
		}
		out = append(out, rawTok{
			text:   string(runes[i:j]),
			isWord: isLetter,
		})
		i = j
	}
	return out
}

func contextualGloss(m ParseMatch) string {
	base := strings.TrimSpace(m.ShortGloss)
	if base == "" {
		base = m.Lemma
	}

	// Add light grammatical framing so word-for-word English reads more naturally.
	switch m.POS {
	case "N":
		if strings.Contains(m.Grammar, "Genitive") {
			base = "of " + base
		} else if strings.Contains(m.Grammar, "Dative") {
			base = "to " + base
		} else if strings.Contains(m.Grammar, "Ablative") {
			base = "by/in " + base
		}
	case "V":
		if strings.Contains(m.Grammar, "Subjunctive") && strings.Contains(m.Grammar, "Passive") {
			base = "may be " + base
		} else if strings.Contains(m.Grammar, "Subjunctive") {
			base = "may " + base
		} else if strings.Contains(m.Grammar, "Infinitive") && !strings.HasPrefix(strings.ToLower(base), "to ") {
			base = "to " + base
		}
	}

	parts := strings.Split(m.Enclitic, "+")
	lastEnc := parts[len(parts)-1]
	low := strings.ToLower(base)
	switch lastEnc {
	case "que":
		if !strings.HasPrefix(low, "and ") {
			base = "and " + base
		}
	case "ue":
		if !strings.HasPrefix(low, "or ") {
			base = "or " + base
		}
	case "cum":
		if !strings.HasPrefix(low, "with ") {
			base = "with " + base
		}
	case "ne":
		if !strings.HasSuffix(base, "?") {
			base = base + "?"
		}
	}
	return base
}

func isCapitalized(s string) bool {
	for _, r := range s {
		return unicode.IsUpper(r)
	}
	return false
}

func capitalizeFirst(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return s
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// SampleTexts returns built-in liturgical and classical Latin paragraphs for quick exploration.
func SampleTexts() []SampleText {
	return []SampleText{
		{
			ID:    "pater-noster",
			Title: "Pater Noster (The Lord's Prayer)",
			Text:  "Pater noster, qui es in caelis, sanctificetur nomen tuum. Adveniat regnum tuum. Fiat voluntas tua, sicut in caelo et in terra. Panem nostrum quotidianum da nobis hodie, et dimitte nobis debita nostra.",
		},
		{
			ID:    "ave-maria",
			Title: "Ave Maria (Hail Mary)",
			Text:  "Ave Maria, gratia plena, Dominus tecum. Benedicta tu in mulieribus, et benedictus fructus ventris tui, Jesus. Sancta Maria, Mater Dei, ora pro nobis peccatoribus, nunc et in hora mortis nostrae. Amen.",
		},
		{
			ID:    "genesis-1",
			Title: "Genesis 1:1-3 (Clementine Vulgate)",
			Text:  "In principio creavit Deus caelum et terram. Terra autem erat inanis et vacua, et tenebrae erant super faciem abyssi, et Spiritus Dei ferebatur super aquas. Dixitque Deus: Fiat lux. Et facta est lux.",
		},
		{
			ID:    "john-1",
			Title: "John 1:1-5 (Prologue)",
			Text:  "In principio erat Verbum, et Verbum erat apud Deum, et Deus erat Verbum. Hoc erat in principio apud Deum. Omnia per ipsum facta sunt, et sine ipso factum est nihil quod factum est.",
		},
	}
}
