// Package nav implements the navigation domain: route key codec, projection/geo/scale,
// bearing correction (ADR-006), route search/aggregation, step/guidance, search, session
// progress/ETA/trip/rest/delivery, route events, map lookup, junction/voice and WS contracts.
// A* route search is consumed from internal/libs (W1); the package keeps a small
// deterministic Dijkstra fallback for the sealed mini-map fixture until W1 lands.
package nav
