# Every Home Assistant core cite at 2026.11.3 in the repo's rows, docs and
# Go comments: the file exists in the export and the last cited line is
# within the file. Prints one line per miss and a summary.
import re, os, sys, glob
REPO = sys.argv[1]
CORE = sys.argv[2]  # .../core (the export's parent of homeassistant/)
TAG = '2026.11.3'
files = sorted(glob.glob(REPO + '/rows/*.yaml')) + [REPO + '/docs/by_design.md', REPO + '/CONCEPT.md', REPO + '/docs/rows.md'] \
    + sorted(glob.glob(REPO + '/*.go')) + sorted(glob.glob(REPO + '/internal/**/*.go', recursive=True))
tok = re.compile(r'((?:homeassistant/)?[\w]+(?:/[\w]+)*\.(?:py|yaml)):\s*((?:\d+(?:-\d+)?)(?:\s*,\s*:?\d+(?:-\d+)?)*)')
def resolve(p):
    for c in ([p] if p.startswith('homeassistant/') else ['homeassistant/components/' + p, 'homeassistant/' + p]):
        if os.path.isfile(os.path.join(CORE, c)):
            return c
    return None
lengths = {}
checked = misses = 0
for f in files:
    if f.endswith('rows_gen.go'):
        continue
    text = open(f).read()
    if f.endswith('.yaml'):
        units = [l for l in text.split('\n') if TAG in l]
    else:
        units = [u for u in re.split(r'\n\s*(?://)?\s*\n', text) if TAG in u]
        if f.endswith('docs/rows.md'):
            units = [u for u in units if not u.lstrip().startswith('|')]
    for u in units:
        flat = re.sub(r'\n\s*(//)?\s*', ' ', u)
        for seg in re.split(r'@?\s*`?' + re.escape(TAG) + r'`?', flat)[:-1]:
            # the cites of this segment: core-looking paths only
            for m in tok.finditer(seg):
                path, ranges = m.group(1), m.group(2)
                if '.ts' in path or path.startswith(('cluster/', 'device/', 'data/', 'packages/', 'src/', 'internal/')):
                    continue
                if 'home-assistant/core' not in seg and 'homeassistant/' not in seg and 'core ' not in seg and 'at `' not in u and ' at ' not in seg:
                    continue
                c = resolve(path)
                checked += 1
                rel = os.path.relpath(f, REPO)
                if c is None:
                    misses += 1
                    print(f'MISS file {rel}: {path}:{ranges}')
                    continue
                if c not in lengths:
                    lengths[c] = sum(1 for _ in open(os.path.join(CORE, c)))
                last = max(int(x) for x in re.findall(r'\d+', ranges))
                if last > lengths[c]:
                    misses += 1
                    print(f'MISS line {rel}: {c}:{ranges} (file has {lengths[c]} lines)')
print(f'checked {checked} core cites at {TAG}, {misses} misses')
