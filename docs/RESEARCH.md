# Research Background

Why Hindi romanization is a hard problem, how it is evaluated,
what data it stands on, and what the experiments actually showed — including the
negative results. Primary sources for every claim are the dated decision records
in [`reviews/`](reviews/).

---

## 1. The problem: romanization has no single ground truth

Devanagari→Roman transliteration is **many-to-one**. Real people validly write
जनता as *janata*, *janta*, or *janataa*; नहीं as *nahin* or *nahi*; में as *mein*
or *me*. Concretely, in the Dakshina lexicon **49%** of common Hindi words carry more than one human-attested romanization
(avg 1.64 variants, max 5).

Two consequences follow:

1. **Scoring against a single gold string under-counts correctness.** Half of an
   engine's "errors" can be benchmark artifacts — valid spellings that happen to
   differ from the one reference kept.
2. **There is a floor on achievable agreement.** In Dakshina's own round-trip
   validation, humans re-transcribing romanized text disagreed with the original
   at **CER ≈ 0.054** (Roark et al. 2020). No system can meaningfully beat the
   rate at which humans disagree with themselves. Even neural SOTA tops out at
   60–72% single-reference top-1 on Hindi (IndicXlit 60.5%; GPT-4.5 70.7%).

The second hard sub-problem is **schwa deletion**: Hindi orthography implies an
inherent 'a' after every consonant, but spoken Hindi deletes many of them
(जनता → *janta*, not *janata*), governed by phonotactics, morphology, and
lexical convention. The literature's verdict:

| Approach | Per-schwa accuracy | Source |
|---|---|---|
| Hand-written rules (Narasimhan et al. 2004) | ~89% | IJST 7(4) |
| Prosodic rules (Tyson & Nagar 2009) | 86–94% | IJST 12(1) |
| Wiktionary's rule module (best rule system) | 94.2% | Arora et al. 2020 |
| **Gradient-boosted trees, ±5-char window** | **98.0%** | Arora, Gessler & Schneider, ACL 2020 |

The residual 3–4 points between the best rules and the learned classifier are
loanwords, compounds, and morphology — information surface rules cannot see.
This is the empirical basis for gomanize's architecture: rules to their ceiling,
then small learned components for the lexical gap.

## 2. Evaluation methodology

### Metrics
- **Strict top-1 (pure)** — exact match against one reference, no overrides.
  Deliberately harsh; used as the CI regression gate (floor: 85%).
- **Match-any-attested-variant** — correct if the output equals *any* human-
  attested romanization of the word. The headline metric, and the field standard
  (NEWS shared tasks; Kirov et al., *Computational Linguistics* 2024).
- **CER / minCER** — normalized edit distance (against the nearest attested
  variant). Credits near-misses; comparable to the ≈0.054 human floor.
- **Token-weighted** — words weighted by corpus frequency, so common words count
  proportionally to real usage. Used for the lexicon's production value.

### Honesty rules (enforced in code and process)
1. **Overrides are not accuracy.** `override_hi.csv` is an exception list; the
   historical "90.1%" headline was 86.1% pure + 53 hand-edited answers. Pure and
   match-any are what get reported; CI gates on pure.
2. **Contamination discipline.** Hindi learned artifacts (schwa tree, lexicon,
   n-gram LM) train on the Dakshina **train** split only. Dakshina's splits are
   type-disjoint (0 shared words), so held-out results are genuine
   generalization. The lexicon coverage test *asserts* 0% held-out coverage.
   Bengali B2 uses the Google pronunciation lexicon for phonological learning
   and Dakshina train for spelling/roman n-grams, through the frozen
   [training partitions](../training/data/bengali/README.md). Both training
   sources exclude all normalized Dakshina and Google held-out word types and
   their khanda-ta / malformed-আ spelling variants (schema 2). Bengali results
   are in §4.
3. **Benchmarks are never training/mining sources.** COMI-LINGUA overlap may
   estimate a miner's precision, never feed the lexicon.
4. **Every proposed change is measured before shipping**, and negative results
   are recorded (see §5).

## 3. Datasets

