package webdemo

import (
	"testing"

	"github.com/budhash/gomanize"
)

// getters maps each flag to the Options field it must control. Every flag in
// FlagNames must appear here, so a new flag without a wired-up field fails the
// completeness check below rather than silently no-opping in the browser.
var getters = map[string]func(gomanize.Options) bool{
	FlagLongVowels:      func(o gomanize.Options) bool { return o.LongVowels },
	FlagSimpleNasals:    func(o gomanize.Options) bool { return o.SimpleNasals },
	FlagKeepMedialSchwa: func(o gomanize.Options) bool { return o.KeepMedialSchwa },
	FlagSchwaModel:      func(o gomanize.Options) bool { return o.SchwaModel },
	FlagLexicon:         func(o gomanize.Options) bool { return o.Lexicon },
	FlagRerank:          func(o gomanize.Options) bool { return o.Rerank },
	FlagBnChh:           func(o gomanize.Options) bool { return o.ChhAspirated },
	FlagBnS:             func(o gomanize.Options) bool { return o.SibilantS },
}

func TestOptionsDefaultsAllFalse(t *testing.T) {
	o := Options(nil)
	for name, get := range getters {
		if get(o) {
			t.Errorf("empty flags: %q should be false, got true", name)
		}
	}
}

func TestOptionsEachFlagSetsOnlyItsField(t *testing.T) {
	for _, flag := range FlagNames() {
		o := Options(map[string]bool{flag: true})
		for name, get := range getters {
			want := name == flag
			if got := get(o); got != want {
				t.Errorf("setting %q: field %q = %v, want %v", flag, name, got, want)
			}
		}
	}
}

func TestFlagNamesCoversEveryGetter(t *testing.T) {
	if len(FlagNames()) != len(getters) {
		t.Fatalf("FlagNames has %d entries, test wires %d fields — keep them in sync",
			len(FlagNames()), len(getters))
	}
	for _, flag := range FlagNames() {
		if _, ok := getters[flag]; !ok {
			t.Errorf("FlagNames includes %q with no field wired in the test", flag)
		}
	}
}

func TestOptionsIgnoresUnknownFlags(t *testing.T) {
	o := Options(map[string]bool{"notARealFlag": true})
	if o != (Options(nil)) {
		t.Errorf("unknown flag changed options: %+v", o)
	}
}

// The WASM glue validates the mapped options per language before translating,
// so rerank with Bengali, and the Bengali-only styles with Hindi, surface as
// errors rather than silent no-ops.
func TestOptionsValidatedPerLanguage(t *testing.T) {
	bengaliOnly := map[string]bool{FlagBnChh: true, FlagBnS: true}
	for _, flag := range FlagNames() {
		o := Options(map[string]bool{flag: true})
		if err := gomanize.ValidateOptions("hindi", o); (err != nil) != bengaliOnly[flag] {
			t.Errorf("hindi %q: err = %v", flag, err)
		}
		err := gomanize.ValidateOptions("bengali", o)
		if (err != nil) != (flag == FlagRerank) {
			t.Errorf("bengali %q: err = %v", flag, err)
		}
	}
}

// The style flags reach the Bengali engine: each changes a word's output.
func TestBengaliStyleFlagsChangeOutput(t *testing.T) {
	for flag, tc := range map[string]struct{ word, plain, styled string }{
		FlagBnChh: {"আছে", "ache", "achhe"},
		FlagBnS:   {"সোনার", "shonar", "sonar"},
	} {
		g, err := gomanize.NewWithOptions("bengali", Options(nil))
		if err != nil {
			t.Fatal(err)
		}
		if got := g.Translit(tc.word); got != tc.plain {
			t.Errorf("%s default: %q != %q", tc.word, got, tc.plain)
		}
		g.SetOptions(Options(map[string]bool{flag: true}))
		if got := g.Translit(tc.word); got != tc.styled {
			t.Errorf("%s with %s: %q != %q", tc.word, flag, got, tc.styled)
		}
	}
}
