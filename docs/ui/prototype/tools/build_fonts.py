#!/usr/bin/env python3
"""生成 web/fonts.css（内嵌 woff 子集）并把 ICONS / SHAPES 写进 app.js 的生成区。

用法：python3 web/tools/build_fonts.py
扫描 app.js 和 index.html 里用到的图标名：
  ic('name' ...)（含三元表达式里的两个名字）、icon: 'name'、data-ic="name"
图标用码点渲染（不用连字），字体子集只含这些码点。
字体源：../fonts/MSR.ttf（Material Symbols Rounded）和 ../fonts/RobotoFlex.ttf。
"""
import base64, io, json, os, re, sys
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer
from fontTools import subset

WEB = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ROOT = os.path.dirname(WEB)
FONTS = os.path.join(ROOT, 'fonts')
SHAPES_JSON = os.environ.get('SHAPES_JSON', '/workspace/work/m3-browser/shapes.json')

app = open(os.path.join(WEB, 'app.js'), encoding='utf-8').read()
html = open(os.path.join(WEB, 'index.html'), encoding='utf-8').read()
body = re.sub(r'// @@GENERATED-BEGIN.*?// @@GENERATED-END', '', app, flags=re.S)

f = TTFont(os.path.join(FONTS, 'MSR.ttf'), lazy=False)
rev = {}
for cp, g in f.getBestCmap().items():
    rev.setdefault(g, cp)

cands = set()
for m in re.finditer(r'\bic\(([^,)]*)', body):          # ic( 的第一个参数
    cands |= set(re.findall(r"'([a-z0-9_]+)'", m.group(1)))
cands |= set(re.findall(r"\bicon:\s*'([a-z0-9_]+)'", body))
cands |= set(re.findall(r'data-ic="([a-z0-9_]+)"', html + body))
names = sorted(n for n in cands if n in rev)
skipped = sorted(n for n in cands if n not in rev)
if skipped:
    print('非图标名（已忽略）:', ' '.join(skipped))

o = subset.Options(); o.layout_features = []; o.notdef_outline = True; o.name_IDs = []
s = subset.Subsetter(o); s.populate(unicodes=[rev[n] for n in names]); s.subset(f)
f = instancer.instantiateVariableFont(f, {'GRAD': 0, 'opsz': 24, 'wght': 400})  # 保留 FILL 轴
b = io.BytesIO(); f.flavor = 'woff'; f.save(b); ms = b.getvalue()

r = TTFont(os.path.join(FONTS, 'RobotoFlex.ttf'), lazy=False)
uni = list(range(0x20, 0x7f)) + [0xb7, 0x2013, 0x2014, 0x2018, 0x2019, 0x201c, 0x201d, 0x2026, 0x2192, 0x2212]
o2 = subset.Options(); o2.name_IDs = []
s2 = subset.Subsetter(o2); s2.populate(unicodes=uni); s2.subset(r)
r = instancer.instantiateVariableFont(r, {a.axisTag: a.defaultValue for a in r['fvar'].axes if a.axisTag != 'wght'})
b = io.BytesIO(); r.flavor = 'woff'; r.save(b); rf = b.getvalue()

css = ('/* 由 tools/build_fonts.py 生成。Material Symbols Rounded 与 Roboto Flex 子集，均为 Apache-2.0 / OFL 许可。 */\n'
       '@font-face{font-family:MS;font-style:normal;font-weight:400;font-display:block;src:url(data:font/woff;base64,' + base64.b64encode(ms).decode() + ') format("woff")}\n'
       '@font-face{font-family:RF;font-style:normal;font-weight:100 1000;font-display:swap;unicode-range:U+0020-007E,U+00B7,U+2013-2014,U+2018-2019,U+201C-201D,U+2026,U+2192,U+2212;src:url(data:font/woff;base64,' + base64.b64encode(rf).decode() + ') format("woff")}\n')
open(os.path.join(WEB, 'fonts.css'), 'w', encoding='utf-8').write(css)

shapes = json.load(open(SHAPES_JSON))
used = sorted(k for k in shapes if ("'" + k + "'") in body) + ['circle']
used = sorted(set(used))
gen = ('// @@GENERATED-BEGIN（由 tools/build_fonts.py 生成，勿手改）\n'
       'const ICONS = ' + json.dumps({n: rev[n] for n in names}, separators=(',', ':')) + ';\n'
       'const SHAPES = ' + json.dumps({k: shapes[k] for k in used}, separators=(',', ':')) + ';\n'
       '// @@GENERATED-END')
app2 = re.sub(r'// @@GENERATED-BEGIN.*?// @@GENERATED-END', lambda m: gen, app, flags=re.S)
open(os.path.join(WEB, 'app.js'), 'w', encoding='utf-8').write(app2)
print(f'icons={len(names)} shapes={len(used)} MS={len(ms)}B RF={len(rf)}B fonts.css={len(css)}B')
print('图标:', ' '.join(names))
