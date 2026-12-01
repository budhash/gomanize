#!/usr/bin/env python3
"""Record T-0128: the Bengali spelling conventions (ছ ch default; ছ chh and স s styles).

The conventions are a maintainer decision
(docs/reviews/2026-11-30-bengali-conventions-decision.md), not a selection:
nothing here fits, tunes or chooses. "Before" is the shipped engine with the new
default rule consonant.bengali.ch disabled, which is the engine before T-0128
(ছ renders as the symbol's chh; the lexicon still applies). "After" is the
shipped engine. Both are scored for the four profiles on Dakshina train, dev and
test and on BanglaTLit. The opt-in styles (-bn-chh, -bn-s) are reported paired
against the new default on train, plus one report on dev and test; they bypass
the lexicon, so their lexicon columns equal the lexicon-free ones. Aksharantar
is not run.
"""
import argparse
import json
from pathlib import Path
import sys
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from bengali_training_data import ROOT, DAK_SHA, sha
from evaluate_rule_bundle import BANGLATLIT_SHA, BUNDLE, banglatlit_rows
from profiles import PROFILES, STYLES, predict, references, score, strict

DECISION = 'docs/reviews/2026-11-30-bengali-conventions-decision.md'
CH_RULE = 'consonant.bengali.ch'
BEFORE = (CH_RULE,)
BEFORE_DEFINITION = (f'shipped engine with {CH_RULE} disabled: ছ renders chh, as before T-0128; '
                     'all other rules, the vowel model and the lexicon unchanged')
STYLE_NAMES = {'chh': ('bn-chh',), 's': ('bn-s',)}
DISCLOSURE = ('Conventions are a maintainer decision, not selected on any split. This report is the '
              '8th use of Bengali dev; Bengali test has been reported before (T-0119, T-0121).')


def profile_scores(rows, values):
    return {name: strict(rows, values, PROFILES.index(name)) for name in PROFILES}


def paired(rows, before, after):
    """Per profile: match-any wins/losses of after against before, and changed outputs."""
    table = {}
    for column, name in enumerate(PROFILES):
        wins = sum(a[column] in refs and b[column] not in refs for (_, refs), b, a in zip(rows, before, after))
        losses = sum(b[column] in refs and a[column] not in refs for (_, refs), b, a in zip(rows, before, after))
        changed = sum(a[column] != b[column] for b, a in zip(before, after))
        table[name] = {'wins': wins, 'losses': losses, 'net': wins-losses, 'changed': changed}
    return table


def dakshina_section(split):
    rows = references(split)
    before, after = predict(rows, BEFORE), predict(rows)
    if split != 'train' and not all(p[0] == p[2] and p[1] == p[3] for p in before+after):
        raise ValueError(f'lexicon changed a {split} word')
    return {'before': profile_scores(rows, before), 'after': profile_scores(rows, after),
            'paired': paired(rows, before, after)}


def banglatlit_section():
    rows = banglatlit_rows()
    before, after = predict(rows, BEFORE), predict(rows)
    return {'before': score(rows, before), 'after': score(rows, after)}


def style_section(split):
    rows = references(split)
    default = predict(rows)
    out = {}
    for name, styles in STYLE_NAMES.items():
        values = predict(rows, styles=styles)
        if any(p[0] != p[2] or p[1] != p[3] for p in values):
            raise ValueError(f'{name} style did not bypass the lexicon on {split}')
        out[name] = {'scores': profile_scores(rows, values), 'paired_vs_default': paired(rows, default, values)}
    return out


def bundle_ablation(rows, baseline=()):
    """T-0119 rules-only (B1) train leave-one-out: full bundle against it minus each rule."""
    column = PROFILES.index('B1')
    full = predict(rows, baseline)
    table = {}
    for key, rules in BUNDLE.items():
        without = predict(rows, baseline+rules)
        wins = sum(f[column] in refs and w[column] not in refs for (_, refs), f, w in zip(rows, full, without))
        losses = sum(w[column] in refs and f[column] not in refs for (_, refs), f, w in zip(rows, full, without))
        changed = sum(f[column] != w[column] for f, w in zip(full, without))
        table[key] = {'wins': wins, 'losses': losses, 'net': wins-losses, 'changed': changed}
    return table


def bundle_section():
    """The T-0119 B1 ablation before (reproduces the 2026-10-14 record) and after the ছ default."""
    rows = references('train')
    return {'before': bundle_ablation(rows, BEFORE), 'after': bundle_ablation(rows)}


def lexicon_section():
    """How the attested lexicon (never restyled) relates to the ছ default."""
    entries = [line.split('\t') for line in (ROOT/'lang/bengali/lexicon.tsv').read_text().splitlines() if line]
    chha = [(native, roman) for native, roman in entries if 'ছ' in native]
    rows = [(native, {roman: 1}) for native, roman in chha]
    before, after = predict(rows, BEFORE), predict(rows)
    b1, model = PROFILES.index('B1'), PROFILES.index('model')
    return {
        'entries': len(entries),
        'entries_with_chha': len(chha),
        # The disagreement count: attested spellings that write ছ as chh,
        # against the new ch default.
        'chha_entries_spelled_chh': sum('chh' in roman for _, roman in chha),
        'chha_entries_without_chh': sum('chh' not in roman for _, roman in chha),
        'chha_entries_equal_rules': {
            name: {'before': sum(roman == p[column] for (_, roman), p in zip(chha, before)),
                   'after': sum(roman == p[column] for (_, roman), p in zip(chha, after))}
            for name, column in (('B1', b1), ('model', model))},
    }


def inputs():
    return {**{f'benchmark/data/bengali/{s}.csv.gz': DAK_SHA[s] for s in ('train', 'dev', 'test')},
            'benchmark/data/banglatlit/test.csv.gz': BANGLATLIT_SHA,
            **{f'lang/bengali/{name}': sha((ROOT/'lang/bengali'/name).read_bytes())
               for name in ('rules.go', 'symbols.go', 'vowel_model.go', 'vowel_inventory.json',
                            'vowel_tree.json', 'lexicon.tsv')}}


def build():
    return {'decision': DECISION, 'before_definition': BEFORE_DEFINITION, 'disclosure': DISCLOSURE,
            'styles': {name: list(flags) for name, flags in STYLE_NAMES.items()},
            'Dakshina': {split: dakshina_section(split) for split in ('train', 'dev', 'test')},
            'BanglaTLit': banglatlit_section(),
            'style_reports': {split: style_section(split) for split in ('train', 'dev', 'test')},
            'lexicon': lexicon_section(),
            'rule_bundle_b1_ablation_train': bundle_section(),
            'inputs_sha256': inputs()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output', type=Path, default=ROOT/'docs/reviews/2026-11-30-bengali-conventions.json')
    args = parser.parse_args()
    assert set(f for flags in STYLE_NAMES.values() for f in flags) == set(STYLES)
    result = build()
    args.output.write_text(json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True)+'\n')
    print(json.dumps({split: {p: (s['before'][p]['any'], s['after'][p]['any']) for p in PROFILES}
                      for split, s in result['Dakshina'].items()}, indent=2))


if __name__ == '__main__':
    main()
