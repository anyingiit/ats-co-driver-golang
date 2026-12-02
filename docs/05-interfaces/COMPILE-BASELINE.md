# Interface compile baseline (generated)

- Source: `docs/refactor/05-interfaces/*.ts` (P2 validated: 0 TypeScript errors).
- Baseline timestamp: P2-W2 closure (2026-12-03).
- Validation command (from a machine with Node/TypeScript):

  ```bash
  npx -y typescript@5 tsc --noEmit --strict --target ES2022 --module ESNext \
    --moduleResolution bundler --skipLibCheck docs/05-interfaces/server.ts
  ```

  Expected: exit 0, no diagnostics. `docs/05-interfaces/tsconfig.cleanroom.json`
  can be used by editors / `tsc -p` for the same check.
- Interface file sha256 (drift detection; also enforced by `--check`):

| file | sha256 |
|---|---|
| `build.ts` | `7a3b6ebd971809cc12cd1e3d18045968614bc0588929cdec183bfc5e66b1af3a` |
| `generator.ts` | `17befda64207fc9dd84eb776c496a78446799fab219e59f4175bd25fc2e969e6` |
| `launcher.ts` | `67d5c7b5dcd014c1049ccdf5a872383ae58edaec30dc2404f99d581be963a5c7` |
| `libs.ts` | `a91945a86bd023d5a7e96579a39f2d378b95a349c89d855a8d713cae73c2f31a` |
| `map-data-appendix.ts` | `bd4ab9386b8b528f8104158494545455bf5fb0ae66397121f03b8776b8d8d359` |
| `map-data.ts` | `6912d976cc9ff80854ae404b0a7418c04be11966b694924dd44da8f164d37a7e` |
| `map.ts` | `6aff83967251189f4a8351b981a72a00f7710bd9293055a9237ae27a36730d68` |
| `navigation.ts` | `5a3bbd09a63982ebc255e1b5c908c304204bb28c6103586f901f5dbb8000ec95` |
| `parser.ts` | `ac53656f13cefd9cae7bb3ec199fbf6f106c923ce5c005ec24f8add6d98a77c4` |
| `platform.ts` | `3a3fc080f52c4bdb2899e26be7e04a66f26a14304475f7e8d07bee2264d03c5e` |
| `plugin.ts` | `e0bfa2257ee206d5c8e02fec63fd7365b35edcebbb1ba867b23528c3fcfbde43` |
| `protocol.ts` | `315f5015da320de18e6d186042f45df399e413a21c588e4ef0ae4b791d0a9ca2` |
| `server.ts` | `c25ac635c3383b223cc7e64522c8b561a4de06977e258a34485b672fe78a7e5b` |
| `web.ts` | `4bb8426c9a3fdef32af9657bbfaf9a60222ace3768a3bb4b979800ea4127fe59` |
