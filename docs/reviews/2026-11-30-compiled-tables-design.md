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
| Small trained network on top | CART trees: Hindi schwa (34 KB) and Bengali vowel (76 KB), 8 local features each |
| Editable plain-data records | The lexicon and override lists |

The missing piece is a **learned model that reads compiled tables**. The
Bengali vowel tree sees eight local features: the consonant, ±2 runes,
first/last, length and position. T-0121 showed one shared tree trading accuracy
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
   plus embeddings of the existing eight features. One hidden layer, 32–64
   units, three outputs (absent / `o`-default / raised), roughly 5–50K
   parameters. Inference is about 50 lines of plain Go with weights in a
   generated `.go` file. It adds no runtime dependency, so the module stays
   pure Go and WASM-safe.
3. **Edit layer: the lexicon, unchanged.** Attested spellings still win first.

Precedence, eligibility (the shared inventory) and the rules-only path stay as
they are. The model only replaces `predictVowel`.

## Things to get right

- **Determinism.**
  - The Go spec lets the compiler fuse `x*y+z` into one FMA. gc does this on
    arm64, and on amd64 only with `GOAMD64=v3`. Outputs must be identical on
    the CI host (amd64), on developer Macs (arm64) and in WASM.
  - So inference uses explicit `float32(...)` rounding on every product (or
    integer arithmetic) and a fixed summation order.
  - A test runs a frozen digest of outputs on every platform CI builds.
- **The "no neural model" stance.** [ROADMAP](../ROADMAP.md) lists "embedding a
  neural model" under *what to avoid*, to keep the engine dependency-free and
  embeddable. A pure-Go model of a few thousand weights keeps both properties.
  Even so, this is a change of stance and needs an explicit maintainer decision
  before promotion, not only a passing benchmark.
- **Memory-matched baselines** (the HN critique). The spike must separate where
  any gain comes from. It compares:
  - (a) the current tree;
  - (b) a tree with the new table features;
  - (c) the model without tables;
  - (d) the model with tables.

  Comparisons are at a similar embedded byte budget. If (b) ≈ (d), ship (b):
  it needs no new inference code.
- **Size and speed budget.** The WASM binary is 5.73 MB (1.58 MB gzipped).
  Budget: at most +300 KB raw, and Bengali model-profile throughput at least
  half of today's.

## Data: a fresh held-out set comes first

Bengali Dakshina dev has been used eight times and test reported several times,
so neither can confirm a new component.

- **Training:** Google lexicon train, plus Dakshina train for the tables. This
  follows the existing partitions and contamination rules (RESEARCH §2).
- **Model selection:** a new **validation slice carved from Dakshina train**
  with a new seed (about 2,500 word types, variant spellings excluded as in
  schema 2). It is frozen in its own manifest before any spike run, and nothing
  trains on it. The rules were selected on full train, which affects baseline
  and candidate alike; disclose it anyway.
- **Final confirmation, run once:** the **Aksharantar `ben` unseen slice**
  (6,036 types). It has never been used to select anything; it was reported
  once on 2026-10-05. It uses a different convention, so only the paired
  difference between baseline and candidate counts, not the absolute score.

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
