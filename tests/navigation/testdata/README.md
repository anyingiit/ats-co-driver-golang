# P3-WP3 navigation testdata

- nav-test-id-map.json: every Go test -> TBD id -> REQ (red-gate inventory).
- synthetic-graph.json: minimal 5-node v0 synthetic graph (mixed DLC guards, one-way, service area); local smoke only.
- Golden v1 comes from sealed assets/golden: G-01 uid, G-02 LCC (ADR-017), G-03 A*, G-04 prefab/linestring, G-05 graph/geojson, G-09 plugin state, fixtures/mini-map + fixtures/telemetry; ADR-006 bearing also uses docs/evidence/bug2-bearing-samples.json.
- Missing golden: junction/voice vectors and full route-step/guidance end-to-end tapes (P3 follow-up / P5 real-map).
