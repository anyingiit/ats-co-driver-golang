package def

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	pmgFromPPDPattern = regexp.MustCompile("(_spawn|_roof_trigger_rt|_rt|_trigger)?\\.ppd$")
	pmgFromPMDPattern = regexp.MustCompile("\\.pmd$")
	buildingPattern   = regexp.MustCompile("^model2?/building/")
	panoramaPattern   = regexp.MustCompile("^model2?/panorama/.*building")
)

// processPrefabJson parses the prefabModel pattern record of one def/world file
// (REQ-PARSER-DEF-014).
func (p *pipeline) processPrefabJson(root *jsonObject) error {
	prefabModel := asObject(rootGet(root, "prefabModel"))
	if prefabModel == nil {
		return nil
	}
	for _, key := range prefabModel.Keys() {
		value := asObject(prefabModel.values[key])
		token, err := tokenPart(key, 1)
		if err != nil {
			return err
		}
		prefabDesc, err := requiredString(value, "prefabDesc")
		if err != nil {
			return err
		}
		path := strings.TrimPrefix(prefabDesc, "/")
		data, err := p.entries.Read(path)
		if err != nil {
			warnf(p.log, "could not find prefab file for %s", token)
			continue
		}
		desc, err := p.parsePPD(data)
		if err != nil {
			return fmt.Errorf("prefab %s (%s): %w", token, path, err)
		}
		if desc.HasPolygon() {
			pmgPath := pmgFromPPDPattern.ReplaceAllString(path, ".pmg")
			if !fileExists(p.entries, pmgPath) {
				warnf(p.log, "could not find pmg file %s for %s (%s)", pmgPath, token, path)
			}
		}
		desc.Token = token
		desc.Path = path
		p.result.Prefabs.Set(token, desc)
	}
	return nil
}

// processModelJson parses the modelDef pattern record of one def/world file
// (REQ-PARSER-DEF-015).
func (p *pipeline) processModelJson(root *jsonObject) error {
	modelDef := asObject(rootGet(root, "modelDef"))
	if modelDef == nil {
		return nil
	}
	for _, key := range modelDef.Keys() {
		value := asObject(modelDef.values[key])
		token, err := tokenPart(key, 1)
		if err != nil {
			return err
		}
		if vegetation, ok := asOptionalString(rootGet(value, "vegetationModel")); ok && vegetation != "" {
			p.result.Vegetation.Add(token)
		}
		modelDescValue, ok := value.Get("modelDesc")
		if !ok || modelDescValue == nil {
			continue
		}
		modelDesc := asString(modelDescValue)
		if modelDesc == "" {
			continue
		}
		path := strings.TrimPrefix(modelDesc, "/")
		if !strings.HasSuffix(path, ".pmd") {
			continue
		}
		if !buildingPattern.MatchString(path) && !panoramaPattern.MatchString(path) {
			continue
		}
		pmgPath := pmgFromPMDPattern.ReplaceAllString(path, ".pmg")
		data, err := p.entries.Read(pmgPath)
		if err != nil {
			warnf(p.log, "could not find pmg file %s for %s", pmgPath, token)
			continue
		}
		desc, err := p.parsePMG(data)
		if err != nil {
			return fmt.Errorf("model %s (%s): %w", token, pmgPath, err)
		}
		desc.Token = token
		desc.Path = path
		p.result.Models.Set(token, desc)
	}
	return nil
}

// processSignJson parses the signModel pattern record of one def/world file
// (REQ-PARSER-DEF-016).
func (p *pipeline) processSignJson(root *jsonObject) error {
	signModel := asObject(rootGet(root, "signModel"))
	if signModel == nil {
		return nil
	}
	for _, key := range signModel.Keys() {
		value := asObject(signModel.values[key])
		token, err := tokenPart(key, 1)
		if err != nil {
			return err
		}
		modelDesc, err := requiredString(value, "modelDesc")
		if err != nil {
			return err
		}
		name := modelDesc
		if idx := strings.LastIndex(name, "/"); idx >= 0 {
			name = name[idx+1:]
		}
		if len(name) > 4 {
			name = name[:len(name)-4]
		}
		name = strings.ReplaceAll(name, "_", " ")
		sign := &SignDescription{
			Token: token, Name: name, ModelDesc: modelDesc,
			Category: asString(rootGet(value, "category")),
			Editable: asString(rootGet(value, "editable")) == "true",
		}
		p.result.Signs.Set(token, sign)
	}
	return nil
}

// processRoadLookJson parses the roadLook pattern record of one def/world file
// (REQ-PARSER-DEF-017).
func (p *pipeline) processRoadLookJson(root *jsonObject) error {
	roadLook := asObject(rootGet(root, "roadLook"))
	if roadLook == nil {
		return nil
	}
	for _, key := range roadLook.Keys() {
		value := asObject(roadLook.values[key])
		token, err := tokenPart(key, 1)
		if err != nil {
			return err
		}
		name, err := requiredString(value, "name")
		if err != nil {
			return err
		}
		look := &RoadLook{
			Token:      token,
			Name:       name,
			LanesLeft:  asStringList(rootGet(value, "lanesLeft")),
			LanesRight: asStringList(rootGet(value, "lanesRight")),
		}
		if offset, ok := asOptionalFloat(rootGet(value, "roadOffset")); ok {
			look.Offset = &offset
		}
		if shoulder, ok := asOptionalFloat(rootGet(value, "shoulderSpaceLeft")); ok {
			look.ShoulderSpaceLeft = &shoulder
		}
		if shoulder, ok := asOptionalFloat(rootGet(value, "shoulderSpaceRight")); ok {
			look.ShoulderSpaceRight = &shoulder
		}
		leftOffsets := asNumberPairs(rootGet(value, "laneOffsetsLeft"))
		rightOffsets := asNumberPairs(rootGet(value, "laneOffsetsRight"))
		if look.Offset != nil && *look.Offset == 0 && len(look.LanesLeft) > 1 && len(look.LanesRight) > 1 {
			laneOffset := 0.0
			for _, pair := range append(append([][2]float64{}, leftOffsets...), rightOffsets...) {
				if pair[0] > laneOffset {
					laneOffset = pair[0]
				}
			}
			look.LaneOffset = &laneOffset
			look.Offset = nil
		}
		p.result.RoadLooks.Set(token, look)
	}
	return nil
}

// asNumberPairs reads number[2][] values (lane offsets).
func asNumberPairs(v any) [][2]float64 {
	arr := asArray(v)
	out := make([][2]float64, 0, len(arr))
	for _, item := range arr {
		pair := asFloatList(item)
		if len(pair) < 1 {
			continue
		}
		var entry [2]float64
		entry[0] = pair[0]
		if len(pair) > 1 {
			entry[1] = pair[1]
		}
		out = append(out, entry)
	}
	return out
}
