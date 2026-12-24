package app

import (
	"context"
	"testing"

	"latintranslator/internal/whitaker"
)

func TestAppServiceMethods(t *testing.T) {
	eng, err := whitaker.NewDefault()
	if err != nil {
		t.Fatalf("NewDefault failed: %v", err)
	}

	a := New(eng)
	a.Startup(context.Background())

	st := a.Stats()
	if st["entries"] < 35000 {
		t.Fatalf("Stats entries = %d", st["entries"])
	}

	samples := a.SampleTexts()
	if len(samples) < 4 {
		t.Fatalf("SampleTexts len = %d", len(samples))
	}

	wa := a.LookupWord("sanctificetur")
	if !wa.Found || len(wa.Matches) == 0 {
		t.Fatalf("LookupWord(sanctificetur) not found")
	}

	p, err := a.GetParadigmForWord("dominus")
	if err != nil || p.Kind != "noun" {
		t.Fatalf("GetParadigmForWord(dominus) = (%+v, %v)", p, err)
	}

	p2, err := a.GetParadigmForEntry(p.EntryID)
	if err != nil || p2.Lemma != p.Lemma {
		t.Fatalf("GetParadigmForEntry(%d) = (%+v, %v)", p.EntryID, p2, err)
	}

	tr := a.TranslateParagraph("Pater noster, qui es in caelis.")
	if tr.WordCount != 6 || tr.Matched < 5 {
		t.Fatalf("TranslateParagraph unexpected: %d/%d", tr.Matched, tr.WordCount)
	}

	el := a.LookupEnglish("bread", "N")
	if !el.Found || len(el.Matches) == 0 {
		t.Fatalf("LookupEnglish(bread, N) not found")
	}

	etr := a.TranslateEnglishToLatin("The Lord is my light.")
	if etr.WordCount != 5 || etr.Matched < 4 {
		t.Fatalf("TranslateEnglishToLatin unexpected: %d/%d", etr.Matched, etr.WordCount)
	}
}
