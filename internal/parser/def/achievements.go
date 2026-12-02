package def

import (
	"fmt"
	"strings"
)

// parseAchievements collects def/achievements*.sii files and converts each in
// file order (REQ-PARSER-DEF-018..027).
func (p *pipeline) parseAchievements() error {
	for _, name := range p.files {
		if !achievementsFilePattern.MatchString(name) {
			continue
		}
		root, err := p.readSII("def/" + name)
		if err != nil {
			return err
		}
		if err := p.processAchievementsFile(root); err != nil {
			return err
		}
	}
	return nil
}

// processAchievementsFile applies the achievement converters in the required
// execution order (REQ-PARSER-DEF-024).
func (p *pipeline) processAchievementsFile(root *jsonObject) error {
	if err := p.processVisitCityData(root); err != nil {
		return err
	}
	if err := p.processDeliveryLogData(root); err != nil {
		return err
	}
	if err := p.processDeliveryCompanies(root); err != nil {
		return err
	}
	if err := p.processEachCompanyData(root); err != nil {
		return err
	}
	if err := p.processTriggerData(root); err != nil {
		return err
	}
	if err := p.processDeliverCargoData(root); err != nil {
		return err
	}
	if err := p.processEachDeliveryPoint(root); err != nil {
		return err
	}
	if err := p.processSpecialTransport(root); err != nil {
		return err
	}
	if err := p.processFerryData(root); err != nil {
		return err
	}
	if err := p.processDeliveryPointCities(root); err != nil {
		return err
	}
	return p.processLimitData(root)
}

func eachRecord(root *jsonObject, key string, fn func(name string, value *jsonObject) error) error {
	record := asObject(rootGet(root, key))
	if record == nil {
		return nil
	}
	for _, entryKey := range record.Keys() {
		value := asObject(record.values[entryKey])
		if value == nil {
			continue
		}
		if err := fn(entryKey, value); err != nil {
			return err
		}
	}
	return nil
}

func (p *pipeline) processVisitCityData(root *jsonObject) error {
	return eachRecord(root, "achievementVisitCityData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		achievement := &Achievement{
			Token:  name,
			Type:   "visitCityData",
			Cities: asStringList(rootGet(value, "cities")),
		}
		if countryName, ok := asOptionalString(rootGet(value, "countryName")); ok {
			achievement.CountryName = countryName
			achievement.HasCountryName = true
		}
		p.result.Achievements.Set(name, achievement)
		return nil
	})
}

func (p *pipeline) processDeliveryLogData(root *jsonObject) error {
	return eachRecord(root, "achievementDeliveryLogData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		achievement := &Achievement{Token: name, Type: "deliveryLogData"}
		for _, city := range asStringList(rootGet(value, "sourceCities")) {
			achievement.Locations = append(achievement.Locations, AchievementLocation{Type: "city", City: city})
		}
		for _, city := range asStringList(rootGet(value, "targetCities")) {
			achievement.Locations = append(achievement.Locations, AchievementLocation{Type: "city", City: city})
		}
		for _, ref := range asStringList(rootGet(value, "sourceCompanies")) {
			parts := strings.Split(ref, ".")
			location := AchievementLocation{Type: "company"}
			if len(parts) > 0 {
				location.Company = parts[0]
			}
			if len(parts) > 1 {
				location.City = parts[1]
			}
			achievement.Locations = append(achievement.Locations, location)
		}
		achievement.Cargos = asStringList(rootGet(value, "cargos"))
		p.result.Achievements.Set(name, achievement)
		return nil
	})
}

