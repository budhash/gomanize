# Compiled tables plus a tiny model: design note (2026-11-30)

**Status:** proposal. Nothing is implemented, and the spike below is not
preregistered yet. It needs its own preregistration commit before any run.

Prompted by "weights as code" (Kim, 2026:
[site](https://weights-as-code.pages.dev/),
[code](https://github.com/Kim-Ai-gpu/wtable-lm)). In that paper, an
LLM-written program compiles a corpus into large frozen count tables. A
~103M-parameter transformer is then trained normally on top of them, and an
external store of plain records allows edits without retraining. With matched
trainable parameters it reports 11% lower perplexity. Critics noted three
things: the ~8 GB of tables needed at inference, the lack of memory-matched
baselines, and that the edit layer only matches verbatim.

## What transfers

gomanize already has this shape at small scale.

| Paper | gomanize today |
|---|---|
| LLM-written compiler of corpus → frozen tables | Hand- and LLM-written rules and symbol tables; the Hindi 4-gram table (229 KB); the attested lexicons |
| Small trained network on top | CART trees: Hindi schwa (34 KB, 6 local features) and Bengali vowel (76 KB, 8 local features) |
| Editable plain-data records | The lexicon and override lists |

The missing piece is a **learned model that reads compiled tables**. The
Bengali vowel tree sees eight local features: the consonant, one rune
before and two after, first/last, length and position. T-0121 showed one shared tree trading accuracy
between the two kinds of words it covers: newly eligible test words went from
54.0% to 56.4%, while previously eligible words fell from 68.9% to 67.5%.
Statistics a tree cannot see may fix that, such as how a cluster, ending or
suffix behaves across the whole training vocabulary.

## Proposal (Bengali inherent vowel only, first)

1. **Table compiler** (Python, offline, training data only). It counts slot
   labels conditioned on wider contexts than the tree uses:
   - character n-grams up to ±3 around the slot;
   - the akshara (syllable unit) and its cluster shape;
   - the word ending (last 1–4 runes) and suffix candidates;
   - position in the word.

   It applies backoff and pruning, with a hard size budget, and stores the
   tables as an embedded TSV or a generated Go file with a provenance hash, the
   same way the trees are stored.
2. **Tiny model.** Inputs are the table look-ups (log-count ratios per class)
   plus embeddings of the existing eight features. Log-count ratios are
   precomputed offline, so inference needs no `math.Exp` or `math.Log`. One hidden layer, 32–64
   units, three outputs (absent / `o`-default / raised), with a hard ceiling
   of 50K parameters (smaller is better). Inference is about 50 lines of plain Go with weights in a
   generated `.go` file. It adds no runtime dependency, so the module stays
   pure Go and WASM-safe.
3. **Edit layer: the lexicon, unchanged.** Attested spellings still win first.

Precedence, eligibility (the shared inventory) and the rules-only path stay as
they are. The model replaces the `vowelFeatures` + `predictVowel` pair inside
`vowelModelDecision`, because it needs wider context than the feature map.

## Things to get right

- **Determinism.**
  - The Go spec lets the compiler fuse `x*y+z` into one FMA. gc does this on
    arm64, and on amd64 only with `GOAMD64=v3`. Outputs must be identical on
    the CI host (amd64), on developer Macs (arm64) and in WASM.
  - Inference therefore wraps every product in an explicit conversion to its
    own type (`float32(x*y)`) or uses integer arithmetic, with a fixed
    summation order. A temporary variable does not stop fusion; the spec
    allows `t = x*y; r = t + z` to fuse. It calls no `math.Exp` or `math.Log`,
    which use assembly on some architectures and pure Go on others, and it
    picks the class by argmax of the logits.
  - A frozen digest of outputs is tested on amd64 (CI) and WASM (npm-test).
    CI has no arm64 runner, and arm64 is the platform that fuses by default.
    Promotion therefore also needs an arm64 CI job (e.g. `ubuntu-24.04-arm`
    or `macos-latest`) running the digest test.
- **The "no neural model" stance.** [ROADMAP](../ROADMAP.md) lists "embedding a
  neural model" under *what to avoid*, to keep the engine dependency-free and
  embeddable, and because the remaining ceiling is "mostly convention variance
  rather than error". A pure-Go model of at most 50K weights keeps the first
  two properties. On the third: the target here is the per-slot vowel class,
  which the Google lexicon labels from pronunciation, not from a romanization
  convention. The spike therefore reports Google-label slot accuracy as well
  as Dakshina match-any. If only the convention-bound metric moves, that
  supports the ROADMAP's concern. Either way this is a change of stance. It
  needs an explicit maintainer decision before promotion, not only a passing
  benchmark.
- **Memory-matched baselines** (raised in the Hacker News discussion of the paper). The spike must separate where
  any gain comes from. It compares:
  - (a) the current tree;
  - (b) a tree with the new table features;
  - (c) the model without tables;
  - (d) the model with tables.

  Comparisons are at a similar embedded byte budget. If (b) ≈ (d), ship (b):
  it needs no new inference code.
- **Size and speed budget.** The WASM binary is 5.73 MB (1.58 MB with `gzip -9`).
  Budget: at most +300 KB raw, and Bengali model-profile throughput at least
  half of today's.

## Data: a fresh held-out set comes first

Bengali Dakshina dev has been used eight times and test reported several times,
so neither can confirm a new component. Both replacement sets below have to be
built carefully, because Bengali partitions are assigned by hashing the native
word. About 84% of Dakshina train types (19,384 of 25,000) are also Google
lexicon types, and the shipped tree trains on Google train.

- **Validation slice (model selection).** About 2,500 types drawn with a new
  seed from the union of Dakshina train and Google train, excluding variant
  spellings as in schema 2. Before any spike run, the slice is removed from
  **everything** and frozen in its own manifest:
  - Google train for every tree or model, including a **retrained baseline
    (a)**. The shipped tree has seen most slice words, so it is not a fair
    baseline.
  - Dakshina train for the tables.
  - The lexicon. Validation uses the model profile without the lexicon.
- **Disclosure.** The rules (T-0119, T-0128) and the T-0121 tree changes were
  selected or tuned on full Dakshina train. Slice words may therefore flatter
  the shared rules. This affects baseline and candidate alike, but it must be
  disclosed.
- **Final confirmation, run once.** The Aksharantar `ben` slice minus **every**
  Dakshina and Google type, dev and test included. Today's "unseen" slice
  (6,036 types) excludes only training types. It still contains all 2,500
  Dakshina test words, 41 Dakshina dev words and 112 Google dev/test words.
  Removing those leaves roughly 3.4K types; the preregistration fixes the
  exact count. The 6,036-type slice was reported (never used for selection) on
  2026-10-04 and 2026-10-05. Aksharantar uses a different convention, so only
  the paired baseline-vs-candidate difference counts, not the absolute score.

## Spike, then decide

**Spike** (about 2 days, Python only, no Go):
- the table compiler;
- variants (a)–(d) trained on train;
- reports on the validation slice: paired match-any and minCER, eligibility
  strata, size and parameter count.

**Promote only if all of these hold:**
- (d) or (b) beats (a) on the validation slice by a margin fixed in the
  preregistration;
- previously eligible words do not get worse;
- it fits the size budget.

The Aksharantar unseen slice is then run once. Go inference, determinism tests,
the parity fixture and a record follow (about 2–3 more days). The same approach
could later replace Hindi's schwa tree.

**Stop and record a negative result** if (b) matches (d), or if neither beats
(a). The table compiler may still be worth keeping as a source of tree features.
