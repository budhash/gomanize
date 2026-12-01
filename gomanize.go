// Package gomanize transliterates Hindi and experimental Bengali text into
// readable Latin script, using a rule-based engine with optional language-specific learned components
// (a schwa classifier, an attested-spelling lexicon, and, for Hindi, a
// character-LM re-ranker). It targets colloquial, diacritic-free romanization of the kind
// used for song lyrics.
//
// Basic use:
//
//	g, err := gomanize.New("hindi")
//	out := g.Translit("नमस्ते दुनिया") // "namaste duniya"
//
// A Gomanize instance is safe for concurrent Translit and TranslitDebug calls,
// including with Options.Debug set (debug traces are collected per call).
// SetOptions and runtime rule toggling (DisableRule/EnableRule) mutate instance
// state and must not run concurrently with other calls on the same instance.
// TranslitDebug returns nil debug info when the Lexicon or Rerank options
// short-circuit the rule pipeline.
package gomanize

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/budhash/gomanize/core"
	"github.com/budhash/gomanize/lang/bengali"
	hindiLang "github.com/budhash/gomanize/lang/hindi"
	"github.com/budhash/gomanize/scheme/colloquial"
)

// Options configures transliteration behavior.
// Use NewOptions() to get defaults, then modify as needed.
type Options = core.Options

// EngineOption configures engine creation.
type EngineOption = core.EngineOption

// WithDisabledRules returns an option that disables rules matching the given patterns.
// Patterns can be exact names or glob patterns (e.g., "schwa.*", "vowel.long-aa.*").
var WithDisabledRules = core.WithDisabledRules

// WithEnabledRules returns an option that enables rules matching the given patterns.
// Useful for enabling rules that are disabled by default.
var WithEnabledRules = core.WithEnabledRules

// RuleStatus represents a rule and its current enabled/disabled state.
type RuleStatus = core.RuleStatus

// NewOptions returns Options with default values.
func NewOptions() Options {
	return core.DefaultOptions()
}

// DebugInfo contains debugging information from transliteration.
type DebugInfo = core.DebugInfo

type Romanizer interface {
	Name() string
	Transliterate(word string) string
	TransliterateWithOptions(word string, opts Options) string
	TransliterateDebug(word string, opts Options) (string, *DebugInfo)
	Info()
}

// ExtendedRomanizer extends Romanizer with rule management capabilities.
type ExtendedRomanizer interface {
	Romanizer
	// ListRules returns all rules with their enabled/disabled status.
	// If pattern is empty, returns all rules.
	ListRules(pattern string) []RuleStatus
	// DisableRule disables rules matching the given pattern.
	DisableRule(pattern string) int
	// EnableRule enables rules matching the given pattern.
	EnableRule(pattern string) int
}

type Gomanize struct {
	romanizer Romanizer
	options   Options
}

// New creates a Gomanize instance with default options.
func New(language string) (*Gomanize, error) {
	return NewWithOptions(language, NewOptions())
}

// ValidateOptions reports whether opts requests a component or style the
// language does not provide: Rerank needs a language reranker (Hindi has one;
// Bengali does not), and the ChhAspirated and SibilantS spelling styles are
// Bengali only (Hindi rejects them rather than silently ignoring them).
// Unsupported languages are left to NewWithOptions to report.
func ValidateOptions(language string, opts Options) error {
	l := strings.ToLower(language)
	lang, ok := languageByName(l)
	if !ok {
		return nil
	}
	if _, hasReranker := lang.(core.Reranker); opts.Rerank && !hasReranker {
		return fmt.Errorf("rerank is not available for %s", l)
	}
	if l != "bengali" {
		for _, style := range []struct {
			set        bool
			name, flag string
		}{{opts.ChhAspirated, "ChhAspirated", "bn-chh"}, {opts.SibilantS, "SibilantS", "bn-s"}} {
			if style.set {
				return fmt.Errorf("%s (%s) is a Bengali-only style and is not available for %s", style.flag, style.name, l)
			}
		}
	}
	return nil
}

// languageByName maps a lower-case language name to its implementation.
func languageByName(name string) (core.Language, bool) {
	switch name {
	case "bengali":
		return bengali.Bengali{}, true
	case "hindi":
		return hindiLang.Hindi{}, true
	}
	return nil, false
}

