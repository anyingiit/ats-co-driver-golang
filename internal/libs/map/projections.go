package libsmap

import "ats-co-driver/internal/libs/proj"

// REQ-MAP-050: projection surface (ADR-017 unit chain; LCC per-axis factors).

func FromAtsCoordsToWgs84(x, y float64) [2]float64      { return proj.FromAtsCoordsToWgs84(x, y) }
func FromWgs84ToAtsCoords(lon, lat float64) [2]float64  { return proj.FromWgs84ToAtsCoords(lon, lat) }
func FromEts2CoordsToWgs84(x, y float64) [2]float64     { return proj.FromEts2CoordsToWgs84(x, y) }
func FromWgs84ToEts2Coords(lon, lat float64) [2]float64 { return proj.FromWgs84ToEts2Coords(lon, lat) }
func IsEts2UK(x, y float64) bool                        { return proj.IsEts2UK(x, y) }
func ToMillis2Decimals(v float64) float64               { return proj.Round10(v) }
