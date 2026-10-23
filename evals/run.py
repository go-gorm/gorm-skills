#!/usr/bin/env python3
"""Prepare isolated agent inputs or run held-out Go checks on a candidate copy."""
import argparse
import json
from pathlib import Path
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent
CASES = {c['id']: c for c in json.loads((ROOT / 'cases.json').read_text())}


def prepare(case, out, with_skill):
    if out.exists():
        raise SystemExit('Output already exists; refusing to overwrite')
    out.mkdir(parents=True)
    if case['kind'] == 'code':
        shutil.copytree(ROOT / 'fixtures' / case['fixture'], out, dirs_exist_ok=True)
    for name in ('prompt.md', 'context.md'):
        shutil.copy2(ROOT / 'cases' / case['id'] / name, out / name)
    if with_skill:
        shutil.copytree(ROOT.parent / 'skills' / 'gorm-development', out / 'skill')
        with (out / 'prompt.md').open('a') as f:
            f.write('\nUse the gorm-development skill at skill/SKILL.md and read relevant references.\n')
    print(out)


def check(case, workspace):
    if case['kind'] != 'code':
        raise SystemExit('Reasoning case: assess the response using rubric.json')
    if not (workspace / 'go.mod').is_file():
        raise SystemExit('Expected a prepared Go workspace')
    # Do not alter the submitted workspace or expose checks before the run ends.
    with tempfile.TemporaryDirectory(prefix='gorm-eval-check-') as td:
        target = Path(td) / 'candidate'
        shutil.copytree(workspace, target)
        test = target / 'assessment_test.go'
        if test.exists():
            raise SystemExit('Reserved assessment_test.go exists')
        shutil.copy2(ROOT / 'checks' / case['check'], test)
        result = subprocess.run(['go', 'test', '-count=1', '-timeout=30s', './...'], cwd=target)
        raise SystemExit(result.returncode)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    sub = p.add_subparsers(dest='command', required=True)
    a = sub.add_parser('prepare')
    a.add_argument('case', choices=CASES)
    a.add_argument('--out', type=Path, required=True)
    a.add_argument('--with-skill', action='store_true')
    a = sub.add_parser('check')
    a.add_argument('case', choices=CASES)
    a.add_argument('--workspace', type=Path, required=True)
    args = p.parse_args()
    if args.command == 'prepare':
        prepare(CASES[args.case], args.out, args.with_skill)
    else:
        check(CASES[args.case], args.workspace)


if __name__ == '__main__':
    main()
