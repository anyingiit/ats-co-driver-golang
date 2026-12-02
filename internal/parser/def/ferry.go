package def

import (
	"fmt"
	"math"
	"strings"
)

// parseFerryFile converts one ferry def file and matches its connections
// (REQ-PARSER-DEF-012).
func (p *pipeline) parseFerryFile(path string, guard int) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	ferryData := asObject(rootGet(root, "ferryData"))
	if ferryData == nil {
		return nil
	}
	key, ok := firstKey(ferryData)
	if !ok {
		return fmt.Errorf("ferry %s: empty ferryData", path)
	}
	token, err := tokenPart(key, 1)
	if err != nil {
		return err
	}
	value := asObject(ferryData.values[key])
	name, err := requiredString(value, "ferryName")
	if err != nil {
		return err
	}
	ferry := &Ferry{Token: token, Name: name, DLCGuard: guard}
	if localized, ok := asOptionalString(rootGet(value, "ferryNameLocalized")); ok {
		ferry.NameLocalized = localized
	}
	if !dirExists(p.entries, "def/ferry/connection") {
		return fmt.Errorf("missing required def directory def/ferry/connection")
	}
	if err := p.loadFerryConnections(ferry); err != nil {
		return err
	}
	p.result.Ferries.Set(token, ferry)
	return nil
}

// loadFerryConnections scans def/ferry/connection for connections starting at
// the ferry token (REQ-PARSER-DEF-012).
func (p *pipeline) loadFerryConnections(ferry *Ferry) error {
	dir := "def/ferry/connection"
	files, err := p.entries.Files(dir)
	if err != nil {
		return err
	}
	for _, name := range files {
		guard := resolveFerryConnectionGuard(p.log, name)
		root, err := p.readSII(dir + "/" + name)
		if err != nil {
			return err
		}
		connectionData := asObject(rootGet(root, "ferryConnection"))
		if connectionData == nil {
			continue
		}
		key, ok := firstKey(connectionData)
		if !ok {
			continue
		}
		parts := strings.Split(key, ".")
		if len(parts) < 3 {
			continue
		}
		start, end := parts[1], parts[2]
		if start != ferry.Token {
			continue
		}
		value := asObject(connectionData.values[key])
		price, err := requiredFloat(value, "price")
		if err != nil {
			return err
		}
		timeValue, err := requiredFloat(value, "time")
		if err != nil {
			return err
		}
		distance, err := requiredFloat(value, "distance")
		if err != nil {
			return err
		}
		positions := asArray(rootGet(value, "connectionPositions"))
		directions := asArray(rootGet(value, "connectionDirections"))
		if len(positions) != len(directions) {
			warnf(p.log, "position/directions mismatch for %s. skipping.", name)
			continue
		}
		connection := FerryConnection{Token: end, Price: price, Time: timeValue, Distance: distance, DLCGuard: guard}
		for i := range positions {
			pos := asFloatList(positions[i])
			direction := asFloatList(directions[i])
			if len(pos) != 3 || len(direction) != 3 {
				return fmt.Errorf("%s/%s: invalid connection position", dir, name)
			}
			connection.IntermediatePoints = append(connection.IntermediatePoints, FerryConnectionPoint{
				X:        pos[0] / 256,
				Y:        pos[2] / 256,
				Rotation: math.Atan2(direction[2], direction[0]),
			})
		}
		ferry.Connections = append(ferry.Connections, connection)
	}
	return nil
}