// NewWithOptions creates a Gomanize instance with custom options. Options that
// ValidateOptions rejects are an error.
func NewWithOptions(language string, opts Options, engineOpts ...EngineOption) (*Gomanize, error) {
	if err := ValidateOptions(language, opts); err != nil {
		return nil, err
	}
	l := strings.ToLower(language)

	lang, ok := languageByName(l)
	if !ok {
		return nil, fmt.Errorf("language not supported : %s", l)
	}
	engine := core.NewEngine(lang, colloquial.Colloquial{}, engineOpts...)
	romanizer := &coreEngineAdapter{name: l, engine: engine}

	return &Gomanize{romanizer: romanizer, options: opts}, nil
}

// SetOptions updates the options for this instance. It does not validate
// opts: the engine ignores Rerank for a language without a reranker
// (Bengali), and Hindi ignores the Bengali-only ChhAspirated and SibilantS.
// Callers that accept untrusted options should check them with
// ValidateOptions first.
func (g *Gomanize) SetOptions(opts Options) {
	g.options = opts
}

// GetOptions returns the current options.
func (g *Gomanize) GetOptions() Options {
	return g.options
}

func (g Gomanize) Test() {
	g.romanizer.Info()
}

// Translit transliterates text using the configured options. Words are
// segmented on ALL whitespace (spaces, tabs, newlines) AND punctuation — both
// preserved verbatim — so multi-line input romanizes line by line and attached
// punctuation (danda: "जीत।") no longer defeats word-final rules. Devanagari
// combining marks (matras, halant, nukta) are marks, not punctuation, so words
// are never split internally.
func (g Gomanize) Translit(sentence string) string {
	var sb strings.Builder
	start := -1
	flush := func(end int) {
		if start >= 0 {
			sb.WriteString(g.romanizer.TransliterateWithOptions(sentence[start:end], g.options))
			start = -1
		}
	}
	for i, r := range sentence {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			flush(i)
			sb.WriteRune(r)
		} else if start < 0 {
			start = i
		}
	}
	flush(len(sentence))
	return sb.String()
}

// TranslitDebug transliterates a single word and returns debug information.
// It does not split text into words: pass one word (multi-word input is treated
// as one word and can differ from Translit's output).
func (g Gomanize) TranslitDebug(word string) (string, *DebugInfo) {
	return g.romanizer.TransliterateDebug(word, g.options)
}

// ListRules returns all rules with their enabled/disabled status.
// If pattern is empty, returns all rules. Supports glob patterns (e.g., "schwa.*").
// Returns nil if the romanizer doesn't support rule listing.
func (g *Gomanize) ListRules(pattern string) []RuleStatus {
	if ext, ok := g.romanizer.(ExtendedRomanizer); ok {
		return ext.ListRules(pattern)
	}
	return nil
}

// DisableRule disables rules matching the given pattern.
// Returns the number of rules disabled, or 0 if not supported.
func (g *Gomanize) DisableRule(pattern string) int {
	if ext, ok := g.romanizer.(ExtendedRomanizer); ok {
		return ext.DisableRule(pattern)
	}
	return 0
}

// EnableRule enables rules matching the given pattern.
// Returns the number of rules enabled, or 0 if not supported.
func (g *Gomanize) EnableRule(pattern string) int {
	if ext, ok := g.romanizer.(ExtendedRomanizer); ok {
		return ext.EnableRule(pattern)
	}
	return 0
}

// coreEngineAdapter adapts a core.Engine to the Romanizer interface.
type coreEngineAdapter struct {
	name   string
	engine *core.Engine
}

func (a *coreEngineAdapter) Name() string {
	return a.name
}

func (a *coreEngineAdapter) Transliterate(word string) string {
	return a.engine.Transliterate(word)
}

func (a *coreEngineAdapter) TransliterateWithOptions(word string, opts Options) string {
	return a.engine.TransliterateWithOptions(word, opts)
}

func (a *coreEngineAdapter) TransliterateDebug(word string, opts Options) (string, *DebugInfo) {
	return a.engine.TransliterateDebug(word, opts)
}

func (a *coreEngineAdapter) Info() {
	fmt.Printf("Romanizer: %s (new architecture)\n", a.name)
	fmt.Printf("Language: %s\n", a.engine.Language().Name())
	fmt.Printf("Scheme: %s\n", a.engine.Scheme().Name())
}

func (a *coreEngineAdapter) ListRules(pattern string) []RuleStatus {
	return a.engine.RuleEngine().ListRules(pattern)
}

func (a *coreEngineAdapter) DisableRule(pattern string) int {
	return a.engine.RuleEngine().DisableRule(pattern)
}

func (a *coreEngineAdapter) EnableRule(pattern string) int {
	return a.engine.RuleEngine().EnableRule(pattern)
}