func (p *pipeline) processDeliveryCompanies(root *jsonObject) error {
	deliveryCompany := asObject(rootGet(root, "achievementDeliveryCompany"))
	delivery := asObject(rootGet(root, "achievementDelivery"))
	if deliveryCompany == nil || delivery == nil {
		return nil
	}
	companyKeys := deliveryCompany.Keys()
	for _, deliveryKey := range delivery.Keys() {
		value := asObject(delivery.values[deliveryKey])
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		condition, err := requiredString(value, "condition")
		if err != nil {
			return err
		}
		conditionParts := strings.Split(condition, ".")
		if len(conditionParts) < 2 {
			return fmt.Errorf("invalid achievement condition %q", condition)
		}
		prefix := "." + conditionParts[1]
		var companies []DeliveryCompany
		seen := map[string]bool{}
		for _, companyKey := range companyKeys {
			if !strings.HasPrefix(companyKey, prefix) {
				continue
			}
			dc := asObject(deliveryCompany.values[companyKey])
			if dc == nil {
				continue
			}
			cityName := asString(rootGet(dc, "cityName"))
			countryName := asString(rootGet(dc, "countryName"))
			if cityName == "" && countryName == "" {
				continue
			}
			if (cityName != "") == (countryName != "") {
				return fmt.Errorf("achievement %s: company condition has both city and country", name)
			}
			companyName, err := requiredString(dc, "companyName")
			if err != nil {
				return err
			}
			locationType := "country"
			locationToken := countryName
			if cityName != "" {
				locationType = "city"
				locationToken = cityName
			}
			entry := DeliveryCompany{Company: companyName, LocationType: locationType, LocationToken: locationToken}
			signature := companyName + "|" + locationType + "|" + locationToken
			if seen[signature] {
				continue
			}
			seen[signature] = true
			companies = append(companies, entry)
		}
		if len(companies) == 0 {
			warnf(p.log, "ignoring delivery achievement (no matching companies) %s %s", name, conditionParts[1])
			continue
		}
		p.result.Achievements.Set(name, &Achievement{
			Token: name, Type: "delivery",
			Delivery: &Delivery{Type: "company", Companies: companies},
		})
	}
	return nil
}

func (p *pipeline) processEachCompanyData(root *jsonObject) error {
	return eachRecord(root, "achievementEachCompanyData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		sources, sourcesPresent := value.Get("sources")
		targets, targetsPresent := value.Get("targets")
		sourcesOK := sourcesPresent && sources != nil
		targetsOK := targetsPresent && targets != nil
		if sourcesOK == targetsOK {
			return fmt.Errorf("achievement %s: exactly one of sources/targets is required", name)
		}
		refs := sources
		role := "source"
		if targetsOK {
			refs = targets
			role = "target"
		}
		achievement := &Achievement{Token: name, Type: "eachCompanyData", Role: role}
		for _, ref := range asStringList(refs) {
			parts := strings.Split(ref, ".")
			company := AchievementCompany{}
			if len(parts) > 0 {
				company.Company = parts[0]
			}
			if len(parts) > 1 {
				company.City = parts[1]
			}
			achievement.Companies = append(achievement.Companies, company)
		}
		p.result.Achievements.Set(name, achievement)
		return nil
	})
}

func (p *pipeline) processTriggerData(root *jsonObject) error {
	return eachRecord(root, "achievementTriggerData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		param, err := requiredString(value, "triggerParam")
		if err != nil {
			return err
		}
		count := 1.0
		if target, ok := asOptionalFloat(rootGet(value, "target")); ok {
			count = target
		}
		p.result.Achievements.Set(name, &Achievement{
			Token: name, Type: "triggerData", Param: param, Count: count,
		})
		return nil
	})
}

func (p *pipeline) processDeliverCargoData(root *jsonObject) error {
	return eachRecord(root, "achievementDeliverCargoData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		achievement := &Achievement{Token: name, Type: "deliverCargoData", Role: "target"}
		for _, ref := range asStringList(rootGet(value, "targets")) {
			parts := strings.Split(ref, ".")
			company := AchievementCompany{}
			if len(parts) > 0 {
				company.Company = parts[0]
			}
			if len(parts) > 1 {
				company.City = parts[1]
			}
			achievement.Companies = append(achievement.Companies, company)
		}
		p.result.Achievements.Set(name, achievement)
		return nil
	})
}

