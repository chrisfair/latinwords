package app

import (
	"context"

	"latintranslator/internal/whitaker"
)

// App exposes the Go Whitaker's WORDS engine to the Wails desktop frontend.
type App struct {
	ctx    context.Context
	engine *whitaker.Engine
}

// New creates a new Wails App backed by the shared Whitaker engine.
func New(engine *whitaker.Engine) *App {
	return &App{engine: engine}
}

// Startup is called by Wails when the desktop window initializes.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
}

// LookupWord analyzes a single Latin word and returns plain-English parses.
func (a *App) LookupWord(word string) whitaker.WordAnalysis {
	return a.engine.Analyze(word)
}

// TranslateParagraph produces an approximate English rendering and word-by-word interlinear gloss.
func (a *App) TranslateParagraph(text string) whitaker.ParagraphTranslation {
	return a.engine.TranslateParagraph(text)
}

// LookupEnglish searches Whitaker entries matching an English word or phrase.
func (a *App) LookupEnglish(word, posFilter string) whitaker.EnglishLookup {
	return a.engine.LookupEnglish(word, posFilter)
}

// TranslateEnglishToLatin produces an approximate word-for-word Latin translation.
func (a *App) TranslateEnglishToLatin(text string) whitaker.EnglishTranslation {
	return a.engine.TranslateEnglishToLatin(text)
}

// GetParadigmForWord returns the full declension or conjugation for a Latin word.
func (a *App) GetParadigmForWord(word string) (whitaker.Paradigm, error) {
	return a.engine.ParadigmForWord(word)
}

// GetParadigmForEntry returns the full declension or conjugation for a DICTLINE.GEN entry ID.
func (a *App) GetParadigmForEntry(entryID int) (whitaker.Paradigm, error) {
	return a.engine.ParadigmForEntry(entryID)
}

// SampleTexts returns built-in liturgical and classical Latin sample passages.
func (a *App) SampleTexts() []whitaker.SampleText {
	return whitaker.SampleTexts()
}

// Stats returns counts of loaded Whitaker dictionary and inflection records.
func (a *App) Stats() map[string]int {
	return a.engine.Stats()
}
