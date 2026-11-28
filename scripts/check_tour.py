#!/usr/bin/env python3
"""Checks the feature tour (docs/tour) against the screenshots it shows.

scripts/capture_tour.cjs captures every tour screenshot from the browser demo
and records in docs/tour/shots.js the screen each one really shows and where
each pin's control sits. This check fails when the tour and that record
disagree, so a step can never show another screen again:

- every shot a step names exists, matches its recorded SHA-256 and shows the
  screen the step says (the step's "where" starts with its first shot's screen);
- every pin's selector is the one captured, and its position is on the image;
- no screenshot is left over, and none comes from the README images;
- the record was captured from the current version (src/app/main.go appVersion)
  and the tour page itself names no version.

Run node scripts/capture_tour.cjs after interface changes, then this check.
"""
import hashlib
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOUR = ROOT / 'docs' / 'tour'


def read_js(path):
    text = path.read_text(encoding='utf-8')
    body = text[text.index('=') + 1:].strip()
    return json.loads(body.rstrip(';'))


def main():
    problems = []
    steps = read_js(TOUR / 'steps.js')
    record = read_js(TOUR / 'shots.js')
    version = re.search(r'appVersion\s*=\s*"([^"]+)"', (ROOT / 'src' / 'app' / 'main.go').read_text(encoding='utf-8')).group(1)
    if record.get('version') != version:
        problems.append('shots.js was captured from %s but the app is %s: run node scripts/capture_tour.cjs' % (record.get('version'), version))
    used = set()
    ids = set()
    for step in steps:
        sid = step.get('id', '?')
        if sid in ids:
            problems.append('%s: duplicate step id' % sid)
        ids.add(sid)
        for key in ('id', 'group', 'title', 'lede'):
            if not step.get(key):
                problems.append('%s: missing %s' % (sid, key))
        shots = step.get('shots') or []
        if not shots and sid != 'safety':
            problems.append('%s: no screenshot' % sid)
        for n, shot in enumerate(shots):
            name = shot.get('name', '')
            if name in used:
                problems.append('%s: shot %s is used twice' % (sid, name))
            used.add(name)
            rec = record.get('shots', {}).get(name)
            png = TOUR / 'shots' / (name + '.png')
            if rec is None:
                problems.append('%s: shot %s was never captured' % (sid, name))
                continue
            if not png.is_file():
                problems.append('%s: %s is missing' % (sid, png.relative_to(ROOT)))
            elif hashlib.sha256(png.read_bytes()).hexdigest() != rec.get('sha256'):
                problems.append('%s: %s is not the captured image (recapture it)' % (sid, png.name))
            if rec.get('screen') != shot.get('screen'):
                problems.append('%s: shot %s shows "%s" but the step says "%s"' % (sid, name, rec.get('screen'), shot.get('screen')))
            if n == 0 and step.get('where') and not step['where'].startswith(rec.get('screen', '')):
                problems.append('%s: the step is on "%s" but its screenshot shows "%s"' % (sid, step['where'], rec.get('screen')))
            pins = shot.get('pins') or []
            if not pins:
                problems.append('%s: shot %s has no pins' % (sid, name))
            if [p[0] for p in pins] != rec.get('selectors'):
                problems.append('%s: the pins of %s changed since it was captured (recapture it)' % (sid, name))
            spots = rec.get('pins') or []
            for i, pin in enumerate(pins):
                spot = spots[i] if i < len(spots) else None
                if not spot or not (0 <= spot[0] <= 100 and 0 <= spot[1] <= 100):
                    problems.append('%s: pin %d "%s" of %s is not on the image' % (sid, i + 1, pin[1], name))
    for png in sorted((TOUR / 'shots').glob('*.png')):
        if png.stem not in used:
            problems.append('docs/tour/shots/%s is not used by any step' % png.name)
    for extra in sorted(set(record.get('shots', {})) - used):
        problems.append('shots.js records %s, which no step uses' % extra)
    page = (TOUR / 'index.html').read_text(encoding='utf-8')
    if '../images/' in page:
        problems.append('docs/tour/index.html uses README images; the tour has its own captured shots')
    for v in sorted(set(re.findall(r'(?<![\d.])\d+\.\d+\.\d+(?![\d.])', page))):
        problems.append('docs/tour/index.html names version %s; the version comes from shots.js' % v)
    if problems:
        print('\n'.join('FAIL: ' + p for p in problems))
        return 1
    print('Tour matches its %d captured screenshots (%s).' % (len(used), version))
    return 0


if __name__ == '__main__':
    sys.exit(main())
