#!/usr/bin/env python3
"""Check English message coverage and validate embedded catalogs with MyGo."""

import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
from build_job import active_job, run_owned

ROOT = Path(__file__).resolve().parents[1]
GALLERY = Path('internal/gallery/locales')
SHARED = Path('internal/uishared/i18n/locales')

# These keys predate MyGo's strict identifier rules. Both runtime catalog
# resolution and placeholder parity still cover them.
LEGACY_SHARED_SDK_SKIP_KEYS = frozenset({
    'filterAdd condition',
    'filterClear all',
    'filterMatch all conditions',
    'filterNo conditions',
    'filterNeeds attention',
    'filterField unavailable',
    'filterChoose an available operator',
    'filterThis operator takes no value',
    'filterEnter a value',
    'filterUse YYYY-MM-DD',
    'filterChoose a value',
    'filterValue unavailable',
    'filterValue editor unavailable',
    'filterMultiple conditions for one field',
    'filterCondition ID is missing or duplicated',
})

# NewCatalog parses messages lazily. Resolve every key in both languages before
# comparing names so fallback cannot hide a malformed English message.
RUNTIME_CHECK = r'''package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"

	"github.com/egoist/mygo/i18n"
)

func argumentNames(message *i18n.Message) []string {
	var names []string
	for _, arg := range message.Args() {
		names = append(names, arg.Name)
	}
	slices.Sort(names)
	return names
}

func main() {
	catalog, err := i18n.NewCatalog(os.DirFS(os.Args[1]), "zh-Hans")
	if err != nil {
		log.Fatal(err)
	}
	var keys []string
	if err := json.NewDecoder(os.Stdin).Decode(&keys); err != nil {
		log.Fatal(err)
	}
	failed := false
	for _, key := range keys {
		source, sourceTag, sourceOK := catalog.Message("zh-Hans", key)
		english, englishTag, englishOK := catalog.Message("en", key)
		if !sourceOK || sourceTag != "zh-Hans" || !englishOK || englishTag != "en" {
			fmt.Fprintf(os.Stderr, "%s: %s resolved to %q and %q, want zh-Hans and en\n", os.Args[1], key, sourceTag, englishTag)
			failed = true
			continue
		}
		want, got := argumentNames(source), argumentNames(english)
		if !slices.Equal(want, got) {
			fmt.Fprintf(os.Stderr, "%s/en.json: %s uses placeholders %v, want %v\n", os.Args[1], key, got, want)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
'''


def message_keys(path):
    def unique_object(pairs):
        result = {}
        for key, value in pairs:
            if key in result:
                raise ValueError(f'duplicate key {key!r}')
            result[key] = value
        return result

    try:
        catalog = json.loads((ROOT / path).read_text(encoding='utf-8'),
                             object_pairs_hook=unique_object)
        if not isinstance(catalog, dict):
            raise ValueError('expected a JSON object')
        keys = set()
        for key, value in catalog.items():
            if key.startswith('@'):
                continue
            if not isinstance(value, str):
                raise ValueError(f'message {key!r} must be a string')
            keys.add(key)
    except (OSError, ValueError) as error:
        raise ValueError(f'{path}: {error}') from error
    return keys


def check_sdk(directory, skip_keys=()):
    with tempfile.TemporaryDirectory() as tmp:
        project = Path(tmp)
        locales = project / 'locales'
        locales.mkdir()
        config = {'i18n': {'dir': 'locales', 'source': 'zh-Hans'}}
        (project / 'mygo.json').write_text(json.dumps(config), encoding='utf-8')
        omitted = set(skip_keys) | {f'@{key}' for key in skip_keys}
        for filename in ('zh-Hans.json', 'en.json'):
            source = ROOT / directory / filename
            target = locales / filename
            if omitted:
                catalog = json.loads(source.read_text(encoding='utf-8'))
                filtered = {key: value for key, value in catalog.items() if key not in omitted}
                target.write_text(json.dumps(filtered, ensure_ascii=False, indent=2), encoding='utf-8')
            else:
                shutil.copyfile(source, target)
        result = subprocess.run(['go', 'tool', 'mygo', 'i18n', 'check', str(project)], cwd=ROOT)
        return result.returncode


def main(gallery=GALLERY, shared=SHARED):
    keys = {}
    valid = True
    for directory in (gallery, shared):
        try:
            source = message_keys(directory / 'zh-Hans.json')
            english = message_keys(directory / 'en.json')
        except ValueError as error:
            print(error, file=sys.stderr)
            return 1
        keys[directory] = source
        for label, difference in (('missing', source - english), ('orphan', english - source)):
            if difference:
                valid = False
                print(f'{directory}/en.json: {label} English keys ({len(difference)}):',
                      *sorted(difference), sep='\n  ', file=sys.stderr)
    if not valid:
        return 1
    status = 0
    with tempfile.TemporaryDirectory() as tmp:
        checker = Path(tmp) / 'catalog.go'
        checker.write_text(RUNTIME_CHECK, encoding='utf-8')
        for directory, messages in keys.items():
            print(f'Checking {directory}', flush=True)
            if Path(directory) == SHARED:
                stale = LEGACY_SHARED_SDK_SKIP_KEYS - messages
                if stale:
                    print(f'{directory}: remove stale legacy SDK key exceptions:',
                          *sorted(stale), sep='\n  ', file=sys.stderr)
                    return 1
                sdk_status = check_sdk(directory, skip_keys=LEGACY_SHARED_SDK_SKIP_KEYS)
            else:
                sdk_status = check_sdk(directory)
            result = subprocess.run(['go', 'run', str(checker), str(directory)], cwd=ROOT,
                                    text=True, input=json.dumps(sorted(messages)))
            status = status or sdk_status or result.returncode
    if status:
        return status
    print(f'{gallery}: {len(keys[gallery])} English messages, 0 fall back to Chinese, 0 orphan keys')
    print(f'{shared}: {len(keys[shared])} English messages, 0 missing keys, 0 orphan keys')
    return 0


if __name__ == '__main__':
    try:
        sys.exit(main() if active_job() else run_owned([sys.executable, str(Path(__file__).resolve())]))
    except KeyboardInterrupt:
        sys.exit(130)
