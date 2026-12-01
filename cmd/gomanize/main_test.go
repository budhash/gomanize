package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	gomanize "github.com/budhash/gomanize"
)

// Exercise the actual CLI, including os.Exit, flags, stdin and file modes.
func TestCLIProcess(t *testing.T) {
	if os.Getenv("GOMANIZE_CLI_TEST_CHILD") != "1" {
		return
	}
	for i, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{os.Args[0]}, os.Args[i+1:]...)
			main()
			os.Exit(0)
		}
	}
	t.Fatal("missing argument separator")
}

func cli(t *testing.T, stdin string, args ...string) (string, string, error) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestCLIProcess$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "GOMANIZE_CLI_TEST_CHILD=1")
	cmd.Stdin = strings.NewReader(stdin)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	return out.String(), stderr.String(), err
}

func TestCLILanguage(t *testing.T) {
	for _, language := range []string{"hindi", "bengali"} {
		text := "নমস্কার, সমতা।\nनमस्ते दुनिया English 123"
		for _, learned := range []bool{false, true} {
			rerank := learned && language == "hindi"
			opts := gomanize.Options{SchwaModel: learned, Rerank: rerank, Lexicon: learned}
			g, err := gomanize.NewWithOptions(language, opts)
			if err != nil {
				t.Fatal(err)
			}
			args := []string{"--language=" + language}
			if learned {
				args = append(args, "--schwa-model", "--lexicon")
			}
			if rerank {
				args = append(args, "--rerank")
			}
			for _, stdin := range []bool{false, true} {
				a := append([]string{}, args...)
				input := ""
				if stdin {
					input = text
				} else {
					a = append(a, text)
				}
				got, stderr, err := cli(t, input, a...)
				if err != nil || stderr != "" || got != g.Translit(text)+"\n" {
					t.Fatalf("%s learned=%v stdin=%v: %q %q %v", language, learned, stdin, got, stderr, err)
				}
			}
		}
	}
	for _, args := range [][]string{{"नमस्ते दुनिया"}, {"--language", "HINDI", "नमस्ते दुनिया"}, {"--language", "bengali", "নমস্কার"}} {
		got, stderr, err := cli(t, "", args...)
		want := "namaste duniya\n"
		if args[len(args)-1] == "নমস্কার" {
			want = "nomoskar\n"
		}
		if err != nil || stderr != "" || got != want {
			t.Fatalf("%v: %q %q %v", args, got, stderr, err)
		}
	}
	for _, args := range [][]string{{"--language"}, {"--language", "--debug"}, {"--language="}, {"--language=unknown", "নমস্কার"}} {
		out, stderr, err := cli(t, "", args...)
		if err == nil || out != "" || !strings.Contains(stderr, "Error:") || !strings.Contains(stderr, "bengali") {
			t.Fatalf("invalid language %v: %q %q %v", args, out, stderr, err)
		}
	}
	// Rerank is Hindi-only; Bengali rejects it instead of silently ignoring it.
	for _, args := range [][]string{{"--language=bengali", "--rerank", "আমি"}, {"--language=bengali", "--schwa-model", "--rerank", "আমি"}} {
		if out, stderr, err := cli(t, "", args...); err == nil || out != "" || !strings.Contains(stderr, "rerank is not available for bengali") {
			t.Fatalf("%v: %q %q %v", args, out, stderr, err)
		}
	}
}

// Each learned flag must reach the engine: the word is chosen so the flag
// changes the output relative to the baseline options, and the CLI must match
// the API with the flag. Sentences where every option agrees cannot catch a
// dropped flag.
func TestCLILearnedFlagsReachEngine(t *testing.T) {
	for _, tc := range []struct {
		language, word string
		flags          []string
		opts, baseline gomanize.Options
	}{
		{"hindi", "अंतरिक्ष", []string{"--schwa-model"}, gomanize.Options{SchwaModel: true}, gomanize.Options{}},
		{"hindi", "अक्षांश", []string{"--lexicon"}, gomanize.Options{Lexicon: true}, gomanize.Options{}},
		{"hindi", "अपमानजनक", []string{"--rerank"}, gomanize.Options{Rerank: true}, gomanize.Options{}},
		// A train word with halant clusters (T-0121): only the model decides them.
		{"bengali", "প্রধানমন্ত্রী", []string{"--schwa-model"}, gomanize.Options{SchwaModel: true}, gomanize.Options{}},
		{"bengali", "বলল পথ সকল", []string{"--lexicon"}, gomanize.Options{Lexicon: true}, gomanize.Options{}},
	} {
		with, _ := gomanize.NewWithOptions(tc.language, tc.opts)
		without, _ := gomanize.NewWithOptions(tc.language, tc.baseline)
		want := with.Translit(tc.word)
		if want == without.Translit(tc.word) {
			t.Fatalf("%s %v: %q does not discriminate the flag", tc.language, tc.flags, tc.word)
		}
		args := append(append([]string{"--language=" + tc.language}, tc.flags...), tc.word)
		got, stderr, err := cli(t, "", args...)
		if err != nil || got != want+"\n" {
			t.Fatalf("%v: %q (stderr %q, err %v), want %q", args, got, stderr, err, want)
		}
	}
}

