package def

import (
	"fmt"
	"strings"
)

// parseCityFile converts one city def file (REQ-PARSER-DEF-006).
func (p *pipeline) parseCityFile(path string, guard int) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	cityData := asObject(rootGet(root, "cityData"))
	if cityData == nil {
		return nil
	}
	key, value, err := singleEntry(cityData)
	if err != nil {
		return err
	}
	token, err := tokenPart(key, 1)
	if err != nil {
		return err
	}
	name, ok := asOptionalString(rootGet(value, "cityName"))
	if !ok {
		return fmt.Errorf("city %s: missing cityName", path)
	}
	nameLocalized, ok := asOptionalString(rootGet(value, "cityNameLocalized"))
	if !ok {
		return fmt.Errorf("city %s: missing cityNameLocalized", path)
	}
	country, ok := asOptionalString(rootGet(value, "country"))
	if !ok {
		return fmt.Errorf("city %s: missing country", path)
	}
	city := &City{Token: token, Name: name, NameLocalized: nameLocalized, CountryToken: country}
	if population, ok := asOptionalFloat(rootGet(value, "population")); ok {
		city.Population = population
	}
	city.DLCGuard = guard
	p.result.Cities.Set(token, city)
	return nil
}

// parseCountryFile converts one country def file and reads its speed limits
// (REQ-PARSER-DEF-007/008).
func (p *pipeline) parseCountryFile(path string) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	countryData := asObject(rootGet(root, "countryData"))
	if countryData == nil {
		return nil
	}
	key, value, err := singleEntry(countryData)
	if err != nil {
		return err
	}
	token, err := tokenPart(key, 2)
	if err != nil {
		return err
	}
	country := &Country{Token: token, TruckSpeedLimits: NewOrdered[SpeedLimitEntry]()}
	if country.Name, err = requiredString(value, "name"); err != nil {
		return err
	}
	if country.NameLocalized, err = requiredString(value, "nameLocalized"); err != nil {
		return err
	}
	if country.Code, err = requiredString(value, "countryCode"); err != nil {
		return err
	}
	if country.TimeZoneName, err = requiredString(value, "timeZoneName"); err != nil {
		return err
	}
	if country.ID, err = requiredFloat(value, "countryId"); err != nil {
		return err
	}
	if country.FuelPrice, err = requiredFloat(value, "fuelPrice"); err != nil {
		return err
	}
	if country.TimeZone, err = requiredFloat(value, "timeZone"); err != nil {
		return err
	}
	pos, ok := asFloatTuple(rootGet(value, "pos"))
	if !ok {
		return fmt.Errorf("country %s: invalid pos", path)
	}
	country.X = pos[0]
	country.Y = pos[2]
	areas := asArray(rootGet(value, "secondaryTimeZoneArea"))
	zones := asFloatList(rootGet(value, "secondaryTimeZone"))
	for i, areaValue := range areas {
		area := asFloatList(areaValue)
		if len(area) != 4 {
			return fmt.Errorf("country %s: invalid secondary time zone area", path)
		}
		zone := 0.0
		if i < len(zones) {
			zone = zones[i]
		}
		country.SecondaryTimeZones = append(country.SecondaryTimeZones, SecondaryTimeZone{
			Extent:   [4]float64{area[0], area[2], area[1], area[3]},
			TimeZone: zone,
		})
	}
	limitsPath := strings.Replace(path, ".sui", "/speed_limits.sii", 1)
	if err := p.parseSpeedLimits(limitsPath, country); err != nil {
		return err
	}
	p.result.Countries.Set(token, country)
	return nil
}

// parseSpeedLimits reads the per-country truck speed limits
// (REQ-PARSER-DEF-008).
func (p *pipeline) parseSpeedLimits(path string, country *Country) error {
	root, err := p.readSII(path)
	if err != nil {
		return err
	}
	limits := asObject(rootGet(root, "countrySpeedLimit"))
	if limits == nil {
		return fmt.Errorf("speed limits %s: missing countrySpeedLimit", path)
	}
	truckValue, ok := limits.Get(".speed_limit.truck")
	if !ok {
		return fmt.Errorf("speed limits %s: missing truck limits", path)
	}
	truck := asObject(truckValue)
	if truck == nil {
		return fmt.Errorf("speed limits %s: invalid truck limits", path)
	}
	classes := asStringList(rootGet(truck, "laneSpeedClass"))
	limit := asFloatList(rootGet(truck, "limit"))
	maxLimit := asFloatList(rootGet(truck, "maxLimit"))
	urbanLimit := asFloatList(rootGet(truck, "urbanLimit"))
	if len(limit) != len(classes) || len(maxLimit) != len(classes) || len(urbanLimit) != len(classes) {
		warnf(p.log, "speed limit array length mismatch (%d classes; %d/%d/%d values); padding",
			len(classes), len(limit), len(maxLimit), len(urbanLimit))
	}
	for i, class := range classes {
		key, err := toLaneSpeedClass(class)
		if err != nil {
			return err
		}
		country.TruckSpeedLimits.Set(key, SpeedLimitEntry{
			Limit:      at(limit, i),
			MaxLimit:   at(maxLimit, i),
			UrbanLimit: at(urbanLimit, i),
		})
	}
	return nil
}

// at implements the P1 at(array, index) padding helper (REQ-PARSER-DEF-008).
func at(values []float64, index int) float64 {
	if len(values) == 0 {
		return 0
	}
	if index >= len(values) {
		index = len(values) - 1
	}
	return values[index]
}
