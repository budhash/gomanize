# Bengali spelling conventions: ছ `ch` default; `chh` and `s` styles (T-0128, 2026-11-30)

**Status:** shipped (experimental Bengali). This implements the maintainer's
[convention decision](2026-11-30-bengali-conventions-decision.md) (T-0117). The
conventions are a decision, **not a selection**: nothing here was fitted, tuned
or chosen on any split. The numbers below report what the decision does.

[Machine-readable record](2026-11-30-bengali-conventions.json), written by
`tools/bengali/evaluate_conventions.py` and asserted by
`tools/bengali_profiles_test.py` (`make test-bengali-profiles`). This record
supersedes the [vowel-conjunct record](2026-10-21-bengali-vowel-conjuncts.md) as
the asserted profile record.

## What changed

| Letter | Default | Opt-in style | Rule |
|---|---|---|---|
| ছ | **`ch`** (was `chh`): আছে `ache` | `Options.ChhAspirated`, CLI `--bn-chh`, npm/WASM `bnChh`: `chh` (`achhe`) | `consonant.bengali.ch` (Consonant:72) rewrites ছ unless `ChhAspirated` is set |
| স | `sh`, unchanged: সোনার `shonar` | `Options.SibilantS`, CLI `--bn-s`, npm/WASM `bnS`: `s` everywhere (`sonar`) | `consonant.bengali.s-style` (Consonant:71) |
| শ, ষ | `sh`, unchanged | unchanged by either style | |
| Inherent vowel | `o`, unchanged | `InherentVowelA` (Go API only, unchanged) | |

- **Rules.** Both are named and disableable, with `Conditional` set (`!ChhAspirated`
  and `SibilantS`; `--list-rules` shows `disabled by --bn-chh` and
  `needs --bn-s`). The ছ symbol keeps `chh`, so the `chh` style is the default
  rule declining. `s-style` outranks `s-cluster` (Consonant:70) in the exclusive
  consonant phase, so under the `s` style the `s-cluster` special case never
  fires (unit-tested by trace on স্তর). Disabling `s-style` under the style brings
  `s-cluster` back. No priority ties.
- **Gemination.** The renderer already geminates `ch` as `chch`, so চ্ছ is
  `chch` by default (ইচ্ছা `ichcha`) and `chchh` under the `chh` style.
- **Lexicon.** Both options are style options, so `Options.DefaultStyle()` is
  false and the Bengali lexicon is bypassed. A requested style is never
  overridden by an attested spelling in the other convention (tested: সোনার with
  `Lexicon` + `ChhAspirated` gives the rules' `shonar`, not the lexicon's `sonar`;
  ছবি with `Lexicon` + `SibilantS` gives `chobi`, not `chhobi`).
- **Hindi.** `ValidateOptions` (and so `NewWithOptions`, the CLI, WASM and npm)
  rejects either style for Hindi with
  `bn-chh (ChhAspirated) is a Bengali-only style and is not available for hindi`.
  This follows the precedent that rejects `Rerank` for Bengali, rather than a
  silent no-op. The Hindi engine never reads the fields, and
  `TestHindiFrozenSnapshot` (264,064 inputs × 13 profiles) is byte-identical.
  `SetOptions` does not validate, as before.
- **Surfaces.** Go API (`gomanize.Options` is `core.Options`), CLI help marked
  "(Bengali only)", the WASM bridge and `webdemo` mapping (`bnChh`, `bnS`), the
  npm JS/TS wrapper, its types and README, and a "Spelling style (Bengali)"
  group in the web demo that is shown only for Bengali.

## Definition of "before"

"Before" is the shipped engine with `consonant.bengali.ch` disabled. That is the
pre-T-0128 engine exactly: ছ renders the symbol's `chh`, and all other rules, the
vowel model and the lexicon are unchanged. The profiles test checks this:

- "before" equals the superseded vowel-conjunct record's "after" on Dakshina
  train, dev and test and on BanglaTLit;
- it reproduces the 2026-10-14 rule-bundle B1 ablation exactly;
- the T-0121 train selection is still recomputed with this rule disabled, so
  that assertion is kept, not dropped.

## Disclosure

This report is the **eighth use of Bengali dev**. Dev and test are reported
here once each, after the code was written; neither selected anything. Bengali
test has been reported before (T-0119, T-0121). Aksharantar was not run.

## Default change (ছ `ch`): before → after

Strict is the top-attested reference; minCER is the macro minimum CER. Paired is
wins / losses / net match-any against "before".