func TestCLIBengaliModes(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.txt")
	cases := filepath.Join(dir, "cases.tsv")
	for path, text := range map[string]string{input: "# comment\n\nনমস্কার\n", cases: "নমস্কার\tnomoskar\n"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--input=" + input}, "nomoskar\n"},
		{[]string{"--test=" + cases}, "Passed: 1 / 1 (100.0%)\n"},
		{[]string{"--test=" + cases, "--diff"}, ""},
		{[]string{"--debug", "নমস্কার"}, "Output: nomoskar"},
		{[]string{"--list-rules"}, "bengali."},
	} {
		out, stderr, err := cli(t, "", append([]string{"--language=bengali"}, tc.args...)...)
		if err != nil || stderr != "" || !strings.Contains(out, tc.want) {
			t.Fatalf("%v: %q %q %v", tc.args, out, stderr, err)
		}
	}
	g, _ := gomanize.NewWithOptions("bengali", gomanize.Options{}, gomanize.WithDisabledRules("*"))
	out, stderr, err := cli(t, "", "--language=bengali", "--disable-rule=*", "নমস্কার")
	if err != nil || stderr != "" || out != g.Translit("নমস্কার")+"\n" {
		t.Fatalf("rule override: %q %q %v", out, stderr, err)
	}
}

// The Bengali spelling styles (T-0128) reach the engine, match the API, are
// listed under their flag names, and are rejected for Hindi.
func TestCLIBengaliStyleFlags(t *testing.T) {
	text := "আছে সোনার"
	for _, tc := range []struct {
		flags []string
		opts  gomanize.Options
		want  string
	}{
		{nil, gomanize.Options{}, "ache shonar"},
		{[]string{"--bn-chh"}, gomanize.Options{ChhAspirated: true}, "achhe shonar"},
		{[]string{"--bn-s"}, gomanize.Options{SibilantS: true}, "ache sonar"},
		{[]string{"--bn-chh", "--bn-s", "--schwa-model", "--lexicon"}, gomanize.Options{ChhAspirated: true, SibilantS: true, SchwaModel: true, Lexicon: true}, "achhe sonar"},
	} {
		g, err := gomanize.NewWithOptions("bengali", tc.opts)
		if err != nil {
			t.Fatal(err)
		}
		if api := g.Translit(text); api != tc.want {
			t.Fatalf("API %v: %q, want %q", tc.flags, api, tc.want)
		}
		args := append(append([]string{"--language=bengali"}, tc.flags...), text)
		if got, stderr, err := cli(t, "", args...); err != nil || stderr != "" || got != tc.want+"\n" {
			t.Fatalf("%v: %q %q %v", args, got, stderr, err)
		}
	}
	for _, flag := range []string{"--bn-chh", "--bn-s"} {
		for _, args := range [][]string{{flag, "गाना"}, {"--language=hindi", flag, "गाना"}} {
			if out, stderr, err := cli(t, "", args...); err == nil || out != "" || !strings.Contains(stderr, "Bengali-only style") {
				t.Fatalf("%v: %q %q %v", args, out, stderr, err)
			}
		}
	}
	out, stderr, err := cli(t, "", "--language=bengali", "--list-rules", "consonant.bengali.*")
	if err != nil || stderr != "" || !strings.Contains(out, "[disabled by --bn-chh]") || !strings.Contains(out, "[needs --bn-s]") {
		t.Fatalf("list-rules: %q %q %v", out, stderr, err)
	}
}
