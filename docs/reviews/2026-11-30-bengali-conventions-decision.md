# Bengali spelling conventions: maintainer decision (T-0117, 2026-11-30)

**Status:** decided by the maintainer on 2026-11-30. Implementation is T-0128.
This replaces T-0118, which is skipped. T-0118 would have switched স to `s` by
default.

The [quality assessment](2026-10-10-bengali-quality-assessment.md) measured
these conventions on Dakshina, whose votes are not a house style. Lyric
romanizations use both forms; for example, "Amar Shonar Bangla" and "Amar Sonar
Bangla" are both common. These choices are a maintainer convention, not a
selection made on held-out data.

| Letter / feature | Default | Opt-in style | Evidence (2026-10-10 review, model profile) |
|---|---|---|---|
| স | `sh`, unchanged (সোনার `shonar`) | `s` everywhere, retiring the `s-cluster` special case (`sonar`) | `s` would gain +161 dev / +1,416 train words |
| ছ | **`ch`**, changed from `chh` (আছে `ache`) | `chh` (`achhe`) | `ch` gains +26 dev / +187 train words |
| Inherent vowel | `o`, unchanged (মন `mon`) | `a`: existing Go `InherentVowelA` | initial অ → `a` loses 17 train words |

## Consequences

- The default switches ছ to `ch`, so Bengali rules and model pins move once,
  deliberately. The effects on train, dev and test are reported in the T-0128
  record. Nothing is selected on dev or test.
- Keeping `sh` for স gives up the largest measured gain. That gain stays
  available through the `s` style.
- Style options are non-default, so `Options.DefaultStyle()` is false and the
  lexicon is bypassed. The requested style is therefore never overridden by an
  attested spelling written in the other convention. This is the existing
  policy for alternate styles.
- The per-word lyrics review (T-0068: several accepted spellings per word,
  attestation) is still open. The pilot references use `sh` and `chh`, so after
  T-0128 the lyrics agreement figure measures this convention change, not
  quality.
