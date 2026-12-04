#!/usr/bin/env python3
"""Check locale coverage and terminology, then validate catalogs with MyGo."""

import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
from typing import NamedTuple, Optional

sys.dont_write_bytecode = True
from build_job import active_job, run_owned

ROOT = Path(__file__).resolve().parents[1]
GALLERY = Path('internal/gallery/locales')
SHARED = Path('internal/uishared/i18n/locales')
GLOSSARY = Path('scripts/locale_glossary.json')
CATALOGS = {'gallery': GALLERY, 'shared': SHARED}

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

func check(directory string, keys []string) bool {
	catalog, err := i18n.NewCatalog(os.DirFS(directory), "zh-Hans")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", directory, err)
		return false
	}
	failed := false
	for _, key := range keys {
		source, sourceTag, sourceOK := catalog.Message("zh-Hans", key)
		english, englishTag, englishOK := catalog.Message("en", key)
		if !sourceOK || sourceTag != "zh-Hans" || !englishOK || englishTag != "en" {
			fmt.Fprintf(os.Stderr, "%s: %s resolved to %q and %q, want zh-Hans and en\n", directory, key, sourceTag, englishTag)
			failed = true
			continue
		}
		want, got := argumentNames(source), argumentNames(english)
		if !slices.Equal(want, got) {
			fmt.Fprintf(os.Stderr, "%s/en.json: %s uses placeholders %v, want %v\n", directory, key, got, want)
			failed = true
		}
	}
	return !failed
}

