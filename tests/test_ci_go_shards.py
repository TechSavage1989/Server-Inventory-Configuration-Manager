"""The Windows Go test shards cover every test exactly once (AGENTS.md rule 85)."""
import importlib.util
import json
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location('ci_go_shards', ROOT / 'scripts' / 'ci_go_shards.py')
shards = importlib.util.module_from_spec(spec)
spec.loader.exec_module(shards)


class ShardTests(unittest.TestCase):
    def test_every_test_runs_in_exactly_one_shard(self):
        times = json.loads((ROOT / 'scripts' / 'ci-go-test-times.json').read_text(encoding='utf-8'))
        names = sorted(times) + ['TestNotTimedYet', 'TestAnotherNewOne']
        for count in (1, 2, 4, 7):
            split = shards.shards(names, count, times)
            self.assertEqual(sorted(n for s in split for n in s), sorted(names))
            for part in split:
                pattern = re.compile(shards.pattern(part))
                for name in names:
                    self.assertEqual(bool(pattern.match(name)), name in part)

    def test_longest_tests_are_spread(self):
        times = {'TestA': 90, 'TestB': 80, 'TestC': 10, 'TestD': 10}
        split = shards.shards(list(times), 2, times)
        self.assertNotEqual(any('TestA' in s and 'TestB' in s for s in split), True)

    def test_listing_with_a_byte_order_mark_keeps_the_first_test(self):
        self.assertEqual(shards.test_names('﻿TestA\r\nTestB\r\nok\r\n'), ['TestA', 'TestB'])

    def test_an_empty_shard_matches_nothing(self):
        self.assertIsNone(re.match(shards.pattern([]), 'TestA'))

    def test_every_go_test_in_the_source_is_listed_by_name(self):
        # A test the times file does not know still runs (one second assumed);
        # this only checks the names look like what -test.list prints.
        found = set()
        for path in (ROOT / 'src' / 'app').glob('*_test.go'):
            found.update(re.findall(r'^func (Test\w+)\(t \*testing\.T\)', path.read_text(encoding='utf-8'), re.M))
        self.assertTrue(found)
        self.assertEqual(shards.test_names('\n'.join(sorted(found))), sorted(found))


if __name__ == '__main__':
    unittest.main()
