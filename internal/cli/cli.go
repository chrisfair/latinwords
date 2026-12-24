package cli

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"

	"latintranslator/internal/whitaker"
)

// Run executes the latinwords CLI command against the provided engine and IO streams.
func Run(args []string, engine *whitaker.Engine, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		printUsage(out)
		return 0
	}

	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	rest := args[1:]

	switch cmd {
	case "help", "-h", "--help":
		printUsage(out)
		return 0
	case "stats":
		return runStats(rest, engine, out, errOut)
	case "lookup", "word":
		return runLookup(rest, engine, out, errOut)
	case "english", "en", "en2la":
		return runEnglish(rest, engine, out, errOut)
	case "paradigm", "decline", "conjugate":
		return runParadigm(rest, engine, out, errOut)
	case "translate", "tr":
		return runTranslate(rest, engine, in, out, errOut)
	case "repl", "interactive":
		return runREPL(engine, in, out, errOut)
	default:
		// Convenience: treat unknown first token as a direct word or phrase lookup
		if len(args) == 1 && !strings.HasPrefix(cmd, "-") {
			return runLookup(args, engine, out, errOut)
		}
		fmt.Fprintf(errOut, "unknown command %q\n", args[0])
		printUsage(errOut)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `latinwords — Go Whitaker's WORDS with Plain-English Grammar, Paradigms & Paragraph Translation

Usage:
  latinwords lookup [--en] [--pos POS] [--json] [--raw] <word>
  latinwords english [--pos POS] [--json] <word...>
  latinwords paradigm [--json] [--tense PRES] [--mood IND] [--voice ACTIVE] [--gender M] <word>
  latinwords translate [--to en|la] [--json] [--interlinear] <text...>
  latinwords stats [--json]
  latinwords repl
  latinwords <word>
`)
}

func writeJSON(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return 1
	}
	return 0
}

func runStats(args []string, engine *whitaker.Engine, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "Output JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	stats := engine.Stats()
	if *asJSON {
		return writeJSON(out, stats)
	}
	fmt.Fprintf(out, "Whitaker's WORDS loaded:\n")
	fmt.Fprintf(out, "  Dictionary entries: %d\n", stats["entries"])
	fmt.Fprintf(out, "  Inflection rules:   %d\n", stats["inflections"])
	fmt.Fprintf(out, "  Unique forms:       %d\n", stats["uniques"])
	fmt.Fprintf(out, "  Enclitics/tackons:  %d\n", stats["tackons"])
	fmt.Fprintf(out, "  Prefixes:           %d\n", stats["prefixes"])
	fmt.Fprintf(out, "  Suffixes:           %d\n", stats["suffixes"])
	return 0
}

func runLookup(args []string, engine *whitaker.Engine, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lookup", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "Output JSON")
	showRaw := fs.Bool("raw", false, "Include raw Whitaker shorthand")
	fromEnglish := fs.Bool("en", false, "Look up an English word to find Latin matches")
	posFilter := fs.String("pos", "", "Filter English->Latin matches by part of speech (N, V, ADJ, ADV, etc.)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(errOut, "usage: latinwords lookup [--en] [--pos POS] [--json] [--raw] <word>")
		return 2
	}
	if *fromEnglish {
		return printEnglishLookup(strings.Join(fs.Args(), " "), *posFilter, *asJSON, engine, out)
	}
	word := fs.Arg(0)
	res := engine.Analyze(word)
	if *asJSON {
		return writeJSON(out, res)
	}
	if !res.Found {
		fmt.Fprintf(out, "No matches found for %q.\n", word)
		return 1
	}
	fmt.Fprintf(out, "Word: %s\n", res.Input)
	for i, m := range res.Matches {
		fmt.Fprintf(out, "\n%d. %s", i+1, m.Lemma)
		if m.StemSplit != "" {
			fmt.Fprintf(out, "  [%s]", m.StemSplit)
		}
		if m.Frequency != "" {
			fmt.Fprintf(out, "  (%s)", m.Frequency)
		}
		fmt.Fprintln(out)
		fmt.Fprintf(out, "   Grammar: %s\n", m.Grammar)
		if m.PrefixMeaning != "" {
			fmt.Fprintf(out, "   Prefix:   %s\n", m.PrefixMeaning)
		}
		if m.EncliticMeaning != "" {
			fmt.Fprintf(out, "   Enclitic: %s\n", m.EncliticMeaning)
		}
		if m.Explanation != "" {
			fmt.Fprintf(out, "   Note:    %s\n", m.Explanation)
		}
		fmt.Fprintf(out, "   Meaning: %s\n", m.Meaning)
		if *showRaw && m.RawWhitaker != "" {
			fmt.Fprintf(out, "   Raw:     %s\n", m.RawWhitaker)
		}
	}
	return 0
}

