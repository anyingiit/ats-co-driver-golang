package map_test

import "testing"

// REQ: REQ-MAP-019
// IFACE: docs/05-interfaces/map.ts#SpriteSheetBuilder
// TBD: TBD-MAP-019a
// GOLDEN: G-06/sprites-coordinates.json, G-06/expected-sha256.json
// FIXTURE:
func TestGoTestMAP_019_SpriteSheetSchema(t *testing.T) {
	runMAPREQ(t, "REQ-MAP-019")
}