| Dataset | Size (as used) | License | Role |
|---|---|---|---|
| [Dakshina](https://github.com/google-research-datasets/dakshina) (Google, 2020; repo archived 2026) | 53K rows; 25K/2.5K/2.5K disjoint splits with attestation counts | CC BY-SA 4.0 | Curated benchmark (1,330 high-attestation words), multi-reference variant sets, held-out test, and the sole training source for Hindi learned components |
| [Aksharantar test set](https://huggingface.co/datasets/ai4bharat/Aksharantar) (AI4Bharat, 2022) | 10,112 human-annotated pairs; slices AK-Freq / AK-NEF / AK-NEI / Dakshina | CC-BY 4.0 | Independent human benchmark (Karya native-speaker annotators); exposes named-entity weakness and cross-dataset convention shift |
| [COMI-LINGUA](https://huggingface.co/datasets/LingoIITGN/COMI-LINGUA) MT split (IIT-GN, EMNLP Findings 2025) | 9,606 word types / 152K token occurrences extracted from expert-annotated parallel Devanagari↔Roman sentences | CC-BY 4.0 | *Naturally-typed* colloquial Hindi — the closest proxy to song lyrics; token-weighted scoring |
| [Shabd](https://osf.io/xfbhd/) (psycholinguistic DB, 1.4B-token corpus) | Top-15K Devanagari words by frequency | CC0 | Frequency weighting; lexicon ranking; token-coverage estimation |
| Lyrics gold seed (in-repo) | 43 lines: Kabir, Rahim, Meera, Vande Mataram, Sarfaroshi, Raghupati, Jana Gana Mana | Public domain (life+60, India); maintainer-attested romanizations | Line-level evaluation of the primary use case through the sentence API |
| Aksharantar bulk (`aksharantar_hi.csv`) | 357K machine-mined rows | CC-BY/CC0 | Bulk smoke test + override-miner source (NOT gold — ~93% mining precision upstream) |
| Dakshina `bn` (Bengali) | 25K/2.5K/2.5K word types, ~3.8 references per word | CC BY-SA 4.0 | Bengali benchmark (dev selection, test reported once) and training source for the Bengali lexicon (and the retired selector) |
| [Google Bengali pronunciation lexicon](https://github.com/googlei18n/language-resources/tree/master/bn) | ~65K entries; frozen 55,097 / 3,184 / 3,023 train/dev/test types | CC BY 4.0 | Training source for the Bengali vowel model (train partition only) |
| [Aksharantar `ben` test](https://huggingface.co/datasets/ai4bharat/Aksharantar) | 7,134 word types | CC-BY 4.0 | External Bengali evaluation; **contains the Dakshina test vocabulary**, so it is reported as full and unseen slices, not as independent confirmation |
| [BanglaTLit](https://aclanthology.org/2024.findings-emnlp.859.pdf) official test split | 2,500 sentences | MIT | Sentence-level Bengali evaluation only; the upstream train file contains every dev/test pair and is never imported |
| Bengali lyrics pilot (Wikisource, 1913 *Gitanjali*) | 4 songs, 82 lines | Poems public domain; transcription CC BY-SA 4.0 | Line-level Bengali evaluation; references are **assistant-drafted and unreviewed** pending attestation (T-0068) |

Data pipelines are reproducible: `tools/build_*.py`, `tools/train_ngram.py`,
`tools/schwa/train.py` regenerate every derived artifact from sources.

A survey (Sept 2026) found no aligned Devanagari-Roman song-lyrics dataset;
modern film lyrics are copyrighted. The in-repo public-domain seed is a partial
substitute; expansion paths are
Giitaayan (ITRANS, deterministic conversion) for Devanagari and LyricsTranslate
for human romanizations, kept out-of-repo for copyright reasons.

## 4. Results

### Headline (curated Dakshina, 1,330 words)

| Metric | Score |
|---|---|
| Match-any + `--rerank` | **94.8%** |
| Match-any, default rules | 92.9% |
| Strict top-1, pure (CI gate ≥85%) | 86.2% |
| Mean minCER | 0.0114 (human floor ≈ 0.054) |

### Generalization & real-world

| Benchmark | Default rules | Best configuration |
|---|---|---|
| Held-out Dakshina test (2,500 unseen words) | 69.3% | **70.7%** (`--rerank`), minCER 0.0963 |
| COMI-LINGUA, token-weighted | 79.9% | **86.6%** (`--lexicon`) |
| Frequency-weighted (Shabd ∩ gold, 9,987 words) | 82.8% | **97.4%** (`--lexicon`; largely in-sample — gold is mostly the train split the lexicon is built from) |
| Lyrics gold, mean line CER | 0.0492 | **0.0394** (`--lexicon`); 0.0476 (`--rerank`) |
| Aksharantar AK-NEI (Indian names) | 43.5% | 51.3% (`--lexicon`) |
| Aksharantar AK-Freq | 43.0% | — (convention shift, see below) |

### Learned-component numbers
- **Schwa classifier**: CART tree trained on 24,473 force-aligned schwa
  instances (56.7% deletion rate ≈ Arora's McGregor 52.9%); **90.67% per-schwa
  on the disjoint test split** (majority baseline 58.65%); word-level it ties/
  slightly beats the eight hand-written schwa rules — evidence those rules are
  near-optimal.
- **Lexicon**: 8,367 entries (best train spelling, attestation-gated), **71.7%
  token coverage**; COMI-LINGUA +6.7 points, AK-NEI +7.8 points, lyrics line CER
  0.0492 → 0.0394;
  provably 0% held-out type coverage (by split design).
- **Re-ranker**: char 4-gram LM (31K grams) over {rules, schwa-model}
  candidates; improved all three benchmarks it was measured on — held-out,
  curated multi-reference, lyrics CER (ablation in §5).

### Cross-dataset convention shift (why AK-Freq is "only" 43.0%)
Aksharantar's annotators systematically prefer doubled vowels
(*atyaachaarapoorn*) where Dakshina's curated set prefers single
(*atyacharpurn*); ~29% of AK-Freq failures are pure aa/ee/oo/v-w convention
differences, and the re-included Dakshina slice scores 69.1% — matching the project's own
held-out 69.3% and validating the harness. Romanization conventions differ
**between annotation efforts**, not just between annotators. For scale:
IndicXlit — an 11M-parameter transformer trained on Aksharantar itself —
reports ~52% top-1 in this direction.

### Known limitations

- **Vowel-length spelling** (ee/oo vs i/u, aa vs a) is a lexical convention, not
  rule-governed; roughly half of remaining errors are this class. Positional
  rules for it measured net-negative and were rejected (§5).
- **Named entities and loanwords** are weak without `--lexicon` — names have
  conventional spellings no phonetic rule can produce (दीक्षित → *dixit*).
- **Convention differs between annotation efforts**, so scores against corpora
  with other conventions (e.g. Aksharantar's frequent-word slice) are
  substantially lower than against Dakshina-style references (see above).

### Bengali (experimental)

Bengali is scored on its own Dakshina `bn` splits (dev for selection, test
reported once after selection); its references average about 3.7 variants per
held-out word versus Hindi's 1.8, so match-any is not comparable across the two
languages. Stage records are linked below.

#### B0 measurement

The experimental Bengali baseline and split-specific metrics are recorded in
[the B0 report](reviews/2026-10-04-bengali-b0-baseline.md). Bengali Dakshina v1.0
fixtures retain all references/votes under CC BY-SA 4.0 with member and fixture
hashes in `benchmark/data/bengali/manifest.json`. Train/dev support exploratory
style/attestation histograms; test remains evaluation-only. At B0 no Bengali
learned artifacts existed; later B2 components are described below. The Hindi
training policy above remains unchanged.

#### B1 evaluation contract (2026-10-04)

Before production B1 tuning, train/dev exact-anchor slot measurements support
retaining o as the operational consonant-vowel default, while independent অ
remains a convention with mixed evidence. Full dev stays primary; a secondary
subset uses max-reference-votes ≥3 and retains all references (992 dev words).
Frozen B0 outputs define a gate requiring 10% fewer word misses, 5% lower minCER,
and no strict top-1 loss on both sets. These are preregistered engineering targets,
not an estimated rule ceiling. See the [evidence, exclusions, and enforcement
contract](reviews/2026-10-04-bengali-evaluation-gate.md).

#### B1 and external sentence evaluation (2026-10-04)

B1 passes the fixed full/curated dev gates without learned components. Dakshina
match-any improves from 48.40% to 54.84% on dev (54.80% as first submitted) and from 50.08% to 56.52% on
test; test minCER improves from 0.10548 to 0.08772. The independently imported
BanglaTLit official test yields macro sentence CER 0.33149 versus B0's 0.34312,
with only 8/2,500 exact sentence matches. It is evaluation-only, imported after
rule tuning stopped. Its upstream `train` pool includes all official dev/test
pairs and is not imported as training data. The MIT license is included with
the fixture. [Results and caveats](reviews/2026-10-04-bengali-b1-results.md);
[viable source/architecture references](reference/bengali-repositories.md).

#### B2 learned components

The experimental Bengali vowel model is evaluated separately from Hindi: its
opt-in held-out Dakshina match-any is 62.76% versus B1's 56.52%, without lexicon
or overrides. [B2 report](reviews/2026-10-04-bengali-b2-vowels.md) records strict
accuracy, CER, alignment coverage, and full/unseen external results.

The optional Bengali spelling lexicon adds 8,976 isolated training spellings.
It leaves dev/test output unchanged (zero coverage); external improvements and
in-sample coverage are reported separately in the [lexicon record](reviews/2026-10-04-bengali-b2-lexicon.md).

A Bengali character-only reranker was rejected on dev: no tested margin improved
match-any while preserving strict accuracy and improving CER. The
[negative result](reviews/2026-10-04-bengali-b2-rerank.md) was reproducible from
the tools at `6e9be30~1` (removed with the selector);
Bengali runtime behavior and held-out model results remain unchanged.

A subsequent [native-conditioned selector](reviews/2026-10-04-bengali-b2-native-selector.md)
also failed the dev improvement gate: all six predeclared thresholds retained
the vowel model. Its training excludes Google training words as well as all
held-out partitions; neither rejected selector is installed in runtime.

A [cross-fitted selector with single-slot vowel alternatives](reviews/2026-10-04-bengali-b2-crossfit.md)
passes dev and improves held-out match-any from 62.76% to **63.04%** (seven
additional words out of 2,500), with improved strict accuracy and CER. It
shipped as an experimental runtime opt-in (`SchwaModel` plus `Rerank`);
[runtime validation](reviews/2026-10-05-bengali-b2-runtime.md) confirmed
wordwise parity and small Aksharantar gains, but a slight BanglaTLit sentence-CER
regression. **Retired 2026-10-13:** the selector sat at its candidate-set
ceiling and every planned rule change would invalidate it
([quality assessment](reviews/2026-10-10-bengali-quality-assessment.md)). The
Bengali profiles after the selector were rules (56.52%) and the vowel model
(62.76%, the recommended profile); `Rerank` is Hindi-only.

**Selection-round disclosure.** Dakshina dev was used across four Bengali
selection rounds (vowel model, rejected character reranker, rejected native
selector, accepted cross-fitted selector), and held-out test was reported after
each accepted stage. The 63.04% figure should be read with that forking-paths
context; the gain over the vowel model was seven words out of 2,500. The
2026-10-10 quality assessment consulted dev a fifth time (as confirmation of
train-chosen candidates); the rule bundle below selected on train only.

#### Rule bundle (T-0119, 2026-10-14)

Five convention-neutral rules from the quality assessment shipped as named,
individually disableable catalog rules: keep the final vowel after -িত/-ীত/-ৃত/-ূত
(`schwa.bengali.final-ito`) and after a bare গ র হ ন শ ষ + final ত
(`schwa.bengali.final-ta`); close the loan codas ন্ট ন্ড ঞ্জ ন্স ক্স র্স র্ক ল্ড
(`schwa.bengali.loan-coda`); no extra `o` for a final ও after a bare consonant
(`vowel.bengali.final-o`); medial ya-phala after শ/ষ/স as `y` without gemination
(`*.bengali.sibilant-ya`). The preregistered criterion was train-only: disabling a
rule alone from the bundle must lose net match-any, with paired losses at most a
quarter of wins, for both rules-only and model profiles. A sixth candidate
(ba-phala after শ/স as `w`, medial দ্ব as `db`) failed it (37 wins / 30 losses)
and was removed. Dev confirmed (rules 54.84% → 56.20%, model 61.80% → 63.08%);
test, reported once after freezing: rules **56.52% → 58.68%** match-any (strict
32.00% → 33.12%, minCER 0.0877 → 0.0837), vowel model **62.76% → 64.60%** (strict
36.56% → 37.48%, minCER 0.0764 → 0.0728). BanglaTLit macro sentence CER improves
for all four profiles (model 0.3129 → 0.3087). The vowel model (64.60%) remains
the recommended profile. [Record](reviews/2026-10-14-bengali-rule-bundle.md).

#### Vowel model on conjunct-bearing words (T-0121, 2026-10-21)

Before this change, the vowel model decided only simple words; any word with a
halant cluster fell back to the rules.

**Change.** Words with clusters of two or three inventory consonants (reph,
ya/ba/ma-phala, ক্ষ) are now eligible.

- A member before ্ has no inherent slot.
- The features and the CART (depth 10, min-leaf 20) are unchanged.
- One eligibility inventory is shared by Go and Python.
- The aligner gains consonant-only alternatives: gemination or silence for
  non-first members, ক্ষ as `kh`, and, from Google train failures, a silent ক in
  ক্ষ.
- জ্ঞ stays ineligible, because ঞ is not an inventory consonant.

**Alignment and Google accuracy.** Google train accepted types rose from 19,658
to 33,298 and slot instances from 32,580 to 59,485. Slot accuracy on Google dev
fell from 0.8558 to 0.8335. On the slots eligible before, it fell from 0.8558 to
0.8380: one tree now serves both populations.

**Selection.** The preregistered criterion was train-only: net paired match-any
> 0 against the previous model, and macro minCER not worse.

- Overall: +190 (676 wins / 486 losses); minCER 0.0710 → 0.0692.
- Newly eligible words: +352.
- Previously eligible words: −162.

**Held-out.** Dev was used once, as confirmation, and is its seventh Bengali
use: 63.08% → 63.60%, minCER 0.0748 → 0.0727. Test was reported once.

- Test: **64.60% → 64.76%** match-any (strict 37.48% → 37.52%), minCER
  **0.0728 → 0.0703**.
- The model is now eligible on 70.3% of test words, up from 39.5%.
- Newly eligible test words: 54.03% → 56.36%.
- Previously eligible test words: 68.90% → 67.48%.
- Rules-only output is byte-identical.
- BanglaTLit sentence CER worsened slightly for the model (0.3087 → 0.3094) and
  improved on the 38 all-unseen sentences.
- The gain is mostly in CER. The +13 dev words fall far short of the assessment's
  +120–160 estimate.

[Record](reviews/2026-10-21-bengali-vowel-conjuncts.md).

#### Spelling conventions (T-0128, 2026-11-30)

A [maintainer decision](reviews/2026-11-30-bengali-conventions-decision.md), not a
selection on any split: ছ is written `ch` by default (was `chh`; rule
`consonant.bengali.ch`), স stays `sh`, and the inherent vowel stays `o`. Two
opt-in styles, `ChhAspirated` (`--bn-chh`) and `SibilantS` (`--bn-s`, rule
`consonant.bengali.s-style`, which outranks `s-cluster`), select the other
conventions; they bypass the lexicon and are rejected for Hindi.

- Test, default ছ `ch`: rules **58.68% → 59.04%** match-any (strict 33.12% →
  33.28%, minCER 0.0837 → 0.0828); model **64.76% → 65.24%** (strict 37.52% →
  37.96%, minCER 0.0703 → 0.0694). Dev (its eighth Bengali use, a report only):
  rules 56.20% → 57.20%, model 63.60% → 64.68%. Train model +191 net (215 / 24).
- BanglaTLit sentence CER improved for all four profiles (model 0.3094 → 0.3034).
- Opt-in `s` style, model profile: train 70.00%, dev 71.44%, test **71.16%**
  match-any (+148 test words over the default). The `chh` style reproduces the
  pre-T-0128 lexicon-free outputs.
- 21 of the lexicon's 139 entries containing ছ spell it `chh` and now disagree
  with the rules' default; the lexicon is attested and is not restyled.
- Lyrics draft agreement fell (model 58 → 52 exact lines), because the drafts
  use `sh` and `chh`: it measures the convention change, not quality.

[Record](reviews/2026-11-30-bengali-conventions.md).

#### B3 lyrics pilot (2026-10-05)

A source-pinned pilot now covers 82 lines (71 unique) from the first four songs
of Tagore's 1913 *Gitanjali*. Its Roman references were drafted by the assistant
before prediction and are **unreviewed, not gold**. The vowel model has 52 exact
draft agreements and macro line CER 0.018427 after the T-0128 ছ → `ch` default;
the drafts write `chh`, so this fall measures the convention, not quality. It had
58 and 0.015461 after the conjunct retrain, 55 and 0.016324 after the rule bundle, and 52 and 0.017664 before that; the
since-retired selector had 52 and 0.017013. These are provisional
reference-agreement measurements, not a validated accuracy claim. The lexicon
reduces agreement on this sample. Training overlap is substantial: 142/213
native word types; only seven lines are entirely unseen by the training word
vocabularies. [Full results and limitations](reviews/2026-10-05-bengali-b3-lyrics.md);
[dataset and independent-review handoff](../benchmark/data/bengali_lyrics/README.md).
T-0068 and the B3 gold task T-0054 remain open. No runtime behavior changes.

## 5. Negative results (kept deliberately)

1. **Medial ee/oo rule** (ी→ee, ू→oo word-medially): every variant net-negative
   (match-any 92.8% → 89.0–91.2%). Medial long vowels are a ~50/50 attested
   lexical split; no positional rule can satisfy both halves.
   → `reviews/2026-09-04-h2-vowel-length-experiments.md`
2. **Broader ā→aa** (medial open syllable): 92.8% → 80.0% (भारत→*bhaarat* is
   wrong). The blanket `--long-vowels` option scores 60.4%.
3. **Unreviewed lexicon mining**: candidates mined from Aksharantar-train
   measure **43% precision** (57% with an engine-distance filter) vs
   independently-typed spellings — far below the ≥4-human-attestation bar.
   Machine-mined single sources cannot reach gold quality without human review.
   → `reviews/2026-09-05-p3-mining-and-reranker.md`
4. **Re-ranker candidate ablation**: with 4 candidate configs the re-ranker
   *drops* to 61.7% (a char LM structurally favors vowel-rich strings); with 3,
   66.0%; only with 2 individually-strong candidates does it win (70.4%).
   Candidate quality gates re-ranking.

Together these bound the design: the rule-based ceiling is real (~86% pure /
~93% match-any on this data), the remaining gap is lexical, and closing it
requires human-attested data, not more rules.

**Bengali (2026-10).** Two candidate rerankers were rejected on dev and kept as
research records, never installed in runtime (the third, cross-fitted selector
shipped and was retired on 2026-10-13; §4): a character-only n-gram reranker
(best setting +1 match-any for −1 strict and worse CER;
[record](reviews/2026-10-04-bengali-b2-rerank.md)) and an initial native-conditioned
selector (no threshold changed any output;
[record](reviews/2026-10-04-bengali-b2-native-selector.md)). In B1, dropping chandrabindu's
nasal was measured on train (+34 / −52 matches over 312 words) and not adopted;
see the [B1 record](reviews/2026-10-04-bengali-b1-results.md). The rule bundle
(T-0119) rejected ba-phala `w` / medial দ্ব `db` on its train leave-one-out
(37 wins / 30 losses on both profiles; [record](reviews/2026-10-14-bengali-rule-bundle.md)).

## 6. Key literature

- Arora, Gessler & Schneider (2020). *Supervised Grapheme-to-Phoneme Conversion
  of Orthographic Schwas in Hindi and Punjabi.* ACL.
  [aclanthology.org/2020.acl-main.696](https://aclanthology.org/2020.acl-main.696/) ·
  [code/data](https://github.com/aryamanarora/schwa-deletion)
- Roark et al. (2020). *Processing South Asian Languages Written in the Latin
  Script: the Dakshina Dataset.* LREC.
  [arXiv:2007.01176](https://arxiv.org/abs/2007.01176)
- Madhani et al. (2023). *Aksharantar: Open Indic-language Transliteration
  datasets and models.* Findings of EMNLP.
  [arXiv:2205.03018](https://arxiv.org/abs/2205.03018) ·
  [IndicXlit](https://github.com/AI4Bharat/IndicXlit)
- Kirov et al. (2024). *Context-aware Transliteration of Romanized South Asian
  Languages.* Computational Linguistics 50(2).
  [aclanthology.org/2024.cl-2.2](https://aclanthology.org/2024.cl-2.2/)
- Sheth et al. (2025). *COMI-LINGUA.* Findings of EMNLP.
  [arXiv:2503.21670](https://arxiv.org/abs/2503.21670)
- *Beyond Specialization: Benchmarking LLMs for Transliteration of Indian
  Languages* (2025). [arXiv:2505.19851](https://arxiv.org/abs/2505.19851)
- Narasimhan, Sproat & Kiraz (2004). *Schwa-deletion in Hindi TTS.* IJST 7(4).
- Choudhury & Basu (2002). *A Rule Based Schwa Deletion Algorithm for Hindi.*
- *Shabd: A psycholinguistic database for Hindi* (2021). Behavior Research
  Methods. [osf.io/xfbhd](https://osf.io/xfbhd/)

Full provenance for every number above: [`reviews/`](reviews/) (2026-09-04 onward).