| Split | Profile | Strict | Match-any | minCER | Paired |
|---|---|---:|---:|---:|---:|
| Train | B1 | 8,268 → 8,397 | 14,370 → 14,514 (57.48% → 58.06%) | 0.08053 → 0.07942 | 167 / 23 / +144 |
| Train | Model | 9,292 → 9,484 | 15,846 → 16,037 (63.38% → 64.15%) | 0.06923 → 0.06809 | 215 / 24 / +191 |
| Train | Lexicon (in-sample) | 12,739 → 12,819 | 17,718 → 17,813 (70.87% → 71.25%) | 0.04985 → 0.04917 | 111 / 16 / +95 |
| Train | Model + lexicon (in-sample) | 13,199 → 13,307 | 18,500 → 18,614 (74.00% → 74.46%) | 0.04411 → 0.04340 | 130 / 16 / +114 |
| Dev | B1 | 791 → 808 | 1,405 → 1,430 (56.20% → 57.20%) | 0.08766 → 0.08602 | 25 / 0 / +25 |
| Dev | Model | 914 → 939 | 1,590 → 1,617 (63.60% → 64.68%) | 0.07269 → 0.07101 | 28 / 1 / +27 |
| Test | B1 | 828 → 832 | 1,467 → 1,476 (**58.68% → 59.04%**) | 0.08368 → 0.08282 | 10 / 1 / +9 |
| Test | Model | 938 → 949 | 1,619 → 1,631 (**64.76% → 65.24%**) | 0.07029 → 0.06941 | 15 / 3 / +12 |

On dev and test the lexicon profiles equal their lexicon-free counterparts (the
held-out words are excluded from the lexicon). The change touches 553 train
words (414 with the lexicon), 70 dev words and 51 test words.

The train figures match the [quality assessment](2026-10-10-bengali-quality-assessment.md)
(+187 train / +26 dev for the model on the engine of that time). Examples on
train, model profile (before → after, top reference):

- **Wins:** আচ্ছা achchha → achcha (achcha); আগাছা agachha → agacha;
  অবাঞ্ছিত obanchhito → obanchito; অল্পকিছু olpokichhu → olpokichu.
- **Losses:** most are word-initial ছ, where references keep `chh`, perhaps to
  keep ছ apart from চ: ছাপ chhap → chap, ছাত্রদের chhatroder → chatroder,
  ছুরির chhurir → churir. A few are চ্ছ words where one of several single-vote references
  used `chchh` (কচ্ছপ kochchhop → kochchop; top reference `kachchap`).

These are reported, not acted on: an initial-ছ exception would be a selection
and is outside this decision.

### BanglaTLit (2,500 sentences, one reference each)

| Profile | Exact sentences | Macro CER |
|---|---:|---:|
| B1 | 8 → 8 | 0.32727 → 0.32124 |
| Model | 10 → 10 | 0.30938 → 0.30336 |
| Lexicon | 13 → 14 | 0.29065 → 0.28546 |
| Model + lexicon | 14 → 15 | 0.27835 → 0.27316 |

## Opt-in styles (reports, not selection)

Each style is applied to every profile and paired against the **new default**.
The styles bypass the lexicon, so their lexicon columns equal the lexicon-free
ones and are omitted here. Train is the main report; dev and test are reported
once.

| Style | Split | Profile | Strict | Match-any | minCER | Paired vs default | Changed |
|---|---|---|---:|---:|---:|---:|---:|
| `s` | Train | B1 | 9,287 (37.15%) | 15,862 (63.45%) | 0.06579 | 1,534 / 186 / +1,348 | 4,702 |
| `s` | Train | Model | 10,544 (42.18%) | 17,499 (70.00%) | 0.05483 | 1,666 / 204 / +1,462 | 4,702 |
| `s` | Dev | B1 | 934 (37.36%) | 1,577 (63.08%) | 0.07009 | 170 / 23 / +147 | 494 |
| `s` | Dev | Model | 1,081 (43.24%) | 1,786 (71.44%) | 0.05541 | 194 / 25 / +169 | 494 |
| `s` | Test | B1 | 965 (38.60%) | 1,607 (64.28%) | 0.06814 | 158 / 27 / +131 | 507 |
| `s` | Test | Model | 1,090 (43.60%) | **1,779 (71.16%)** | 0.05504 | 177 / 29 / +148 | 507 |
| `chh` | Train | B1 | 8,268 (33.07%) | 14,370 (57.48%) | 0.08053 | 23 / 167 / −144 | 553 |
| `chh` | Train | Model | 9,292 (37.17%) | 15,846 (63.38%) | 0.06923 | 24 / 215 / −191 | 553 |
| `chh` | Dev | B1 | 791 (31.64%) | 1,405 (56.20%) | 0.08766 | 0 / 25 / −25 | 70 |
| `chh` | Dev | Model | 914 (36.56%) | 1,590 (63.60%) | 0.07269 | 1 / 28 / −27 | 70 |
| `chh` | Test | B1 | 828 (33.12%) | 1,467 (58.68%) | 0.08368 | 1 / 10 / −9 | 51 |
| `chh` | Test | Model | 938 (37.52%) | 1,619 (64.76%) | 0.07029 | 3 / 15 / −12 | 51 |

