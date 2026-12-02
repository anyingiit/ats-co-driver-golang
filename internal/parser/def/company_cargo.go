package def

import (
	"fmt"
	"strings"

	"ats-co-driver/internal/libs/jsonx"
)

// parseCompanyFile converts one company def file and loads its editor/in/out
// subdirectory data (REQ-PARSER-DEF-009).
func (p *pipeline) parseCompanyFile(path string, guard int) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	permanent := asObject(rootGet(root, "companyPermanent"))
	if permanent == nil {
		return fmt.Errorf("company %s: missing companyPermanent", path)
	}
	key, ok := firstKey(permanent)
	if !ok {
		return fmt.Errorf("company %s: empty companyPermanent", path)
	}
	token, err := tokenPart(key, 2)
	if err != nil {
		return err
	}
	value := asObject(permanent.values[key])
	name, err := requiredString(value, "name")
	if err != nil {
		return err
	}
	company := &Company{Token: token, Name: name, DLCGuard: guard}
	if company.CityTokens, err = p.loadCityCompanies(token); err != nil {
		return err
	}
	if company.CargoInTokens, err = p.loadCargoDefs(token, "in"); err != nil {
		return err
	}
	if company.CargoOutTokens, err = p.loadCargoDefs(token, "out"); err != nil {
		return err
	}
	p.result.Companies.Set(token, company)
	return nil
}

// loadCityCompanies reads def/company/<token>/editor (REQ-PARSER-DEF-009).
func (p *pipeline) loadCityCompanies(token string) ([]string, error) {
	dir := "def/company/" + token + "/editor"
	if !dirExists(p.entries, dir) {
		return nil, nil
	}
	files, err := p.entries.Files(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, name := range files {
		root, err := p.readSII(dir + "/" + name)
		if err != nil {
			return nil, err
		}
		companyDef := asObject(rootGet(root, "companyDef"))
		if companyDef == nil {
			return nil, fmt.Errorf("%s/%s: missing companyDef", dir, name)
		}
		for _, key := range companyDef.Keys() {
			value := asObject(companyDef.values[key])
			city, err := requiredString(value, "city")
			if err != nil {
				return nil, err
			}
			out = append(out, city)
		}
	}
	return out, nil
}

// loadCargoDefs reads def/company/<token>/in|out (REQ-PARSER-DEF-009).
func (p *pipeline) loadCargoDefs(token, kind string) ([]string, error) {
	dir := "def/company/" + token + "/" + kind
	if !dirExists(p.entries, dir) {
		return nil, nil
	}
	files, err := p.entries.Files(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, name := range files {
		root, err := p.readSII(dir + "/" + name)
		if err != nil {
			return nil, err
		}
		cargoDef := asObject(rootGet(root, "cargoDef"))
		if cargoDef == nil {
			return nil, fmt.Errorf("%s/%s: missing cargoDef", dir, name)
		}
		for _, key := range cargoDef.Keys() {
			value := asObject(cargoDef.values[key])
			cargo, err := requiredString(value, "cargo")
			if err != nil {
				return nil, err
			}
			out = append(out, cargo)
		}
	}
	return out, nil
}

// completeCompanyDirs fills in companies that only have a def/company
// subdirectory entry (REQ-PARSER-DEF-010).
func (p *pipeline) completeCompanyDirs() error {
	subdirs, err := p.entries.Subdirectories("def/company")
	if err != nil {
		return err
	}
	for _, token := range subdirs {
		if p.result.Companies.Has(token) {
			continue
		}
		var name string
		switch {
		case strings.HasPrefix(token, "pt_trk_"):
			name = "Peterbilt"
		case strings.HasPrefix(token, "kw_trk_"):
			name = "Kenworth"
		case strings.HasPrefix(token, "ws_trk_"):
			name = "Western Star"
		default:
			warnf(p.log, "%s has no company info", token)
			continue
		}
		p.result.Companies.Set(token, &Company{Token: token, Name: name})
	}
	return nil
}

// parseCargoFile converts one cargo def file (REQ-PARSER-DEF-011).
func (p *pipeline) parseCargoFile(path string, guard int) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	cargoData := asObject(rootGet(root, "cargoData"))
	if cargoData == nil {
		return fmt.Errorf("cargo %s: missing cargoData", path)
	}
	key, ok := firstKey(cargoData)
	if !ok {
		return fmt.Errorf("cargo %s: empty cargoData", path)
	}
	token, err := tokenPart(key, 1)
	if err != nil {
		return err
	}
	value := asObject(cargoData.values[key])
	rawName, err := requiredString(value, "name")
	if err != nil {
		return err
	}
	cargo := &Cargo{
		Token: token,
		Name:  strings.ReplaceAll(strings.ReplaceAll(rawName, "@", ""), "_", " "),
	}
	if strings.HasPrefix(rawName, "@@") {
		cargo.NameLocalized = rawName
	}
	if cargo.Fragility, ok = asOptionalFloat(rootGet(value, "fragility")); !ok {
		cargo.Fragility = 0
	}
	if cargo.Volume, ok = asOptionalFloat(rootGet(value, "volume")); !ok {
		return fmt.Errorf("cargo %s: missing volume", path)
	}
	if cargo.Mass, ok = asOptionalFloat(rootGet(value, "mass")); !ok {
		return fmt.Errorf("cargo %s: missing mass", path)
	}
	if cargo.UnitRewardPerKm, ok = asOptionalFloat(rootGet(value, "unitRewardPerKm")); !ok {
		return fmt.Errorf("cargo %s: missing unitRewardPerKm", path)
	}
	if cargo.UnitLoadTime, ok = asOptionalFloat(rootGet(value, "unitLoadTime")); !ok {
		cargo.UnitLoadTime = 0
	}
	bodyTypes := asStringList(rootGet(value, "bodyTypes"))
	if len(bodyTypes) == 0 {
		return fmt.Errorf("cargo %s: missing bodyTypes", path)
	}
	cargo.BodyTypes = bodyTypes
	cargo.Group = asStringList(rootGet(value, "group"))
	cargo.Overweight = asString(rootGet(value, "overweight")) == "true"
	cargo.Valuable = asString(rootGet(value, "valuable")) == "true"
	cargo.DLCGuard = guard
	cargo.Raw = propertiesToKVList(value)
	p.result.Cargoes.Set(token, cargo)
	return nil
}

// propertiesToKVList converts SII object properties to ordered JSON values.
func propertiesToKVList(obj *jsonObject) jsonx.KVList {
	out := make(jsonx.KVList, 0, obj.Len())
	for _, key := range obj.Keys() {
		out = append(out, jsonx.KV{Key: key, Value: toJSONValue(obj.values[key])})
	}
	return out
}

func toJSONValue(v any) any {
	switch x := v.(type) {
	case *jsonObject:
		return propertiesToKVList(x)
	case []any:
		out := make([]any, 0, len(x))
		for _, item := range x {
			out = append(out, toJSONValue(item))
		}
		return out
	default:
		return v
	}
}
