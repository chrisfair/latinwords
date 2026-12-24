package whitaker

// DictEntry represents one dictionary line from Whitaker's DICTLINE.GEN.
type DictEntry struct {
	ID         int       `json:"id"`
	Stems      [4]string `json:"stems"`
	POS        string    `json:"pos"`
	Which      int       `json:"which"`
	Variant    int       `json:"variant"`
	Gender     string    `json:"gender,omitempty"`
	Kind       string    `json:"kind,omitempty"`       // e.g. TRANS, INTRANS, DEP, CARD, ORD, T, P
	Comparison string    `json:"comparison,omitempty"` // POS, COMP, SUPER
	PrepCase   string    `json:"prep_case,omitempty"`  // GEN, ACC, ABL for PREP
	Age        string    `json:"age,omitempty"`
	Area       string    `json:"area,omitempty"`
	Geo        string    `json:"geo,omitempty"`
	Freq       string    `json:"freq,omitempty"`
	Source     string    `json:"source,omitempty"`
	Meaning    string    `json:"meaning"`
}

// Inflection represents one grammatical ending rule from Whitaker's INFLECTS.LAT.
type Inflection struct {
	POS        string `json:"pos"`
	Which      int    `json:"which"`
	Variant    int    `json:"variant"`
	Case       string `json:"case,omitempty"`
	Number     string `json:"number,omitempty"`
	Gender     string `json:"gender,omitempty"`
	Comparison string `json:"comparison,omitempty"`
	Tense      string `json:"tense,omitempty"`
	Voice      string `json:"voice,omitempty"`
	Mood       string `json:"mood,omitempty"`
	Person     int    `json:"person,omitempty"`
	NumKind    string `json:"num_kind,omitempty"`
	StemKey    int    `json:"stem_key"` // 1..4
	Ending     string `json:"ending"`
	Age        string `json:"age,omitempty"`
	Freq       string `json:"freq,omitempty"`
}