func runEnglish(args []string, engine *whitaker.Engine, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("english", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "Output JSON")
	posFilter := fs.String("pos", "", "Filter by part of speech (N, V, ADJ, ADV, PREP, CONJ, PRON)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(errOut, "usage: latinwords english [--pos POS] [--json] <word...>")
		return 2
	}
	return printEnglishLookup(strings.Join(fs.Args(), " "), *posFilter, *asJSON, engine, out)
}

func printEnglishLookup(query, posFilter string, asJSON bool, engine *whitaker.Engine, out io.Writer) int {
	res := engine.LookupEnglish(query, posFilter)
	if asJSON {
		return writeJSON(out, res)
	}
	if !res.Found {
		fmt.Fprintf(out, "No Latin matches found for %q.\n", query)
		return 1
	}
	fmt.Fprintf(out, "English: %s\n", res.Query)
	for i, m := range res.Matches {
		fmt.Fprintf(out, "\n%d. %s", i+1, m.Lemma)
		if m.Frequency != "" {
			fmt.Fprintf(out, "  (%s)", m.Frequency)
		}
		fmt.Fprintln(out)
		fmt.Fprintf(out, "   POS:     %s\n", m.POSLabel)
		fmt.Fprintf(out, "   Meaning: %s\n", m.Meaning)
	}
	return 0
}

func runParadigm(args []string, engine *whitaker.Engine, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("paradigm", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "Output JSON")
	tense := fs.String("tense", "PRES", "Verb tense (PRES, IMPF, FUT, PERF, PLUP, FUTP, ALL)")
	mood := fs.String("mood", "IND", "Verb mood (IND, SUB, IMP, ALL)")
	voice := fs.String("voice", "", "Verb voice (ACTIVE, PASSIVE, ALL)")
	gender := fs.String("gender", "M", "Adjective/pronoun gender (M, F, N, ALL)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(errOut, "usage: latinwords paradigm [--json] [--tense PRES] [--mood IND] [--voice ACTIVE] [--gender M] <word>")
		return 2
	}
	word := fs.Arg(0)
	p, err := engine.ParadigmForWord(word)
	if err != nil {
		fmt.Fprintf(errOut, "error: %v\n", err)
		return 1
	}
	if *asJSON {
		return writeJSON(out, p)
	}

	fmt.Fprintf(out, "%s — %s\n", p.Lemma, p.Title)
	fmt.Fprintf(out, "Meaning: %s\n", p.Meaning)

	switch p.Kind {
	case "noun":
		printCaseTable(out, p.NounRows)
	case "adjective", "pronoun":
		gFilter := strings.ToUpper(strings.TrimSpace(*gender))
		gOrder := []string{"M", "F", "N"}
		for _, g := range gOrder {
			if gFilter != "ALL" && gFilter != g {
				continue
			}
			rows, ok := p.GenderTables[g]
			if !ok {
				continue
			}
			fmt.Fprintf(out, "\n[%s]\n", genderTitle(g))
			printCaseTable(out, rows)
		}
	case "verb":
		tFilter := strings.ToUpper(strings.TrimSpace(*tense))
		mFilter := strings.ToUpper(strings.TrimSpace(*mood))
		vFilter := strings.ToUpper(strings.TrimSpace(*voice))
		if vFilter == "" {
			vFilter = p.DefaultVoice
		}
		printed := 0
		for _, vt := range p.VerbTables {
			if tFilter != "ALL" && vt.Tense != tFilter {
				continue
			}
			if mFilter != "ALL" && vt.Mood != mFilter {
				continue
			}
			if vFilter != "ALL" && vt.Voice != vFilter {
				continue
			}
			printed++
			fmt.Fprintf(out, "\n%s · %s · %s\n", vt.TenseLabel, vt.MoodLabel, vt.VoiceLabel)
			fmt.Fprintf(out, "%s\n", vt.Explanation)
			for _, r := range vt.Rows {
				fmt.Fprintf(out, "  %-8s %-15s %s\n", r.Person, "("+r.Pronoun+")", r.Form)
			}
		}
		if printed == 0 {
			fmt.Fprintf(out, "\nNo matching verb table for tense=%s mood=%s voice=%s (try --tense ALL --mood ALL --voice ALL).\n", tFilter, mFilter, vFilter)
		}
	}
	return 0
}