func (p *pipeline) processEachDeliveryPoint(root *jsonObject) error {
	return eachRecord(root, "achievementEachDeliveryPoint", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		achievement := &Achievement{
			Token: name, Type: "eachDeliveryPoint",
			Sources: asStringList(rootGet(value, "sources")),
			Targets: asStringList(rootGet(value, "targets")),
		}
		p.result.Achievements.Set(name, achievement)
		return nil
	})
}

func (p *pipeline) processSpecialTransport(root *jsonObject) error {
	delivery := asObject(rootGet(root, "achievementDelivery"))
	if delivery == nil {
		return nil
	}
	const specialKey = ".achievement.st_all_route"
	value, ok := delivery.Get(specialKey)
	if !ok {
		return nil
	}
	record := asObject(value)
	name, err := requiredString(record, "achievementName")
	if err != nil {
		return err
	}
	p.result.Achievements.Set(name, &Achievement{
		Token: name, Type: "delivery",
		Delivery: &Delivery{Type: "specialTransport"},
	})
	return nil
}

func (p *pipeline) processFerryData(root *jsonObject) error {
	return eachRecord(root, "achievementFerryData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		ferryType, ok := asOptionalString(rootGet(value, "ferryType"))
		if ok && ferryType != "" {
			p.result.Achievements.Set(name, &Achievement{Token: name, Type: "ferryData", FerryType: ferryType})
			return nil
		}
		endpointA, err := requiredString(value, "endpointA")
		if err != nil {
			return fmt.Errorf("assertion failed: undefined (endpointA for %s)", name)
		}
		endpointB, err := requiredString(value, "endpointB")
		if err != nil {
			return fmt.Errorf("assertion failed: undefined (endpointB for %s)", name)
		}
		p.result.Achievements.Set(name, &Achievement{
			Token: name, Type: "ferryData", FerryType: "all", EndpointA: endpointA, EndpointB: endpointB,
		})
		return nil
	})
}

func (p *pipeline) processDeliveryPointCities(root *jsonObject) error {
	cityData := asObject(rootGet(root, "achievementDeliveryPointCity"))
	delivery := asObject(rootGet(root, "achievementDelivery"))
	if cityData == nil || delivery == nil {
		return nil
	}
	cityKeys := cityData.Keys()
	for _, deliveryKey := range delivery.Keys() {
		value := asObject(delivery.values[deliveryKey])
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		condition, err := requiredString(value, "condition")
		if err != nil {
			return err
		}
		conditionParts := strings.Split(condition, ".")
		if len(conditionParts) < 2 {
			return fmt.Errorf("invalid achievement condition %q", condition)
		}
		prefix := "." + conditionParts[1]
		var cities []DeliveryCity
		for _, cityKey := range cityKeys {
			if !strings.HasPrefix(cityKey, prefix) {
				continue
			}
			dc := asObject(cityData.values[cityKey])
			cityName, err := requiredString(dc, "cityName")
			if err != nil {
				return fmt.Errorf("assertion failed: undefined (%s)", cityKey)
			}
			cities = append(cities, DeliveryCity{CityToken: cityName})
		}
		if len(cities) == 0 {
			warnf(p.log, "ignoring delivery achievement (no matching cities) %s", name)
			continue
		}
		if p.result.Achievements.Has(name) {
			warnf(p.log, "ignoring delivery achievement (already exists) %s", name)
			continue
		}
		p.result.Achievements.Set(name, &Achievement{
			Token: name, Type: "delivery",
			Delivery: &Delivery{Type: "city", Cities: cities},
		})
	}
	return nil
}

func (p *pipeline) processLimitData(root *jsonObject) error {
	return eachRecord(root, "achievementLimitData", func(_ string, value *jsonObject) error {
		name, err := requiredString(value, "achievementName")
		if err != nil {
			return err
		}
		p.result.Achievements.Set(name, &Achievement{Token: name, Type: "limitData", AchievementName: name})
		return nil
	})
}
