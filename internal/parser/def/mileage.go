package def

import (
	"fmt"
	"strings"
)

// parseMileageTargets reads the fixed def/sign/mileage_targets.sii file
// (REQ-PARSER-DEF-029).
func (p *pipeline) parseMileageTargets() error {
	root, err := p.readSII("def/sign/mileage_targets.sii")
	if err != nil {
		return err
	}
	targets := asObject(rootGet(root, "mileageTarget"))
	if targets == nil {
		return nil
	}
	for _, key := range targets.Keys() {
		value := asObject(targets.values[key])
		token, err := tokenPart(key, 1)
		if err != nil {
			return err
		}
		target := &MileageTarget{Token: token}
		if target.EditorName, err = requiredString(value, "editorName"); err != nil {
			return err
		}
		if target.DefaultName, err = requiredString(value, "defaultName"); err != nil {
			return err
		}
		if target.DistanceOffset, err = requiredFloat(value, "distanceOffset"); err != nil {
			return err
		}
		if names := asArray(rootGet(value, "names")); names != nil {
			target.NameVariants = asStringList(rootGet(value, "names"))
		}
		position, hasPosition := asFloatTuple(rootGet(value, "position"))
		switch {
		case hasPosition:
			x, y := round2(position[0]), round2(position[2])
			target.X = &x
			target.Y = &y
		default:
			if nodeUID, ok := asOptionalUint64(rootGet(value, "nodeUid")); ok {
				target.NodeUID = &nodeUID
			} else {
				debugf(p.log, "skipping mileage target (no position, nor uid) %s", token)
				continue
			}
		}
		if radius, ok := asOptionalFloat(rootGet(value, "searchRadius")); ok && radius >= 0 {
			target.SearchRadius = &radius
		}
		p.result.MileageTargets.Set(token, target)
	}
	return nil
}

// parseRoutes reads special transport routes when oversize offers exist
// (REQ-PARSER-DEF-028).
func (p *pipeline) parseRoutes() error {
	if !containsString(p.files, "oversize_offer_data.sii") {
		infof(p.log, "skipping parsing of special transport routes")
		return nil
	}
	offersRoot, err := p.readSII("def/oversize_offer_data.sii")
	if err != nil {
		return err
	}
	offers := asObject(rootGet(offersRoot, "oversizeOfferData"))
	if offers == nil {
		return nil
	}
	for _, name := range p.files {
		if !routeFilePattern.MatchString(name) {
			continue
		}
		routeRoot, err := p.readSII("def/route.sii")
		if err != nil {
			return err
		}
		routeData := asObject(rootGet(routeRoot, "routeData"))
		if routeData == nil {
			continue
		}
		for _, key := range routeData.Keys() {
			value := asObject(routeData.values[key])
			token, err := tokenPart(key, 1)
			if err != nil {
				return err
			}
			fromCity, err := requiredString(value, "fromCity")
			if err != nil {
				return err
			}
			toCity, err := requiredString(value, "toCity")
			if err != nil {
				return err
			}
			route := &Route{Token: token, FromCity: fromCity, ToCity: toCity, raw: propertiesToKVList(value)}
			for _, offerKey := range offers.Keys() {
				offer := asObject(offers.values[offerKey])
				if asString(rootGet(offer, "route")) != key {
					continue
				}
				cargo := asString(rootGet(offer, "cargo"))
				parts := strings.Split(cargo, ".")
				if len(parts) > 1 {
					route.CargoTokens = append(route.CargoTokens, parts[1])
				}
			}
			p.result.Routes.Set(token, route)
		}
	}
	return nil
}

// parsePhotoAlbum collects photo album item locale tokens keyed by object uid
// (REQ-PARSER-DEF-001/030 viewpoints).
func (p *pipeline) parsePhotoAlbum() error {
	files, err := p.entries.Files("def/photo_album")
	if err != nil {
		return err
	}
	for _, name := range files {
		if !strings.HasSuffix(name, ".sui") && !strings.HasSuffix(name, ".sii") {
			continue
		}
		root, err := p.readSII("def/photo_album/" + name)
		if err != nil {
			return err
		}
		items := asObject(rootGet(root, "photoAlbumItem"))
		if items == nil {
			continue
		}
		for _, key := range items.Keys() {
			value := asObject(items.values[key])
			localeToken := asString(rootGet(value, "name"))
			if localeToken == "" {
				continue
			}
			for _, uidValue := range asArray(rootGet(value, "objectsUid")) {
				uid, ok := asOptionalUint64(uidValue)
				if !ok {
					continue
				}
				p.result.Viewpoints.Set(uid, localeToken)
			}
		}
	}
	return nil
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

var _ = fmt.Sprintf