func printCaseTable(out io.Writer, rows []whitaker.CaseRow) {
	fmt.Fprintf(out, "\n  %-12s %-18s %-18s %s\n", "Case", "Singular", "Plural", "Role")
	fmt.Fprintf(out, "  %-12s %-18s %-18s %s\n", "----", "--------", "------", "----")
	for _, r := range rows {
		fmt.Fprintf(out, "  %-12s %-18s %-18s %s\n", r.Label, r.Singular, r.Plural, r.RoleHint)
	}
}

func genderTitle(g string) string {
	switch g {
	case "M":
		return "Masculine"
	case "F":
		return "Feminine"
	case "N":
		return "Neuter"
	default:
		return g
	}
}

func runTranslate(args []string, engine *whitaker.Engine, in io.Reader, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("translate", flag.ContinueOnError)
	fs.SetOutput(errOut)
	asJSON := fs.Bool("json", false, "Output JSON")
	interlinear := fs.Bool("interlinear", false, "Include word-by-word interlinear breakdown")
	toLang := fs.String("to", "en", "Target language: en (Latin->English) or la (English->Latin)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	target := strings.ToLower(strings.TrimSpace(*toLang))
	if target != "en" && target != "la" {
		fmt.Fprintf(errOut, "invalid --to %q (expected \"en\" or \"la\")\n", *toLang)
		return 2
	}

	var text string
	if fs.NArg() == 0 || (fs.NArg() == 1 && fs.Arg(0) == "-") {
		b, err := io.ReadAll(in)
		if err != nil {
			fmt.Fprintf(errOut, "read stdin: %v\n", err)
			return 1
		}
		text = strings.TrimSpace(string(b))
	} else {
		text = strings.Join(fs.Args(), " ")
	}
	if text == "" {
		fmt.Fprintln(errOut, "usage: latinwords translate [--to en|la] [--json] [--interlinear] <text...>")
		return 2
	}

	if target == "la" {
		res := engine.TranslateEnglishToLatin(text)
		if *asJSON {
			return writeJSON(out, res)
		}
		fmt.Fprintf(out, "Approximate Latin (%d/%d words matched):\n%s\n", res.Matched, res.WordCount, res.Approximate)
		if *interlinear {
			fmt.Fprintln(out, "\nWord-by-Word Breakdown:")
			for _, tok := range res.Tokens {
				if !tok.IsWord {
					continue
				}
				if tok.Omitted {
					fmt.Fprintf(out, "  %-18s -> %-22s  (%s)\n", tok.Original, "(no article)", tok.Note)
				} else if tok.POSLabel != "" {
					fmt.Fprintf(out, "  %-18s -> %-22s  (%s)\n", tok.Original, tok.Latin, tok.POSLabel)
				} else {
					fmt.Fprintf(out, "  %-18s -> %s\n", tok.Original, tok.Latin)
				}
			}
		}
		return 0
	}

	res := engine.TranslateParagraph(text)
	if *asJSON {
		return writeJSON(out, res)
	}
	fmt.Fprintf(out, "Approximate English (%d/%d words matched):\n%s\n", res.Matched, res.WordCount, res.Approximate)
	if *interlinear {
		fmt.Fprintln(out, "\nWord-by-Word Breakdown:")
		for _, tok := range res.Tokens {
			if !tok.IsWord {
				continue
			}
			fmt.Fprintf(out, "  %-18s -> %-22s  (%s)\n", tok.Original, tok.Gloss, tok.Grammar)
		}
	}
	return 0
}

func runREPL(engine *whitaker.Engine, in io.Reader, out, errOut io.Writer) int {
	fmt.Fprintln(out, "latinwords interactive mode — type a Latin word, ':e <word>' (English->Latin), ':p <word>' for paradigm, ':t <text>' (Latin->English), ':el <text>' (English->Latin), or 'quit'.")
	sc := bufio.NewScanner(in)
	for {
		fmt.Fprint(out, "latin> ")
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if lower == "quit" || lower == "exit" || lower == ":q" {
			break
		}
		if strings.HasPrefix(line, ":p ") {
			runParadigm([]string{strings.TrimSpace(line[3:])}, engine, out, errOut)
		} else if strings.HasPrefix(line, ":e ") {
			runEnglish([]string{strings.TrimSpace(line[3:])}, engine, out, errOut)
		} else if strings.HasPrefix(line, ":el ") {
			runTranslate([]string{"--to", "la", "--interlinear", strings.TrimSpace(line[4:])}, engine, in, out, errOut)
		} else if strings.HasPrefix(line, ":t ") {
			runTranslate([]string{"--interlinear", strings.TrimSpace(line[3:])}, engine, in, out, errOut)
		} else if strings.Contains(line, " ") {
			runTranslate([]string{"--interlinear", line}, engine, in, out, errOut)
		} else {
			runLookup([]string{line}, engine, out, errOut)
		}
	}
	return 0
}