// UniqueEntry represents a stand-alone irregular form from UNIQUES.LAT.
type UniqueEntry struct {
	Word    string `json:"word"`
	POS     string `json:"pos"`
	Which   int    `json:"which"`
	Variant int    `json:"variant"`
	Case    string `json:"case,omitempty"`
	Number  string `json:"number,omitempty"`
	Gender  string `json:"gender,omitempty"`
	Tense   string `json:"tense,omitempty"`
	Voice   string `json:"voice,omitempty"`
	Mood    string `json:"mood,omitempty"`
	Person  int    `json:"person,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Age     string `json:"age,omitempty"`
	Freq    string `json:"freq,omitempty"`
	Meaning string `json:"meaning"`
}

// Addon represents a TACKON (enclitic), PREFIX, or SUFFIX rule from ADDONS.LAT.
type Addon struct {
	Kind    string `json:"kind"` // TACKON, PREFIX, SUFFIX
	Text    string `json:"text"`
	Connect string `json:"connect,omitempty"`
	Rule    string `json:"rule"`
	Meaning string `json:"meaning"`
}

// ParseMatch is one ranked morphological parse of a Latin word.
type ParseMatch struct {
	EntryID         int    `json:"entry_id"`
	Lemma           string `json:"lemma"`
	StemSplit       string `json:"stem_split,omitempty"`
	POS             string `json:"pos"`
	Grammar         string `json:"grammar"`                // Plain-English grammar summary
	Explanation     string `json:"explanation,omitempty"`  // Plain-English role/usage hint
	RawWhitaker     string `json:"raw_whitaker,omitempty"` // Original Whitaker shorthand for scholars
	Meaning         string `json:"meaning"`
	ShortGloss      string `json:"short_gloss"`
	Enclitic        string `json:"enclitic,omitempty"`
	EncliticMeaning string `json:"enclitic_meaning,omitempty"`
	Prefix          string `json:"prefix,omitempty"`
	PrefixMeaning   string `json:"prefix_meaning,omitempty"`
	Frequency       string `json:"frequency,omitempty"`
	CanInflect      bool   `json:"can_inflect"`
	Score           int    `json:"score"`
}

// WordAnalysis holds all ranked parses for a single Latin word.
type WordAnalysis struct {
	Input      string       `json:"input"`
	Normalized string       `json:"normalized"`
	Found      bool         `json:"found"`
	Matches    []ParseMatch `json:"matches"`
}

// CaseRow represents one grammatical case (Singular & Plural) in a declension table.
type CaseRow struct {
	Case     string `json:"case"`
	Label    string `json:"label"`
	RoleHint string `json:"role_hint"`
	Singular string `json:"singular"`
	Plural   string `json:"plural"`
}

// PersonRow represents one person/number row in a verb conjugation table.
type PersonRow struct {
	Person  string `json:"person"`
	Pronoun string `json:"pronoun"`
	Form    string `json:"form"`
}

// VerbTable holds one Tense + Mood + Voice slice of a verb's conjugation.
type VerbTable struct {
	Tense       string      `json:"tense"`
	TenseLabel  string      `json:"tense_label"`
	Mood        string      `json:"mood"`
	MoodLabel   string      `json:"mood_label"`
	Voice       string      `json:"voice"`
	VoiceLabel  string      `json:"voice_label"`
	Explanation string      `json:"explanation"`
	Rows        []PersonRow `json:"rows"`
}

// Paradigm holds the full declension (noun/adjective/pronoun) or full conjugation (verb).
type Paradigm struct {
	EntryID        int                   `json:"entry_id"`
	Kind           string                `json:"kind"` // "noun", "adjective", "verb", "pronoun"
	Lemma          string                `json:"lemma"`
	Title          string                `json:"title"`
	Meaning        string                `json:"meaning"`
	IsDeponent     bool                  `json:"is_deponent,omitempty"`
	NounRows       []CaseRow             `json:"noun_rows,omitempty"`
	GenderTables   map[string][]CaseRow  `json:"gender_tables,omitempty"` // "M", "F", "N" for adjectives
	VerbTables     []VerbTable           `json:"verb_tables,omitempty"`
	DefaultTense   string                `json:"default_tense,omitempty"`
	DefaultMood    string                `json:"default_mood,omitempty"`
	DefaultVoice   string                `json:"default_voice,omitempty"`
	AvailableNotes string                `json:"available_notes,omitempty"`
}

// TranslatedToken is one token in a paragraph translation (word or punctuation/whitespace).
type TranslatedToken struct {
	Original   string       `json:"original"`
	IsWord     bool         `json:"is_word"`
	Gloss      string       `json:"gloss,omitempty"`
	Grammar    string       `json:"grammar,omitempty"`
	EntryID    int          `json:"entry_id,omitempty"`
	Lemma      string       `json:"lemma,omitempty"`
	CanInflect bool         `json:"can_inflect,omitempty"`
	Analysis   WordAnalysis `json:"analysis,omitempty"`
}

// ParagraphTranslation holds the full interlinear and approximate English translation.
type ParagraphTranslation struct {
	Source      string            `json:"source"`
	Approximate string            `json:"approximate"`
	Tokens      []TranslatedToken `json:"tokens"`
	WordCount   int               `json:"word_count"`
	Matched     int               `json:"matched"`
}

// SampleText is a built-in liturgical or classical Latin sample for quick testing.
type SampleText struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// EnglishMatch represents one ranked Latin entry matching an English query.
type EnglishMatch struct {
	EntryID      int    `json:"entry_id"`
	Lemma        string `json:"lemma"`
	Headword     string `json:"headword"`
	POS          string `json:"pos"`
	POSLabel     string `json:"pos_label"`
	Meaning      string `json:"meaning"`
	MatchedSense string `json:"matched_sense,omitempty"`
	Frequency    string `json:"frequency,omitempty"`
	CanInflect   bool   `json:"can_inflect"`
	Score        int    `json:"score"`
}

// EnglishLookup holds ranked Latin candidates for an English word or phrase.
type EnglishLookup struct {
	Query      string         `json:"query"`
	Normalized string         `json:"normalized"`
	POSFilter  string         `json:"pos_filter,omitempty"`
	Found      bool           `json:"found"`
	Matches    []EnglishMatch `json:"matches"`
}

// EnglishTranslatedToken is one token in an English-to-Latin word-for-word translation.
type EnglishTranslatedToken struct {
	Original   string        `json:"original"`
	IsWord     bool          `json:"is_word"`
	Omitted    bool          `json:"omitted,omitempty"`
	Latin      string        `json:"latin,omitempty"`
	Lemma      string        `json:"lemma,omitempty"`
	POSLabel   string        `json:"pos_label,omitempty"`
	Note       string        `json:"note,omitempty"`
	EntryID    int           `json:"entry_id,omitempty"`
	CanInflect bool          `json:"can_inflect,omitempty"`
	Lookup     EnglishLookup `json:"lookup,omitempty"`
}

// EnglishTranslation holds the full word-for-word English-to-Latin output.
type EnglishTranslation struct {
	Source      string                   `json:"source"`
	Approximate string                   `json:"approximate"`
	Tokens      []EnglishTranslatedToken `json:"tokens"`
	WordCount   int                      `json:"word_count"`
	Matched     int                      `json:"matched"`
}
