package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"latintranslator/internal/whitaker"
)

func testEngine(t *testing.T) *whitaker.Engine {
	t.Helper()
	eng, err := whitaker.NewDefault()
	if err != nil {
		t.Fatalf("NewDefault failed: %v", err)
	}
	return eng
}

func TestCLICommands(t *testing.T) {
	eng := testEngine(t)

	run := func(args []string, stdin string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := Run(args, eng, strings.NewReader(stdin), &out, &errOut)
		return code, out.String(), errOut.String()
	}

	// Help / no args
	if code, out, _ := run(nil, ""); code != 0 || !strings.Contains(out, "Usage:") {
		t.Errorf("no args = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"help"}, ""); code != 0 || !strings.Contains(out, "latinwords") {
		t.Errorf("help = (%d, %q)", code, out)
	}

	// Stats text & JSON
	if code, out, _ := run([]string{"stats"}, ""); code != 0 || !strings.Contains(out, "Dictionary entries:") {
		t.Errorf("stats = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"stats", "--json"}, ""); code != 0 {
		t.Errorf("stats --json = %d", code)
	} else {
		var m map[string]int
		if err := json.Unmarshal([]byte(out), &m); err != nil || m["entries"] < 35000 {
			t.Errorf("stats json invalid: %v %+v", err, m)
		}
	}

	// Lookup text, raw, json, bare word shortcut, missing arg, unknown word
	if code, out, _ := run([]string{"lookup", "--raw", "sanctificetur"}, ""); code != 0 || !strings.Contains(out, "Subjunctive") || !strings.Contains(out, "Raw:") {
		t.Errorf("lookup sanctificetur = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"lookup", "assumpsitque"}, ""); code != 0 || !strings.Contains(out, "Prefix:") || !strings.Contains(out, "Enclitic:") {
		t.Errorf("lookup assumpsitque missing Prefix/Enclitic = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"lookup", "estne"}, ""); code != 0 || !strings.Contains(out, "Enclitic:") || !strings.Contains(out, "question") {
		t.Errorf("lookup estne missing Enclitic = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"lookup", "--json", "panem"}, ""); code != 0 || !strings.Contains(out, `"found": true`) {
		t.Errorf("lookup --json panem = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"dominus"}, ""); code != 0 || !strings.Contains(out, "Word: dominus") {
		t.Errorf("bare word lookup = (%d, %q)", code, out)
	}
	if code, _, _ := run([]string{"lookup"}, ""); code != 2 {
		t.Errorf("lookup missing arg = %d, want 2", code)
	}
	if code, _, _ := run([]string{"lookup", "xyzzyplugh"}, ""); code != 1 {
		t.Errorf("lookup unknown = %d, want 1", code)
	}

	// Paradigm: noun, adjective (ALL genders), verb (default + ALL + no-match), JSON, errors
	if code, out, _ := run([]string{"paradigm", "dominus"}, ""); code != 0 || !strings.Contains(out, "Nominative") || !strings.Contains(out, "domini") {
		t.Errorf("paradigm dominus = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"paradigm", "--gender", "ALL", "magnus"}, ""); code != 0 || !strings.Contains(out, "[Feminine]") || !strings.Contains(out, "[Neuter]") {
		t.Errorf("paradigm magnus ALL = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"paradigm", "--tense", "PRES", "--mood", "SUB", "--voice", "PASSIVE", "sanctificetur"}, ""); code != 0 || !strings.Contains(out, "sanctificetur") {
		t.Errorf("paradigm sanctificetur = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"paradigm", "--tense", "FUT", "--mood", "SUB", "sanctificetur"}, ""); code != 0 || !strings.Contains(out, "No matching verb table") {
		t.Errorf("paradigm no-match = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"paradigm", "--json", "panem"}, ""); code != 0 || !strings.Contains(out, `"kind": "noun"`) {
		t.Errorf("paradigm --json = (%d, %q)", code, out)
	}
	if code, _, _ := run([]string{"paradigm"}, ""); code != 2 {
		t.Errorf("paradigm missing arg = %d, want 2", code)
	}
	if code, _, _ := run([]string{"paradigm", "et"}, ""); code != 1 {
		t.Errorf("paradigm indeclinable = %d, want 1", code)
	}

	// Translate: inline args, --interlinear, --json, stdin, empty stdin
	if code, out, _ := run([]string{"translate", "--interlinear", "In principio creavit Deus caelum et terram."}, ""); code != 0 || !strings.Contains(out, "Word-by-Word Breakdown:") {
		t.Errorf("translate interlinear = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"translate", "--to", "la", "--interlinear", "The Lord is good."}, ""); code != 0 || !strings.Contains(out, "Approximate Latin") || !strings.Contains(out, "(no article)") {
		t.Errorf("translate --to la interlinear = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"translate", "--to", "la", "--json", "Peace and love"}, ""); code != 0 || !strings.Contains(out, `"word_count": 3`) {
		t.Errorf("translate --to la json = (%d, %q)", code, out)
	}
	if code, _, _ := run([]string{"translate", "--to", "fr", "Peace"}, ""); code != 2 {
		t.Errorf("translate invalid --to = %d, want 2", code)
	}
	if code, out, _ := run([]string{"translate", "--json", "Pater noster"}, ""); code != 0 || !strings.Contains(out, `"word_count": 2`) {
		t.Errorf("translate json = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"translate", "-"}, "Ave Maria, gratia plena."); code != 0 || !strings.Contains(out, "Approximate English") {
		t.Errorf("translate stdin = (%d, %q)", code, out)
	}
	if code, _, _ := run([]string{"translate"}, "   "); code != 2 {
		t.Errorf("translate empty stdin = %d, want 2", code)
	}

	// English -> Latin CLI commands
	if code, out, _ := run([]string{"english", "love"}, ""); code != 0 || !strings.Contains(out, "English: love") || !strings.Contains(out, "POS:") {
		t.Errorf("english love = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"en", "--pos", "V", "love"}, ""); code != 0 || !strings.Contains(out, "amo") {
		t.Errorf("en --pos V love = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"english", "--json", "bread"}, ""); code != 0 || !strings.Contains(out, `"found": true`) {
		t.Errorf("english --json bread = (%d, %q)", code, out)
	}
	if code, out, _ := run([]string{"lookup", "--en", "--pos", "N", "bread"}, ""); code != 0 || !strings.Contains(out, "panis") {
		t.Errorf("lookup --en bread = (%d, %q)", code, out)
	}
	if code, _, _ := run([]string{"english", "xyzzyplughnonexistent"}, ""); code != 1 {
		t.Errorf("english unknown = %d, want 1", code)
	}
	if code, _, _ := run([]string{"english"}, ""); code != 2 {
		t.Errorf("english missing arg = %d, want 2", code)
	}
	if code, _, _ := run([]string{"english", "--badflag"}, ""); code != 2 {
		t.Errorf("english bad flag = %d, want 2", code)
	}

	// REPL interactive session
	replIn := "dominus\n:e bread\n:el The Lord is good\n:p panem\n:t Pater noster\nAve Maria\n\nquit\n"
	if code, out, _ := run([]string{"repl"}, replIn); code != 0 || !strings.Contains(out, "Word: dominus") || !strings.Contains(out, "English: bread") || !strings.Contains(out, "Approximate Latin") || !strings.Contains(out, "Nominative") || !strings.Contains(out, "Approximate English") {
		t.Errorf("repl = (%d, %q)", code, out)
	}

	// Unknown command / bad flags
	if code, _, _ := run([]string{"boguscmd", "extra"}, ""); code != 2 {
		t.Errorf("unknown command = %d, want 2", code)
	}
	if code, _, _ := run([]string{"stats", "--badflag"}, ""); code != 2 {
		t.Errorf("stats bad flag = %d, want 2", code)
	}
	if code, _, _ := run([]string{"lookup", "--badflag"}, ""); code != 2 {
		t.Errorf("lookup bad flag = %d, want 2", code)
	}
	if code, _, _ := run([]string{"paradigm", "--badflag"}, ""); code != 2 {
		t.Errorf("paradigm bad flag = %d, want 2", code)
	}
	if code, _, _ := run([]string{"translate", "--badflag"}, ""); code != 2 {
		t.Errorf("translate bad flag = %d, want 2", code)
	}
}
