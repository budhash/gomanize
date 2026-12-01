"""Held-out and external guards for the shipped Bengali profiles.

Recomputes the conventions record (docs/reviews/2026-11-30-bengali-conventions.json,
T-0128): the four shipped profiles before and after the ছ → ch default on
Dakshina train/dev/test and BanglaTLit, the opt-in ছ chh and স s style reports,
the lexicon's ছ spellings, and the 2026-10-14 rules-only (B1) bundle ablation,
re-baselined because the ছ default moved it. "Before" is the shipped engine with
consonant.bengali.ch disabled; it must equal the superseded 2026-10-21
vowel-conjunct record's "after" and reproduce the 2026-10-14 ablation exactly.
The T-0121 train selection is still recomputed with that rule disabled. The
rule-bundle and 2026-10-05 runtime records are history. Aksharantar needs the
pinned external archive and remains an offline step.
"""
import json
import math
from pathlib import Path
import sys
import unittest
sys.path.insert(0, str(Path(__file__).parent/'bengali'))
from bengali_training_data import ROOT, DAK_SHA, sha
import evaluate_conventions as conventions
import evaluate_vowel_conjuncts as conjuncts

RECORD = ROOT/'docs/reviews/2026-11-30-bengali-conventions.json'
CONJUNCTS = ROOT/'docs/reviews/2026-10-21-bengali-vowel-conjuncts.json'
BUNDLE = ROOT/'docs/reviews/2026-10-14-bengali-rule-bundle.json'


class BengaliProfilesTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.record = json.loads(RECORD.read_text())

    def assert_close(self, got, want, path):
        if isinstance(want, dict):
            self.assertEqual(set(got), set(want), path)
            for key in want:
                self.assert_close(got[key], want[key], path+'.'+key)
        elif isinstance(want, float):
            self.assertTrue(math.isclose(got, want, rel_tol=1e-12, abs_tol=1e-15), f'{path}: {got} != {want}')
        else:
            self.assertEqual(got, want, path)

    def test_record_inputs(self):
        for split in ('train', 'dev', 'test'):
            self.assertEqual(self.record['inputs_sha256'][f'benchmark/data/bengali/{split}.csv.gz'], DAK_SHA[split])
        # The record describes the shipped rules, symbols, model and lexicon.
        self.assertEqual(self.record['inputs_sha256'], conventions.inputs())
        self.assertEqual(self.record['before_definition'], conventions.BEFORE_DEFINITION)
        self.assertEqual(self.record['disclosure'], conventions.DISCLOSURE)
        self.assertTrue((ROOT/self.record['decision']).is_file())
        self.assertEqual(conventions.BEFORE, conjuncts.PRE_T0128)

    def test_before_is_the_superseded_record(self):
        # Static: "before" equals the T-0121 record's shipped profiles and the
        # T-0119 B1 ablation, so the ch-rule ablation is the pre-T-0128 engine.
        old = json.loads(CONJUNCTS.read_text())
        for split in ('train', 'dev', 'test'):
            self.assert_close(self.record['Dakshina'][split]['before'], old['Dakshina'][split]['after'], split)
        self.assert_close(self.record['BanglaTLit']['before'], old['BanglaTLit']['after']['full_sentences'], 'BanglaTLit')
        bundle = json.loads(BUNDLE.read_text())['Dakshina']['train']['ablation']
        self.assertEqual(self.record['rule_bundle_b1_ablation_train']['before'],
                         {key: row['B1'] for key, row in bundle.items()})

    def test_t0121_train_selection(self):
        # The T-0121 selection, paired against the previous simple-word model,
        # still reproduces with the pre-T-0128 ছ rendering.
        old = json.loads(CONJUNCTS.read_text())
        # The previous simple-word tree is the selection baseline; keep it pinned.
        v1 = 'lang/bengali/testdata/vowel_tree_simple_v1.json'
        self.assertEqual(old['inputs_sha256'][v1], sha((ROOT/v1).read_bytes()))
        self.assertEqual(old['criterion'], conjuncts.CRITERION)
        self.assertTrue(old['Dakshina']['train']['ships'])
        self.assert_close(json.loads(json.dumps(conjuncts.train_section(conjuncts.PRE_T0128))),
                          old['Dakshina']['train'], 'train')

    def test_rule_bundle_b1_ablation(self):
        # Re-baselined: ছ → ch moved ito (+2 net) and osuf (+3 net); every rule
        # still passes the T-0119 criterion.
        got = conventions.bundle_section()
        self.assertEqual(got, self.record['rule_bundle_b1_ablation_train'])
        for key, row in got['after'].items():
            self.assertTrue(row['net'] > 0 and row['losses'] <= 0.25*row['wins'], key)

    def test_dakshina_profiles(self):
        for split in ('train', 'dev', 'test'):
            self.assert_close(conventions.dakshina_section(split), self.record['Dakshina'][split], split)

    def test_banglatlit_profiles(self):
        self.assert_close(conventions.banglatlit_section(), self.record['BanglaTLit'], 'BanglaTLit')

    def test_style_reports(self):
        for split in ('train', 'dev', 'test'):
            self.assert_close(conventions.style_section(split), self.record['style_reports'][split], split)
        # The chh style is the pre-T-0128 rendering for the lexicon-free profiles.
        for split in ('train', 'dev', 'test'):
            for name in ('B1', 'model'):
                self.assertEqual(self.record['style_reports'][split]['chh']['scores'][name],
                                 self.record['Dakshina'][split]['before'][name])

    def test_lexicon_chha_spellings(self):
        self.assertEqual(conventions.lexicon_section(), self.record['lexicon'])


if __name__ == '__main__':
    unittest.main()
