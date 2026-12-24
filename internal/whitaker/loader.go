package whitaker

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"unicode"

	"latintranslator/data"
)

// Engine holds the indexed Whitaker's WORDS dictionary, inflections, uniques, and addons.
type Engine struct {
	entries         []DictEntry
	stemIndex       map[string][]stemRef // normalized stem -> list of (entryID, stemKey 1..4)
	englishIndex    map[string][]englishRef
	inflectByEnding map[string][]Inflection
	inflectByPOS    map[string][]Inflection
	uniques         map[string][]UniqueEntry
	tackons         []Addon
	prefixes        []Addon
	suffixes        []Addon
}

type stemRef struct {
	entryID int
	stemKey int
}

type englishRef struct {
	entryID  int
	senseIdx uint8
	exact    bool
	primary  bool
}

// NewDefault loads the embedded Whitaker's WORDS dataset.
func NewDefault() (*Engine, error) {
	return LoadFS(data.FS)
}

// LoadDir loads Whitaker's WORDS source files from an external directory.
func LoadDir(dir string) (*Engine, error) {
	return LoadFS(os.DirFS(dir))
}

// LoadFS loads DICTLINE.GEN, INFLECTS.LAT, ADDONS.LAT, and UNIQUES.LAT from any fs.FS.
func LoadFS(fsys fs.FS) (*Engine, error) {
	e := &Engine{
		stemIndex:       make(map[string][]stemRef, 65536),
		englishIndex:    make(map[string][]englishRef, 65536),
		inflectByEnding: make(map[string][]Inflection, 512),
		inflectByPOS:    make(map[string][]Inflection, 16),
		uniques:         make(map[string][]UniqueEntry, 256),
	}

	if err := e.loadDict(fsys, "DICTLINE.GEN"); err != nil {
		return nil, fmt.Errorf("load DICTLINE.GEN: %w", err)
	}
	if _, err := fs.Stat(fsys, "ECCLESIASTICAL.GEN"); err == nil {
		if err := e.loadDict(fsys, "ECCLESIASTICAL.GEN"); err != nil {
			return nil, fmt.Errorf("load ECCLESIASTICAL.GEN: %w", err)
		}
	}
	if err := e.loadInflects(fsys, "INFLECTS.LAT"); err != nil {
		return nil, fmt.Errorf("load INFLECTS.LAT: %w", err)
	}
	if err := e.loadUniques(fsys, "UNIQUES.LAT"); err != nil {
		return nil, fmt.Errorf("load UNIQUES.LAT: %w", err)
	}
	if err := e.loadAddons(fsys, "ADDONS.LAT"); err != nil {
		return nil, fmt.Errorf("load ADDONS.LAT: %w", err)
	}
	e.buildEnglishIndex()
	return e, nil
}

// Stats returns counts of loaded Whitaker records.
func (e *Engine) Stats() map[string]int {
	infCount := 0
	for _, list := range e.inflectByPOS {
		infCount += len(list)
	}
	uniqCount := 0
	for _, list := range e.uniques {
		uniqCount += len(list)
	}
	return map[string]int{
		"entries":     len(e.entries),
		"inflections": infCount,
		"uniques":     uniqCount,
		"tackons":     len(e.tackons),
		"prefixes":    len(e.prefixes),
		"suffixes":    len(e.suffixes),
	}
}

// EntryByID returns a dictionary entry by its 0-based ID.
func (e *Engine) EntryByID(id int) (DictEntry, bool) {
	if id < 0 || id >= len(e.entries) {
		return DictEntry{}, false
	}
	return e.entries[id], true
}

