from contextlib import redirect_stderr
import io
import json
import os
from pathlib import Path
from runpy import run_path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch


CHECKER = Path(__file__).with_name('check-locales.py')
GLOSSARY = CHECKER.with_name('locale_glossary.json')


class CheckLocalesTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        root = Path(temp.name)
        self.gallery = root / 'examples'
        self.shared = root / 'controls'
        for directory in (self.gallery, self.shared):
            directory.mkdir()
            self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})

    def write_catalogs(self, directory, source, english):
        for language, messages in (('zh-Hans', source), ('en', english)):
            filename = directory / f'{language}.json'
            filename.write_text(json.dumps(messages), encoding='utf-8')

    def run_checker(self, go_dirs=()):
        # Keep Python and SDK diagnostics together for assertions.
        return subprocess.run(
            [
                sys.executable, '-c',
                'from pathlib import Path\n'
                'from runpy import run_path\n'
                'from sys import argv, path\n'
                'path.insert(0, str(Path(argv[1]).resolve().parent))\n'
                'go_dirs = tuple(Path(item) for item in argv[4:])\n'
                'raise SystemExit(run_path(argv[1])["main"](Path(argv[2]), Path(argv[3]), go_dirs=go_dirs))',
                str(CHECKER), str(self.gallery), str(self.shared),
                *(str(directory) for directory in go_dirs),
            ],
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True,
        )

    def test_incompatible_argument_type_fails(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                self.write_catalogs(
                    directory,
                    {'greeting': '你好，{name}', '@greeting': {'placeholders': {'name': {'type': 'String'}}}},
                    {'greeting': '{name, plural, one {# guest} other {# guests}}'},
                )
                result = self.run_checker()
                self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn('uses name as a plural argument, which its type String cannot be', result.stdout)

    def test_language_specific_plural_forms_pass(self):
        self.write_catalogs(
            self.gallery,
            {'guests': '{count, plural, other {# 位访客}}'},
            {'guests': '{count, plural, one {# guest} other {# guests}}'},
        )
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_custom_shared_catalog_rejects_space_containing_keys(self):
        for key in ('filterNew label', 'filterAdd condition'):
            with self.subTest(key=key):
                self.write_catalogs(self.shared, {key: '筛选'}, {key: 'Filter'})
                result = self.run_checker()
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f'"{key}" is not a key', result.stdout)

    def test_direct_check_leases_persistent_cache(self):
        root = self.gallery.parent
        fake_go = root/'go'
        fake_go.write_text('''#!/usr/bin/env python3
import json
import os
from pathlib import Path
import sys

job = Path(os.environ["MILA_BUILD_JOB"])
owner = json.loads((job/"owner.json").read_text())
assert owner["group"] == os.getpgrp()
assert Path(os.environ["GOCACHE"]) == Path(os.environ["MILA_GO_CACHE_ROOT"])/"cache"
with Path(os.environ["GO_TRACE"]).open("a") as trace:
    trace.write(sys.argv[1] + "\\n")
''')
        fake_go.chmod(0o755)
        scratch, cache = root/'scratch', root/'cache'
        trace = root/'go-trace'
        env = dict(os.environ, PATH=str(root)+os.pathsep+os.environ['PATH'], GO_TRACE=str(trace),
                   MILA_BUILD_ROOT=str(scratch), MILA_GO_CACHE_ROOT=str(cache))
        env.pop('MILA_BUILD_JOB', None)
        result = subprocess.run([sys.executable, str(CHECKER)], env=env, capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertEqual(list(scratch.glob('job-*')), [])
        self.assertTrue((cache/'cache').is_dir())
        self.assertEqual(trace.read_text().splitlines(), ['tool', 'tool', 'run'])

    def test_omitted_runtime_argument_fails(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                self.write_catalogs(directory, {'greeting': '你好，{name}'}, {'greeting': 'Hello'})
                result = self.run_checker()
                self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f'{directory}/en.json: greeting uses placeholders [], want [name]', result.stdout)

    def test_duplicate_keys_fail_in_both_catalogs(self):
        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                filename = directory / 'en.json'
                original = filename.read_text(encoding='utf-8')
                filename.write_text('{"greeting": "Hello", "greeting": "Hi"}', encoding='utf-8')
                result = self.run_checker()
                filename.write_text(original, encoding='utf-8')
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f"{filename}: duplicate key 'greeting'", result.stdout)

    def test_source_metadata_requires_a_message(self):
        source = {
            '@@locale': 'zh-Hans',
            '@@last_modified': '2025-01-01',
            'greeting': '你好',
            '@greeting': {'description': 'Welcome text'},
        }
        english = {'greeting': 'Hello', '@farewell': {'description': 'Copied metadata'}}
        for directory in (self.gallery, self.shared):
            self.write_catalogs(directory, source, english)
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

        for directory in (self.gallery, self.shared):
            with self.subTest(directory=directory.name):
                stale = {**source, '@farewell': {'description': 'Goodbye text'}}
                self.write_catalogs(directory, stale, english)
                result = self.run_checker()
                self.write_catalogs(directory, source, english)
                self.assertNotEqual(result.returncode, 0, result.stdout)
                self.assertIn(f'{directory}/zh-Hans.json: @farewell describes no message', result.stdout)

    def test_missing_and_orphan_keys_fail_in_both_catalogs(self):
        for directory in (self.gallery, self.shared):
            for label, source, english in (
                ('missing', {'greeting': '你好'}, {}),
                ('orphan', {}, {'greeting': 'Hello'}),
            ):
                with self.subTest(directory=directory.name, label=label):
                    self.write_catalogs(directory, source, english)
                    result = self.run_checker()
                    self.write_catalogs(directory, {'greeting': '你好'}, {'greeting': 'Hello'})
                    self.assertNotEqual(result.returncode, 0, result.stdout)
                    self.assertIn(f'{directory}/en.json: {label} English keys (1):', result.stdout)
                    self.assertIn('  greeting', result.stdout)

    def assert_glossary_failure(self, directory, key, rule, language='zh-Hans'):
        result = self.run_checker()
        self.assertNotEqual(result.returncode, 0, result.stdout)
        self.assertIn(f"{directory}/{language}.json: {key} violates glossary rule '{rule}':",
                      result.stdout)
        self.assertNotIn('Checking ', result.stdout)

    def test_forbidden_chinese_terms_fail(self):
        examples = {
            'worktree': '工作树',
            'workspace': '工作区',
            'agent': '智能体',
            'agent_proxy_disambiguation': '代理',
            'token': '设计令牌',
            'lowercase_token': '年度 token',
            'skill': '技能',
            'pin_mistranslation': '钉选',
            'markdown': '标记语言',
            'dip': '设备无关像素',
            'quota': '配额',
            'quota_pool_water': '订阅额度水池',
            'filter': '过滤',
            'badge_typo': '紫色后台任务微标',
            'ui_chip_mistranslation': '底栏芯片',
            'git_stash_rebase': '贮藏变更',
            'fork_mistranslation': '分叉会话',
            'dropzone_mistranslation': '文件投放区',
            'stiff_tech_terms': '设置原语',
            'action_cluster_stiff': '液态动作簇',
            'destination_nav': '当前目的地',
            'round_mistranslation': '回合变更',
            'entity_live_stiff': '活实体引用',
            'shell_body_stiff': '基础壳体',
            'family_colloquial': '查看家族任务大面板',
            'translationese_open_to_view': '打开以查看',
            'date_format_tokens': '年年年年-月月-日日',
            'redundant_card_names': '悬浮情报卡',
            'internal_variant_labels': '变种 A',
            'pr_verbatim': '拉取请求',
            'ms_verbatim': '100 毫秒',
            'verbose_relative_time': '6 分钟前',
        }
        for rule, zh in examples.items():
            with self.subTest(rule=rule):
                self.write_catalogs(self.gallery, {'label': zh}, {'label': 'Label'})
                self.assert_glossary_failure(self.gallery, 'label', rule)

    def test_allowlisted_proxy_messages_pass(self):
        self.write_catalogs(
            self.gallery,
            {'machineViewDemoSvcProxy': '路由代理'},
            {'machineViewDemoSvcProxy': 'Routing proxy'},
        )
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_allowlist_is_scoped_to_the_catalog_and_rule(self):
        self.write_catalogs(self.shared, {'machineViewDemoSvcProxy': '路由代理'}, {'machineViewDemoSvcProxy': 'Routing proxy'})
        self.assert_glossary_failure(self.shared, 'machineViewDemoSvcProxy', 'agent_proxy_disambiguation')
        self.write_catalogs(self.shared, {'greeting': '你好'}, {'greeting': 'Hello'})
        self.write_catalogs(
            self.gallery, {'machineViewDemoSvcProxy': '路由代理令牌'},
            {'machineViewDemoSvcProxy': 'Routing proxy credentials'},
        )
        self.assert_glossary_failure(self.gallery, 'machineViewDemoSvcProxy', 'token')

    def test_conditional_terms_fail(self):
        for rule, en, zh in (
            ('turn_verbatim', 'Close turn directory', '关闭轮次目录'),
            ('turn_verbatim', 'Close all TURNS', '关闭所有回合'),
            ('turn_verbatim', 'Reverted · Turn 5', '已回退 · 第 5 轮'),
            ('pin_verbatim', 'Pin preview', '固定预览'),
            ('pin_verbatim', 'Pinned preview', '置顶预览'),
            ('diff_verbatim', 'View all diffs', '查看全部差异'),
            ('cli_verbatim', 'Configure CLI', '配置命令行'),
            ('compact_time_units', 'Last 24h', '近 24 小时'),
            ('compact_time_units', '{n}m', '{n}分钟'),
            ('date_format_tokens', 'Use YYYY-MM-DD', '使用 年年年年-月月-日日'),
        ):
            with self.subTest(en=en, zh=zh):
                self.write_catalogs(self.shared, {'label': zh}, {'label': en})
                self.assert_glossary_failure(self.shared, 'label', rule)

    def test_unrelated_english_terms_pass(self):
        self.write_catalogs(
            self.shared,
            {'rounds': '轮次', 'width': '固定宽度', 'contrast': '对比度', 'comparison': '差异对照'},
            {'rounds': 'Rounds', 'width': 'Fixed width', 'contrast': 'Contrast', 'comparison': 'Comparison'},
        )
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_format_tokens_must_match_exactly(self):
        for en, zh in (
            ('Use YYYY-MM-DD', '使用 YYYY/MM/DD'),
            ('Use yyyyMMdd', '使用 YYYYMMDD'),
            ('Use YYYY/MM/DD', '使用 YYYY/MM/DDx'),
            ('Use HH:mm:ss', '使用 HH:mm'),
            ('Use HH:mm', '使用 HH:mm:ss'),
            ('Use YYYY-MM-DD and HH:mm', '使用 YYYY-MM-DD'),
        ):
            with self.subTest(en=en, zh=zh):
                self.write_catalogs(self.gallery, {'formats': zh}, {'formats': en})
                self.assert_glossary_failure(self.gallery, 'formats', 'preserved_format_tokens')

    def test_format_tokens_can_touch_chinese_text(self):
        self.write_catalogs(
            self.gallery,
            {'formats': '用YYYY-MM-DD、yyyyMMdd或YYYY/MM/DD表示日期，用HH:mm或HH:mm:ss表示时间'},
            {'formats': 'Dates use YYYY-MM-DD, yyyyMMdd or YYYY/MM/DD. Times use HH:mm or HH:mm:ss.'},
        )
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_required_values_must_be_verbatim_in_both_languages(self):
        for directory, key, expected, translated in (
            (self.gallery, 'callInputBlock', 'Input', '输入'),
            (self.shared, 'executionThinking', 'Thinking', '思考中'),
        ):
            with self.subTest(key=key, language='zh-Hans'):
                self.write_catalogs(directory, {key: translated}, {key: expected})
                self.assert_glossary_failure(directory, key, 'required_verbatim_keys')
            with self.subTest(key=key, language='en'):
                self.write_catalogs(directory, {key: expected}, {key: expected.lower()})
                self.assert_glossary_failure(directory, key, 'required_verbatim_keys', 'en')
            self.write_catalogs(directory, {key: expected}, {key: expected})
        result = self.run_checker()
        self.assertEqual(result.returncode, 0, result.stdout)

    def test_appearance_names_are_fixed_per_language(self):
        module = run_path(str(CHECKER))
        glossary = module['load_glossary'](GLOSSARY)
        for role, key, zh, en in (
            ('shared', 'appearanceModeLight', '月之亮面', 'Moon bright'),
            ('shared', 'appearanceModeDark', '月之暗面', 'Moon dark'),
            ('gallery', 'shellLight', '月之亮面', 'Moon bright'),
            ('gallery', 'shellDark', '月之暗面', 'Moon dark'),
            ('gallery', 'shellBlack', '纯黑 OLED', 'Pure Black OLED'),
            ('gallery', 'radioCardLight', '月之亮面', 'Moon bright'),
            ('gallery', 'radioCardDark', '月之暗面', 'Moon dark'),
            ('gallery', 'homePairLight', '月之亮面 / 月之暗面', 'Moon bright / Moon dark'),
            ('gallery', 'homePairBlack', '月之暗面 / 纯黑 OLED', 'Moon dark / Pure Black OLED'),
        ):
            with self.subTest(key=key):
                valid = module['glossary_violations'](glossary, role, self.gallery, {key: zh}, {key: en})
                self.assertEqual(list(valid), [])
            for language, source, english in (('zh-Hans', zh + '!', en), ('en', zh, en + '!')):
                with self.subTest(key=key, language=language):
                    errors = module['glossary_violations'](
                        glossary, role, self.gallery, {key: source}, {key: english})
                    self.assertIn((language, key, 'required_verbatim_keys'), [e[:3] for e in errors])

    def test_glossary_examples_self_check(self):
        module = run_path(str(CHECKER))
        glossary = module['load_glossary'](GLOSSARY)
        rules, _, _ = glossary
        unconditional = [rule for rule in rules if rule.en_pattern is None]
        data = json.loads(GLOSSARY.read_text(encoding='utf-8'))

        for approved in data['approved_terms']:
            term = approved['term']
            for rule in unconditional:
                self.assertIsNone(
                    rule.zh_pattern.search(term),
                    f"approved term {term!r} violated forbidden rule {rule.id!r}",
                )

        for rule in rules:
            self.assertTrue(rule.examples, f'rule {rule.id!r} must provide examples')
            for example in rule.examples:
                with self.subTest(rule=rule.id, bad=example['bad']):
                    if rule.en_pattern is not None:
                        self.assertIsNotNone(
                            rule.en_pattern.search(example['en']),
                            f"conditional rule {rule.id!r} en_pattern missed {example['en']!r}",
                        )
                    self.assertIsNotNone(
                        rule.zh_pattern.search(example['bad']),
                        f"rule {rule.id!r} missed bad example {example['bad']!r}",
                    )
                    for other in unconditional:
                        self.assertIsNone(
                            other.zh_pattern.search(example['good']),
                            f"good example {example['good']!r} violated forbidden rule {other.id!r}",
                        )
                    if rule.en_pattern is not None and rule.en_pattern.search(example['en']):
                        self.assertIsNone(
                            rule.zh_pattern.search(example['good']),
                            f"good example {example['good']!r} still violated {rule.id!r}",
                        )

    def test_default_scan_covers_components_gallery_and_uishared(self):
        root = self.gallery.parent
        sources = (Path('ui/menu/item.go'), Path('x/session/item.go'),
                   Path('internal/gallery/menu.go'),
                   Path('internal/uishared/mount/menu.go'))
        for source in sources:
            (root / source).parent.mkdir(parents=True)
            (root / source).write_text(
                'package sample\nconst action = "分支续做"\n', encoding='utf-8',
            )
        main = run_path(str(CHECKER))['main']
        stderr = io.StringIO()
        with patch.dict(main.__globals__, ROOT=root, GLOSSARY=GLOSSARY.resolve()), redirect_stderr(stderr):
            self.assertEqual(main(self.gallery, self.shared), 1)
        for source in sources:
            self.assertIn(
                f"{source}:2: hardcoded Chinese literal violates glossary rule 'fork_mistranslation':",
                stderr.getvalue(),
            )

    def test_go_source_scanner_catches_hardcoded_terms(self):
        go_dir = self.gallery.parent / 'gosrc'
        go_dir.mkdir()
        (go_dir / 'sample.go').write_text(
            'package sample\n'
            '// 工作区 注释不报错\n'
            '/* 语义令牌 块注释也不报错 */\n'
            'const (\n'
            '\tok = "Workspace 正常"\n'
            '\tbadQuoted = "复核语义令牌对比度"\n'
            '\tbadRaw = `当前工作区会话`\n'
            ')\n',
            encoding='utf-8',
        )
        (go_dir / 'sample_test.go').write_text(
            'package sample\nconst ignoredInTests = "工作区"\n',
            encoding='utf-8',
        )
        result = self.run_checker(go_dirs=(go_dir,))
        self.assertNotEqual(result.returncode, 0, result.stdout)
        self.assertIn("sample.go:6: hardcoded Chinese literal violates glossary rule 'token':", result.stdout)
        self.assertIn("sample.go:7: hardcoded Chinese literal violates glossary rule 'workspace':", result.stdout)
        self.assertNotIn('sample_test.go', result.stdout)
        self.assertNotIn('Checking ', result.stdout)

        (go_dir / 'sample.go').write_text(
            'package sample\nconst ok = "Workspace 与语义 Token 正常"\n',
            encoding='utf-8',
        )
        clean = self.run_checker(go_dirs=(go_dir,))
        self.assertEqual(clean.returncode, 0, clean.stdout)

    def test_malformed_glossary_fails(self):
        load_glossary = run_path(str(CHECKER))['load_glossary']
        filename = self.gallery.parent / 'glossary.json'
        good_examples = [{'bad': '示例', 'good': '正例'}]
        for changes, message in (
            ({'approved_terms': []}, 'approved_terms must be a non-empty list'),
            ({'conditional_zh_rules': None}, 'conditional_zh_rules must be a non-empty list'),
            ({'forbidden_zh_patterns': [{'id': 'term', 'pattern': '(', 'reason': 'Example', 'examples': good_examples}]},
             'invalid regex'),
            ({'forbidden_zh_patterns': [{'id': 'term', 'pattern': '示例', 'reason': 'Example'}]},
             'missing fields examples'),
            ({'forbidden_zh_patterns': [{'id': 'term', 'pattern': '示例', 'reason': 'Example',
                                         'examples': good_examples,
                                         'allow_keys': {'examples': ['label']}}]},
             'unknown fields examples'),
            ({'required_verbatim_keys': {'gallery': {'label': False}, 'shared': {'label': 'Label'}}},
             'required_verbatim_keys.gallery must map message keys to strings'),
            ({'required_verbatim_keys': {'gallery': {'label': {'en': 'Label'}}, 'shared': {'label': 'Label'}}},
             'required_verbatim_keys.gallery must map message keys to strings'),
        ):
            with self.subTest(message=message):
                data = json.loads(GLOSSARY.read_text(encoding='utf-8'))
                data.update(changes)
                filename.write_text(json.dumps(data), encoding='utf-8')
                with self.assertRaisesRegex(ValueError, message):
                    load_glossary(filename)

    def test_dead_allowlist_key_fails_in_repo_catalog(self):
        main = run_path(str(CHECKER))['main']
        filename = self.gallery.parent / 'glossary.json'
        data = json.loads(GLOSSARY.read_text(encoding='utf-8'))
        proxy = next(rule for rule in data['forbidden_zh_patterns'] if rule['id'] == 'agent_proxy_disambiguation')
        proxy['allow_keys']['gallery'].append('nonexistentProxyMessage')
        filename.write_text(json.dumps(data), encoding='utf-8')
        stderr = io.StringIO()
        with patch.dict(main.__globals__, GLOSSARY=filename), redirect_stderr(stderr):
            self.assertEqual(main(shared=self.shared, go_dirs=()), 1)
        self.assertIn(
            "internal/gallery/locales/zh-Hans.json: nonexistentProxyMessage "
            "violates glossary rule 'agent_proxy_disambiguation': Remove this allowlist entry for a missing message.",
            stderr.getvalue(),
        )


if __name__ == '__main__':
    unittest.main()
