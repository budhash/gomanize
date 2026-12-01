package benchmark

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"

	gomanize "github.com/budhash/gomanize"
)

// bnPinnedModel pins the opt-in vowel model's train/dev outputs (strict,
// match-any, words changed vs B1, digest of every model output). The relative
// dev guard below cannot see a degraded model that still beats B1. A change to
// the model or the rules it composes with must update this deliberately.
var bnPinnedModel = map[string]struct {
	strict, any, changed int
	digest               string
}{
	// T-0128 (2026-11-30) ছ → ch default; was train 9292/15846/5051 and dev
	// 914/1590/567 (docs/reviews/2026-11-30-bengali-conventions.md). Before that,
	// T-0121 (2026-10-21) halant-cluster retrain; was train 9238/15656/3219 and
	// dev 909/1577/393 (docs/reviews/2026-10-21-bengali-vowel-conjuncts.md).
	"train": {9484, 16037, 5051, "11d3f36a17f71f0b3e139c80ccd67950e7bb9e5aac81d41bdc01bce6456af29e"},
	"dev":   {939, 1617, 567, "87ea3bdef0a037012532ebbfc3c12e9d1619e1d4d321ce618c3a0296a43828bc"},
}

func TestBengaliVowelModel(t *testing.T) {
	splits := []string{"train", "dev"}
	if os.Getenv("BENGALI_MODEL_REPORT_TEST") == "1" {
		splits = append(splits, "test")
	}
	baseline, _ := gomanize.New("bengali")
	model, _ := gomanize.NewWithOptions("bengali", gomanize.Options{SchwaModel: true})
	for _, split := range splits {
		var a, b bnCounts
		changed := 0
		digest := sha256.New()
		for _, word := range loadBengali(t, split)[split] {
			before, after := baseline.Translit(word.native), model.Translit(word.native)
			fmt.Fprintf(digest, "%s\t%s\n", word.native, after)
			a.add(before, word.refs)
			b.add(after, word.refs)
			if before != after {
				changed++
			}
		}
		if split == "dev" && (b.any <= a.any || b.strict < a.strict || b.minCER >= a.minCER) {
			t.Fatalf("vowel model failed dev gate: any must improve, strict cannot regress, CER must improve")
		}
		if pin, ok := bnPinnedModel[split]; ok {
			got := fmt.Sprintf("%x", digest.Sum(nil))
			if b.strict != pin.strict || b.any != pin.any || changed != pin.changed || got != pin.digest {
				t.Errorf("%s vowel model output changed: strict=%d any=%d changed=%d digest=%s; pinned %d/%d/%d %s (update bnPinnedModel deliberately and report the delta)", split, b.strict, b.any, changed, got, pin.strict, pin.any, pin.changed, pin.digest)
			}
		}
		t.Logf("%s words=%d B1 strict=%d any=%d CER=%.8f model strict=%d any=%d CER=%.8f changed=%d", split, a.words, a.strict, a.any, a.minCER/float64(a.words), b.strict, b.any, b.minCER/float64(b.words), changed)
	}
}