- The `chh` style reproduces the pre-T-0128 rendering for the lexicon-free
  profiles. The test asserts equal scores; per-word identity was checked once
  in review (0 differing outputs on train, B1 and model).
- The `s` style keeps the gain the assessment measured (+161 dev then; +169 now,
  on the current engine). The decision keeps `sh` as the default, so this gain is
  available opt-in only.

## Lexicon (attested, not restyled)

Of the 8,976 entries, 139 contain ছ. **21 of them spell ছ with `chh` and now
disagree with the rules' default**; 118 do not use `chh`. Among the 139, the
entries whose spelling equals the rules' output rose from 20 to 69 (B1) and from
21 to 105 (model). The lexicon was not changed.

## Lyrics pilot (agreement with unreviewed drafts, T-0068)

The [lyrics record](2026-10-05-bengali-b3-lyrics.json) was regenerated. The
references are assistant drafts, not gold, and they write `sh` and `chh`. The fall
in agreement therefore **measures the convention change, not quality**.

| Profile | Exact lines (of 82) | Macro line CER | Micro CER |
|---|---:|---:|---:|
| B1 | 47 → 46 | 0.019476 → 0.022443 | 0.019980 → 0.023477 |
| Model | 58 → 52 | 0.015461 → 0.018427 | 0.015984 → 0.019481 |
| Lexicon | 40 → 40 | 0.027664 → 0.030630 | 0.027972 → 0.031469 |
| Model + lexicon | 52 → 47 | 0.023068 → 0.026034 | 0.023477 → 0.026973 |

## Gates, pins and records

- **B1 dev gate** (preregistered): outcome unchanged, **passes** before and after;
  its pinned B0 baseline and fixture hashes did not change. Current B1 on
  full dev: strict 791 → 808, match-any 1,405 → 1,430 (required ≥ 1,339), wins /
  losses against B0 216 / 21 → 241 / 21. Curated dev (max votes ≥ 3): 470 / 607
  → 479 / 620 (required ≥ 590), wins 69 → 82, losses 7 → 7.
- **`bnPinnedRules`** (`benchmark/bengali_test.go`): train 8,268 / 14,370 →
  **8,397 / 14,514**; dev 791 / 1,405 → **808 / 1,430**; both digests new.
- **`bnPinnedModel`** (`benchmark/bengali_model_test.go`): train 9,292 / 15,846 /
  5,051 changed → **9,484 / 16,037 / 5,051**; dev 914 / 1,590 / 567 →
  **939 / 1,617 / 567**; both digests new. "Changed" (model vs B1) does not move,
  because ছ renders the same in both.
- **`bnPinnedLexiconTrain`** (`benchmark/bengali_lexicon_test.go`): B1-lexicon
  12,739 / 17,718 → **12,819 / 17,813**; model-lexicon 13,199 / 18,500 →
  **13,307 / 18,614**; 8,976 hits; digest new.
- **T-0119 B1 bundle ablation** (train): re-baselined, because ছ moved it. `ito`
  275 / 27 (+248) → 277 / 27 (+250) and `osuf` 78 / 7 (+71) → 81 / 7 (+74);
  `tacons`, `coda` and `yph` unchanged. Every rule still passes its criterion.
  The "before" ablation still reproduces the 2026-10-14 record exactly.
- **T-0121 train selection**: still asserted, recomputed with
  `consonant.bengali.ch` disabled (both sides of that pairing need the old ছ).
- **Hindi frozen snapshot**: byte-identical, `testdata/` untouched.
- The [vowel-conjunct record](2026-10-21-bengali-vowel-conjuncts.md) and the
  [rule-bundle record](2026-10-14-bengali-rule-bundle.md) carry history banners.

## Reproduction

```sh
python3 tools/bengali/evaluate_conventions.py
python3 tools/bengali/evaluate_lyrics.py --output docs/reviews/2026-10-05-bengali-b3-lyrics.json
make test-bengali-profiles test-bengali-b1-gate
make ci
```
