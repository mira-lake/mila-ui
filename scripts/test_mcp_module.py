"""Exercise the stdio command as a consumer with an isolated file proxy."""

import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
import zipfile


ROOT = Path(__file__).resolve().parents[1]
MODULE = 'github.com/mira-lake/mila-ui'
COMMAND = MODULE + '/cmd/mila-ui-mcp'
VERSION = 'v0.9.7'
GO = next(line for line in (ROOT/'go.mod').read_text().splitlines() if line.startswith('go '))
TOOLS = {
    'search_components': {'query': '按钮'},
    'get_component_guide': {'target': 'Button-01'},
    'get_component_api': {'pkg': 'ui/button'},
    'get_component_example': {'target': 'Button-01'},
    'list_theme_tokens': {},
}


def make_proxy(proxy):
    directory = proxy/MODULE/'@v'
    directory.mkdir(parents=True)
    (directory/f'{VERSION}.mod').write_bytes((ROOT/'go.mod').read_bytes())
    (directory/f'{VERSION}.info').write_text(json.dumps({'Version': VERSION, 'Time': '2025-01-01T00:00:00Z'}))
    # Include the command's inputs, excluding nested modules such as internal/gallery.
    with zipfile.ZipFile(directory/f'{VERSION}.zip', 'w') as archive:
        for pattern in ('go.mod', 'cmd/mila-ui-mcp/*.go', 'cmd/mila-ui-mcp/*.json',
                        'internal/catalogref/*.go', 'internal/uikernel/**/*.go', 'ui/**/*.go', 'x/**/*.go',
                        '.agents/skills/mila-ui/references/components/*.md'):
            for path in ROOT.glob(pattern):
                if not path.name.endswith('_test.go'):
                    archive.write(path, f'{MODULE}@{VERSION}/{path.relative_to(ROOT).as_posix()}')


def requests():
    calls = [('initialize', {}), ('tools/list', {})]
    calls.extend(('tools/call', {'name': tool, 'arguments': args}) for tool, args in TOOLS.items())
    return ''.join(json.dumps(dict(jsonrpc='2.0', id=i, method=method, params=params)) + '\n'
                   for i, (method, params) in enumerate(calls))


class MCPModuleTest(unittest.TestCase):
    def test_pinned_module_matches_checkout(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            proxy = base/'proxy'
            make_proxy(proxy)
            app = base/'consumer'
            app.mkdir()
            (app/'go.mod').write_text(f'module example.org/app\n{GO}\nrequire {MODULE} {VERSION}\n')
            env = dict(os.environ, GOMODCACHE=str(base/'cache'), GOWORK='off', GOFLAGS='',
                       GOPROXY=proxy.as_uri(), GOSUMDB='off', GONOPROXY='none', GOTOOLCHAIN='local')

            def invoke(cwd, *args):
                result = subprocess.run(['go', *args], input=requests(), cwd=cwd,
                                        env=env, capture_output=True, text=True)
                self.assertEqual(result.returncode, 0, result.stderr)
                return [json.loads(line)['result'] for line in result.stdout.splitlines()]

            invoke(app, 'mod', 'download', MODULE)
            env['GOPROXY'] = 'off'
            before = {p.name: p.read_bytes() for p in app.iterdir()}
            actual = invoke(app, 'run', COMMAND)
            self.assertEqual(before, {p.name: p.read_bytes() for p in app.iterdir()})
            expected = invoke(ROOT, 'run', './cmd/mila-ui-mcp')
            self.assertEqual(actual[0]['serverInfo']['version'], VERSION)
            self.assertEqual(expected[0]['serverInfo']['version'], 'dev')
            self.assertEqual(actual[1], expected[1])
            self.assertEqual({tool['name'] for tool in actual[1]['tools']}, set(TOOLS))
            self.assertEqual(len(actual), len(TOOLS) + 2)
            for name, got, want in zip(TOOLS, actual[2:], expected[2:], strict=True):
                with self.subTest(name=name):
                    self.assertFalse(got['isError'], got)
                    self.assertTrue(json.loads(got['content'][0]['text']))
                    self.assertEqual(got, want)

            with (app/'go.mod').open('a') as mod:
                mod.write(f'tool {COMMAND}\n')
            invoke(app, 'mod', 'vendor')
            self.assertEqual(invoke(app, 'run', COMMAND), actual)

            local = base/'local'
            local.mkdir()
            (local/'go.mod').write_text(f'module example.org/app\n{GO}\nrequire {MODULE} {VERSION}\n'
                                        f'replace {MODULE} => {json.dumps(str(ROOT))}\n')
            self.assertEqual(invoke(local, 'run', COMMAND), expected)

            (local/'go.mod').write_text(f'module example.org/app\n{GO}\n')
            workspace = local/'go.work'
            workspace.write_text(f'{GO}\nuse .\nuse {json.dumps(str(ROOT))}\n')
            env['GOWORK'] = str(workspace)
            self.assertEqual(invoke(local, 'run', COMMAND), expected)
