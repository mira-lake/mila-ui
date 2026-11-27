#!/usr/bin/env python3
"""Check English message coverage, runtime placeholders, and generated accessors."""

import json
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
GALLERY = Path('internal/gallery/locales')
SHARED = Path('internal/uishared/i18n/locales')
GENERATED = ROOT / GALLERY / 'catalog_gen.go'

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
        sys.exit(f'{path}: {error}')
    return keys


def check_accessors():
    before = GENERATED.read_bytes() if GENERATED.exists() else None
    result = subprocess.run(['go', 'tool', 'mygo', 'generate', '.'], cwd=ROOT,
                            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
    if result.returncode:
        print(result.stdout, end='', file=sys.stderr)
        return result.returncode
    try:
        after = GENERATED.read_bytes()
    except FileNotFoundError:
        print(f'MyGo did not generate {GENERATED.relative_to(ROOT)}.', file=sys.stderr)
        return 1
    if before != after:
        print('MyGo catalog accessors were stale and have been regenerated. '
              'Review and include internal/gallery/locales/catalog_gen.go.', file=sys.stderr)
        return 1
    return 0


def main():
    keys = {}
    valid = True
    for directory in (GALLERY, SHARED):
        source = message_keys(directory / 'zh-Hans.json')
        english = message_keys(directory / 'en.json')
        keys[directory] = source
        for label, difference in (('missing', source - english), ('orphan', english - source)):
            if difference:
                valid = False
                print(f'{directory}/en.json: {label} English keys ({len(difference)}):',
                      *sorted(difference), sep='\n  ', file=sys.stderr)
    if not valid:
        return 1
    status = check_accessors()
    if status:
        return status
    with tempfile.TemporaryDirectory() as tmp:
        checker = Path(tmp) / 'catalog.go'
        checker.write_text(RUNTIME_CHECK, encoding='utf-8')
        result = subprocess.run(['go', 'run', str(checker), str(GALLERY)], cwd=ROOT,
                                text=True, input=json.dumps(sorted(keys[GALLERY])))
        if result.returncode:
            return result.returncode
    print(f'{GALLERY}: {len(keys[GALLERY])} English messages, 0 fall back to Chinese, 0 orphan keys')
    print(f'{SHARED}: {len(keys[SHARED])} English messages, 0 missing keys, 0 orphan keys')
    return 0


if __name__ == '__main__':
    sys.exit(main())