// NormalizeLatin folds accents, ligatures, j->i, and v->u for Whitaker stem/ending matching.
func NormalizeLatin(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		switch r {
		case 'æ', 'ǽ':
			b.WriteString("ae")
		case 'œ':
			b.WriteString("oe")
		case 'á', 'à', 'â', 'ä', 'ā', 'ă':
			b.WriteByte('a')
		case 'é', 'è', 'ê', 'ë', 'ē', 'ĕ':
			b.WriteByte('e')
		case 'í', 'ì', 'î', 'ï', 'ī', 'ĭ', 'j':
			b.WriteByte('i')
		case 'ó', 'ò', 'ô', 'ö', 'ō', 'ŏ':
			b.WriteByte('o')
		case 'ú', 'ù', 'û', 'ü', 'ū', 'ŭ', 'v':
			b.WriteByte('u')
		case 'ý', 'ÿ', 'ȳ':
			b.WriteByte('y')
		default:
			if unicode.Is(unicode.Mn, r) {
				continue
			}
			if r >= 'a' && r <= 'z' {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// DisplayLatin preserves v/j spelling while stripping stress accents and non-letters.
func DisplayLatin(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		if unicode.IsLetter(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (e *Engine) loadDict(fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 512*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r\n")
		if len(line) < 110 || strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		entry, ok := parseDictLine(line, len(e.entries))
		if !ok {
			continue
		}
		// Standalone COMP/SUPER adjectives store their stem in slot 0, while
		// INFLECTS.LAT rules for ADJ 0 0 COMP/SUPER expect stemKey 3/4.
		if entry.POS == "ADJ" && entry.Which == 0 && entry.Variant == 0 && entry.Stems[0] != "" {
			if entry.Comparison == "COMP" && entry.Stems[2] == "" {
				entry.Stems[2] = entry.Stems[0]
			} else if entry.Comparison == "SUPER" && entry.Stems[3] == "" {
				entry.Stems[3] = entry.Stems[0]
			}
		}
		e.entries = append(e.entries, entry)
		// sum, esse, fui, futurus uses an empty 2nd stem with INFLECTS.LAT V 5 0/1 endings.
		if entry.POS == "V" && entry.Which == 5 && entry.Variant == 1 && entry.Stems[0] == "s" {
			e.stemIndex[""] = append(e.stemIndex[""], stemRef{
				entryID: entry.ID,
				stemKey: 2,
			})
		}
		for k, st := range entry.Stems {
			if st == "" || st == "zzz" || st == "-" {
				continue
			}
			norm := NormalizeLatin(st)
			if norm != "" {
				e.stemIndex[norm] = append(e.stemIndex[norm], stemRef{
					entryID: entry.ID,
					stemKey: k + 1,
				})
			}
		}
		// Index synthetic regular comparative/superlative stems for POS adjectives
		// without mutating entry.Stems so FormatLemma and paradigms stay intact.
		if entry.POS == "ADJ" && entry.Comparison == "POS" && (entry.Which == 1 || entry.Which == 3) &&
			entry.Stems[1] != "" && entry.Stems[2] == "" && entry.Stems[3] == "" {
			s0 := NormalizeLatin(entry.Stems[0])
			s1 := NormalizeLatin(entry.Stems[1])
			if s1 != "" {
				e.stemIndex[s1+"i"] = append(e.stemIndex[s1+"i"], stemRef{
					entryID: entry.ID,
					stemKey: 3,
				})
				e.stemIndex[s1+"issi"] = append(e.stemIndex[s1+"issi"], stemRef{
					entryID: entry.ID,
					stemKey: 4,
				})
			}
			if s0 != "" && ((entry.Which == 1 && entry.Variant == 2) || strings.HasSuffix(s0, "er")) {
				e.stemIndex[s0+"ri"] = append(e.stemIndex[s0+"ri"], stemRef{
					entryID: entry.ID,
					stemKey: 4,
				})
			}
		}
	}
	return sc.Err()
}

func parseDictLine(line string, id int) (DictEntry, bool) {
	if len(line) < 110 {
		return DictEntry{}, false
	}
	var stems [4]string
	for i := 0; i < 4; i++ {
		stems[i] = strings.TrimSpace(line[i*19 : (i+1)*19])
	}
	posFields := strings.Fields(line[76:100])
	if len(posFields) == 0 {
		return DictEntry{}, false
	}
	metaFields := strings.Fields(line[100:110])
	meaning := strings.TrimSpace(line[110:])

	entry := DictEntry{
		ID:      id,
		Stems:   stems,
		POS:     posFields[0],
		Meaning: meaning,
	}

	switch entry.POS {
	case "N":
		if len(posFields) >= 3 {
			entry.Which, _ = strconv.Atoi(posFields[1])
			entry.Variant, _ = strconv.Atoi(posFields[2])
		}
		if len(posFields) >= 4 {
			entry.Gender = posFields[3]
		}
		if len(posFields) >= 5 {
			entry.Kind = posFields[4]
		}
	case "V":
		if len(posFields) >= 3 {
			entry.Which, _ = strconv.Atoi(posFields[1])
			entry.Variant, _ = strconv.Atoi(posFields[2])
		}
		if len(posFields) >= 4 {
			entry.Kind = posFields[3]
		}
	case "ADJ":
		if len(posFields) >= 3 {
			entry.Which, _ = strconv.Atoi(posFields[1])
			entry.Variant, _ = strconv.Atoi(posFields[2])
		}
		if len(posFields) >= 4 {
			entry.Comparison = posFields[3]
		}
	case "PRON", "PACK":
		if len(posFields) >= 3 {
			entry.Which, _ = strconv.Atoi(posFields[1])
			entry.Variant, _ = strconv.Atoi(posFields[2])
		}
		if len(posFields) >= 4 {
			entry.Kind = posFields[3]
		}
	case "NUM":
		if len(posFields) >= 3 {
			entry.Which, _ = strconv.Atoi(posFields[1])
			entry.Variant, _ = strconv.Atoi(posFields[2])
		}
		if len(posFields) >= 4 {
			entry.Kind = posFields[3]
		}
	case "ADV":
		if len(posFields) >= 2 {
			entry.Comparison = posFields[1]
		}
	case "PREP":
		if len(posFields) >= 2 {
			entry.PrepCase = posFields[1]
		}
	}

	if len(metaFields) >= 5 {
		entry.Age = metaFields[0]
		entry.Area = metaFields[1]
		entry.Geo = metaFields[2]
		entry.Freq = metaFields[3]
		entry.Source = metaFields[4]
	}
	return entry, true
}

func stripWhitakerComment(line string) string {
	if idx := strings.Index(line, "--"); idx >= 0 {
		line = line[:idx]
	}
	return strings.TrimSpace(line)
}

func (e *Engine) loadInflects(fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		clean := stripWhitakerComment(sc.Text())
		if clean == "" {
			continue
		}
		inf, ok := parseInflectLine(clean)
		if !ok {
			continue
		}
		normEnd := NormalizeLatin(inf.Ending)
		e.inflectByEnding[normEnd] = append(e.inflectByEnding[normEnd], inf)
		e.inflectByPOS[inf.POS] = append(e.inflectByPOS[inf.POS], inf)
	}
	return sc.Err()
}

func parseTailStemEnding(fields []string, startIdx int) (stemKey int, ending, age, freq string, ok bool) {
	if len(fields) < startIdx+2 {
		return 0, "", "", "", false
	}
	sk, err1 := strconv.Atoi(fields[startIdx])
	endLen, err2 := strconv.Atoi(fields[startIdx+1])
	if err1 != nil || err2 != nil {
		return 0, "", "", "", false
	}
	next := startIdx + 2
	if endLen > 0 {
		if next >= len(fields) {
			return 0, "", "", "", false
		}
		ending = fields[next]
		next++
	}
	if next < len(fields) {
		age = fields[next]
		next++
	}
	if next < len(fields) {
		freq = fields[next]
	}
	return sk, ending, age, freq, true
}

func parseInflectLine(line string) (Inflection, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return Inflection{}, false
	}
	inf := Inflection{POS: fields[0]}
	var tailIdx int

	switch inf.POS {
	case "N", "PRON", "PACK", "SUPINE":
		if len(fields) < 8 {
			return Inflection{}, false
		}
		inf.Which, _ = strconv.Atoi(fields[1])
		inf.Variant, _ = strconv.Atoi(fields[2])
		inf.Case = fields[3]
		inf.Number = fields[4]
		inf.Gender = fields[5]
		tailIdx = 6
	case "ADJ":
		if len(fields) < 9 {
			return Inflection{}, false
		}
		inf.Which, _ = strconv.Atoi(fields[1])
		inf.Variant, _ = strconv.Atoi(fields[2])
		inf.Case = fields[3]
		inf.Number = fields[4]
		inf.Gender = fields[5]
		inf.Comparison = fields[6]
		tailIdx = 7
	case "NUM":
		if len(fields) < 9 {
			return Inflection{}, false
		}
		inf.Which, _ = strconv.Atoi(fields[1])
		inf.Variant, _ = strconv.Atoi(fields[2])
		inf.Case = fields[3]
		inf.Number = fields[4]
		inf.Gender = fields[5]
		inf.NumKind = fields[6]
		tailIdx = 7
	case "V":
		if len(fields) < 10 {
			return Inflection{}, false
		}
		inf.Which, _ = strconv.Atoi(fields[1])
		inf.Variant, _ = strconv.Atoi(fields[2])
		inf.Tense = fields[3]
		inf.Voice = fields[4]
		inf.Mood = fields[5]
		inf.Person, _ = strconv.Atoi(fields[6])
		inf.Number = fields[7]
		tailIdx = 8
	case "VPAR":
		if len(fields) < 11 {
			return Inflection{}, false
		}
		inf.Which, _ = strconv.Atoi(fields[1])
		inf.Variant, _ = strconv.Atoi(fields[2])
		inf.Case = fields[3]
		inf.Number = fields[4]
		inf.Gender = fields[5]
		inf.Tense = fields[6]
		inf.Voice = fields[7]
		inf.Mood = fields[8]
		tailIdx = 9
	case "ADV":
		if len(fields) < 4 {
			return Inflection{}, false
		}
		inf.Comparison = fields[1]
		tailIdx = 2
	case "PREP":
		if len(fields) < 4 {
			return Inflection{}, false
		}
		inf.Case = fields[1]
		tailIdx = 2
	case "CONJ", "INTERJ":
		tailIdx = 1
	default:
		return Inflection{}, false
	}

	sk, ending, age, freq, ok := parseTailStemEnding(fields, tailIdx)
	if !ok {
		return Inflection{}, false
	}
	inf.StemKey = sk
	inf.Ending = ending
	inf.Age = age
	inf.Freq = freq
	return inf, true
}

func (e *Engine) loadUniques(fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		s := strings.TrimSpace(sc.Text())
		if s == "" || strings.HasPrefix(s, "--") {
			continue
		}
		lines = append(lines, s)
	}
	if err := sc.Err(); err != nil {
		return err
	}

	// UNIQUES.LAT records come in 3-line triplets: word, grammar line, meaning line.
	for i := 0; i+2 < len(lines); i += 3 {
		word := lines[i]
		gram := strings.Fields(lines[i+1])
		meaning := lines[i+2]
		if len(gram) == 0 {
			continue
		}
		u := UniqueEntry{
			Word:    word,
			POS:     gram[0],
			Meaning: meaning,
		}
		switch u.POS {
		case "V":
			if len(gram) >= 8 {
				u.Which, _ = strconv.Atoi(gram[1])
				u.Variant, _ = strconv.Atoi(gram[2])
				u.Tense = gram[3]
				u.Voice = gram[4]
				u.Mood = gram[5]
				u.Person, _ = strconv.Atoi(gram[6])
				u.Number = gram[7]
			}
			if len(gram) >= 9 {
				u.Kind = gram[8]
			}
		case "N", "PRON", "ADJ":
			if len(gram) >= 6 {
				u.Which, _ = strconv.Atoi(gram[1])
				u.Variant, _ = strconv.Atoi(gram[2])
				u.Case = gram[3]
				u.Number = gram[4]
				u.Gender = gram[5]
			}
		}
		if len(gram) >= 2 {
			u.Freq = gram[len(gram)-2]
		}
		norm := NormalizeLatin(word)
		e.uniques[norm] = append(e.uniques[norm], u)
	}
	return nil
}

func (e *Engine) loadAddons(fsys fs.FS, name string) error {
	f, err := fsys.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()

	rawBytes, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	lines := strings.Split(string(rawBytes), "\n")
	for i := 0; i < len(lines); i++ {
		s := strings.TrimSpace(lines[i])
		if s == "" || strings.HasPrefix(s, "--") {
			continue
		}
		fields := strings.Fields(s)
		if len(fields) < 2 {
			continue
		}
		kind := fields[0]
		if kind != "TACKON" && kind != "PREFIX" && kind != "SUFFIX" {
			continue
		}
		text := NormalizeLatin(fields[1])
		connect := ""
		if kind == "PREFIX" && len(fields) >= 3 {
			connect = NormalizeLatin(fields[2])
		}
		rule := ""
		meaning := ""
		if i+1 < len(lines) {
			rule = strings.TrimSpace(lines[i+1])
			i++
		}
		if i+1 < len(lines) {
			meaning = strings.TrimSpace(lines[i+1])
			i++
		}
		addon := Addon{
			Kind:    kind,
			Text:    text,
			Connect: connect,
			Rule:    rule,
			Meaning: meaning,
		}
		switch kind {
		case "TACKON":
			if text != "" {
				e.tackons = append(e.tackons, addon)
			}
		case "PREFIX":
			if text != "" {
				e.prefixes = append(e.prefixes, addon)
			}
		case "SUFFIX":
			if text != "" {
				e.suffixes = append(e.suffixes, addon)
			}
		}
	}
	return nil
}