func main() {
	var catalogs []struct {
		Directory string
		Keys      []string
	}
	if err := json.NewDecoder(os.Stdin).Decode(&catalogs); err != nil {
		log.Fatal(err)
	}
	ok := true
	for _, catalog := range catalogs {
		ok = check(catalog.Directory, catalog.Keys) && ok
	}
	if !ok {
		os.Exit(1)
	}
}
'''


def read_object(path):
    def unique_object(pairs):
        result = {}
        for key, value in pairs:
            if key in result:
                raise ValueError(f'duplicate key {key!r}')
            result[key] = value
        return result

    try:
        data = json.loads((ROOT / path).read_text(encoding='utf-8'),
                          object_pairs_hook=unique_object)
        if not isinstance(data, dict):
            raise ValueError('expected a JSON object')
    except (OSError, ValueError) as error:
        raise ValueError(f'{path}: {error}') from error
    return data


def read_messages(path):
    messages = {key: value for key, value in read_object(path).items() if not key.startswith('@')}
    for key, value in messages.items():
        if not isinstance(value, str):
            raise ValueError(f'{path}: message {key!r} must be a string')
    return messages


class TermRule(NamedTuple):
    id: str
    zh_pattern: re.Pattern
    en_pattern: Optional[re.Pattern]
    reason: str
    allow_keys: dict[str, set[str]]


def object_fields(value, required, optional=()):
    if not isinstance(value, dict):
        raise ValueError('expected an object')
    missing = set(required) - value.keys()
    extra = value.keys() - set(required) - set(optional)
    if missing:
        raise ValueError(f'missing fields {", ".join(sorted(missing))}')
    if extra:
        raise ValueError(f'unknown fields {", ".join(sorted(extra))}')


def nonempty_string(value):
    return isinstance(value, str) and bool(value.strip())


def compile_pattern(value, flags=0):
    if not nonempty_string(value):
        raise ValueError('expected a non-empty regex pattern')
    try:
        return re.compile(value, flags)
    except re.error as error:
        raise ValueError(f'invalid regex {value!r}: {error}') from error


def load_term_rule(value, seen_ids, zh_field, conditional):
    required = ('id', zh_field, 'reason')
    if conditional:
        required += ('en_pattern',)
    object_fields(value, required, ('allow_keys',))
    if not nonempty_string(value['id']) or not nonempty_string(value['reason']):
        raise ValueError('id and reason must be non-empty strings')
    rule_id = value['id']
    if rule_id in seen_ids:
        raise ValueError(f'duplicate rule ID {rule_id!r}')
    seen_ids.add(rule_id)
    allow_keys = value.get('allow_keys', {})
    object_fields(allow_keys, (), CATALOGS)
    for role, keys in allow_keys.items():
        if (not isinstance(keys, list) or not keys
                or not all(nonempty_string(key) and not key.startswith('@') for key in keys)
                or len(set(keys)) != len(keys)):
            raise ValueError(f'allow_keys.{role} must list unique message keys')
    en_pattern = compile_pattern(value['en_pattern'], re.IGNORECASE) if conditional else None
    return TermRule(rule_id, compile_pattern(value[zh_field]), en_pattern, value['reason'],
                    {role: set(keys) for role, keys in allow_keys.items()})


def load_glossary(path):
    data = read_object(path)
    term_sections = {'forbidden_zh_patterns': 'pattern',
                     'conditional_zh_rules': 'forbidden_zh_pattern'}
    try:
        object_fields(data, (*term_sections, 'preserved_format_tokens', 'required_verbatim_keys'))
        rules = []
        seen_ids = {'preserved_format_tokens', 'required_verbatim_keys'}
        for section, zh_field in term_sections.items():
            entries = data[section]
            if not isinstance(entries, list) or not entries:
                raise ValueError(f'{section} must be a non-empty list')
            for index, entry in enumerate(entries):
                try:
                    rules.append(load_term_rule(entry, seen_ids, zh_field,
                                                section == 'conditional_zh_rules'))
                except ValueError as error:
                    raise ValueError(f'{section}[{index}]: {error}') from error

        formats = data['preserved_format_tokens']
        object_fields(formats, ('pattern', 'reason'))
        if not nonempty_string(formats['reason']):
            raise ValueError('preserved_format_tokens.reason must be a non-empty string')
        # A token can touch Chinese text while retaining its ASCII word boundaries.
        format_pattern = compile_pattern(formats['pattern'], re.ASCII)

        required = data['required_verbatim_keys']
        object_fields(required, CATALOGS)
        for role, values in required.items():
            if (not isinstance(values, dict) or not values
                    or not all(nonempty_string(key) and not key.startswith('@')
                               and nonempty_string(value) for key, value in values.items())):
                raise ValueError(f'required_verbatim_keys.{role} must map message keys to strings')
    except ValueError as error:
        raise ValueError(f'{path}: {error}') from error
    return rules, (format_pattern, formats['reason']), required


def glossary_violations(glossary, role, directory, source, english):
    rules, (format_pattern, format_reason), required = glossary
    real_catalog = (ROOT / directory).resolve() == (ROOT / CATALOGS[role]).resolve()
    for rule in rules:
        allowed = rule.allow_keys.get(role, set())
        if real_catalog:
            for key in sorted(allowed - source.keys()):
                yield 'zh-Hans', key, rule.id, 'Remove this allowlist entry for a missing message.'
        for key, zh in source.items():
            if key in allowed or not rule.zh_pattern.search(zh):
                continue
            if rule.en_pattern is None or rule.en_pattern.search(english.get(key, '')):
                yield 'zh-Hans', key, rule.id, rule.reason

    for key, en in english.items():
        tokens = {match[0] for match in format_pattern.finditer(en)}
        if tokens and key in source:
            translated = {match[0] for match in format_pattern.finditer(source[key])}
            missing = tokens - translated
            if missing:
                yield ('zh-Hans', key, 'preserved_format_tokens',
                       f'{format_reason} Missing {", ".join(sorted(missing))}.')

    for language, messages in (('zh-Hans', source), ('en', english)):
        for key, expected in required[role].items():
            if key in messages and messages[key] != expected:
                yield language, key, 'required_verbatim_keys', f'Use the exact value {expected!r}.'


def check_sdk(directory):
    with tempfile.TemporaryDirectory() as tmp:
        project = Path(tmp)
        locales = project / 'locales'
        locales.mkdir()
        config = {'i18n': {'dir': 'locales', 'source': 'zh-Hans'}}
        (project / 'mygo.json').write_text(json.dumps(config), encoding='utf-8')
        for filename in ('zh-Hans.json', 'en.json'):
            source = ROOT / directory / filename
            target = locales / filename
            shutil.copyfile(source, target)
        result = subprocess.run(['go', 'tool', 'mygo', 'i18n', 'check', str(project)], cwd=ROOT)
        return result.returncode


def main(gallery=GALLERY, shared=SHARED):
    try:
        glossary = load_glossary(GLOSSARY)
    except ValueError as error:
        print(error, file=sys.stderr)
        return 1
    catalogs = (('gallery', gallery), ('shared', shared))
    keys = {}
    valid = True
    for role, directory in catalogs:
        try:
            source = read_messages(directory / 'zh-Hans.json')
            english = read_messages(directory / 'en.json')
        except ValueError as error:
            print(error, file=sys.stderr)
            return 1
        keys[role] = sorted(source)
        for label, difference in (('missing', source.keys() - english.keys()),
                                  ('orphan', english.keys() - source.keys())):
            if difference:
                valid = False
                print(f'{directory}/en.json: {label} English keys ({len(difference)}):',
                      *sorted(difference), sep='\n  ', file=sys.stderr)
        for language, key, rule_id, reason in glossary_violations(glossary, role, directory,
                                                                 source, english):
            valid = False
            print(f'{directory}/{language}.json: {key} violates glossary rule {rule_id!r}: {reason}',
                  file=sys.stderr)
    if not valid:
        return 1
    status = 0
    for _, directory in catalogs:
        print(f'Checking {directory}', flush=True)
        sdk_status = check_sdk(directory)
        status = status or sdk_status
    with tempfile.TemporaryDirectory() as tmp:
        checker = Path(tmp) / 'catalog.go'
        checker.write_text(RUNTIME_CHECK, encoding='utf-8')
        inputs = [{'directory': str(directory), 'keys': keys[role]} for role, directory in catalogs]
        result = subprocess.run(['go', 'run', str(checker)], cwd=ROOT,
                                text=True, input=json.dumps(inputs))
        status = status or result.returncode
    if status:
        return status
    print(f"{gallery}: {len(keys['gallery'])} English messages, 0 fall back to Chinese, 0 orphan keys")
    print(f"{shared}: {len(keys['shared'])} English messages, 0 missing keys, 0 orphan keys")
    return 0


if __name__ == '__main__':
    try:
        sys.exit(main() if active_job() else run_owned([sys.executable, str(Path(__file__).resolve())]))
    except KeyboardInterrupt:
        sys.exit(130)
