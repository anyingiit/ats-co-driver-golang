#!/usr/bin/env python3
"""Generate build-manifest.json (PIPE-011 / build-system §6.2) for artifacts in --out."""
import argparse, hashlib, json, os, pathlib, subprocess

def sha256(p):
    h = hashlib.sha256()
    with open(p, 'rb') as f:
        for b in iter(lambda: f.read(1 << 20), b''):
            h.update(b)
    return h.hexdigest()

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--out', required=True)
    ap.add_argument('--version', required=True)
    ap.add_argument('--commit', required=True)
    ap.add_argument('--built-at', required=True)
    ap.add_argument('targets', nargs='?', default='host')
    a = ap.parse_args()
    root = pathlib.Path(__file__).resolve().parent.parent
    out = pathlib.Path(a.out)
    artifacts = []
    for p in sorted(out.iterdir()):
        if not p.is_file() or not p.name.startswith('ats-co-driver') or p.name.endswith('.json'):
            continue
        artifacts.append({'id': p.name, 'path': p.name, 'size': p.stat().st_size, 'sha256': sha256(p)})
    inputs = {}
    am = root / 'assets/asset-manifest.json'
    if am.is_file(): inputs['assetsManifestSHA256'] = sha256(am)
    gs = root / 'go.sum'
    if gs.is_file(): inputs['goSumSHA256'] = sha256(gs)
    gover = subprocess.run(['go', 'version'], capture_output=True, text=True).stdout.strip()
    doc = {'schemaVersion': 1, 'version': a.version, 'commit': a.commit, 'builtAt': a.built_at,
           'targets': a.targets, 'artifacts': artifacts, 'inputs': inputs,
           'toolchain': {'goVersion': gover, 'os': os.uname().sysname.lower(), 'arch': os.uname().machine}}
    with open(out / 'build-manifest.json', 'w') as f:
        json.dump(doc, f, indent=2); f.write('\n')
    print(json.dumps({'artifacts': len(artifacts), 'manifest': str(out / 'build-manifest.json'), 'version': a.version}))

if __name__ == '__main__':
    main()
