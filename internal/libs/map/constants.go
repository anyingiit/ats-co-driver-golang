// Package map implements the libs/map algorithms (constants, road/lane rules,
// labels, prefab transforms, linestring, routing, point rbush).
// REQ: REQ-MAP-005/006/010/015/016/017/018/026/046/047/050; ADR-017/023.
package libsmap

import "fmt"

// ---- DLC guard tables (APPENDIX-DATA / REQ-MAP §2.2) ----

// AtsDlcGuards returns the DLC names guarded by an ATS DLC guard id.
func ToAtsDlcGuards(guard int) ([]string, bool) {
	v, ok := AtsDlcGuards[guard]
	return v, ok
}

// Ets2DlcGuards returns the DLC names guarded by an ETS2 DLC guard id.
func ToEts2DlcGuards(guard int) ([]string, bool) {
	v, ok := Ets2DlcGuards[guard]
	return v, ok
}

// AtsScsSourceToDlcGuard maps an SCS source id to its ATS DLC guard.
func ScsSourceToAtsDlcGuard(source string) (int, bool) {
	v, ok := AtsScsSourceToDlcGuard[source]
	return v, ok
}

// AtsCountryIdToDlcGuard maps an ATS country id to its DLC guard.
func CountryIDToAtsDlcGuard(countryID int) (int, bool) {
	v, ok := AtsCountryIdToDlcGuard[countryID]
	return v, ok
}

// ---- Enums (REQ-MAP §3.6; libs/map/constants.ts) ----

type ItemType int

const (
	ItemTypeTerrain        ItemType = 1
	ItemTypeBuilding       ItemType = 2
	ItemTypeRoad           ItemType = 3
	ItemTypePrefab         ItemType = 4
	ItemTypeModel          ItemType = 5
	ItemTypeCompany        ItemType = 6
	ItemTypeService        ItemType = 7
	ItemTypeCutPlane       ItemType = 8
	ItemTypeMover          ItemType = 9
	ItemTypeNoWeather      ItemType = 11
	ItemTypeCity           ItemType = 12
	ItemTypeHinge          ItemType = 13
	ItemTypeMapOverlay     ItemType = 18
	ItemTypeFerry          ItemType = 19
	ItemTypeSound          ItemType = 21
	ItemTypeGarage         ItemType = 22
	ItemTypeCameraPoint    ItemType = 23
	ItemTypeTrigger        ItemType = 34
	ItemTypeFuelPump       ItemType = 35
	ItemTypeSign           ItemType = 36
	ItemTypeBusStop        ItemType = 37
	ItemTypeTrafficRule    ItemType = 38
	ItemTypeBezierPatch    ItemType = 39
	ItemTypeCompound       ItemType = 40
	ItemTypeTrajectoryItem ItemType = 41
	ItemTypeMapArea        ItemType = 42
	ItemTypeFarModel       ItemType = 43
	ItemTypeCurve          ItemType = 44
	ItemTypeCameraPath     ItemType = 45
	ItemTypeCutscene       ItemType = 46
	ItemTypeHookup         ItemType = 47
	ItemTypeVisibilityArea ItemType = 48
)

type MapAreaColor int

const (
	MapAreaColorRoad MapAreaColor = iota
	MapAreaColorLight
	MapAreaColorDark
	MapAreaColorGreen
	MapAreaColorNavRed
	MapAreaColorNavGreen
	MapAreaColorNavBlue
	MapAreaColorNavYellow
	MapAreaColorNavPurple
)

type MapOverlayType int

const (
	MapOverlayTypeRoad     MapOverlayType = 0
	MapOverlayTypeParking  MapOverlayType = 1
	MapOverlayTypeLandmark MapOverlayType = 4
)

type SpawnPointType int

const (
	SpawnPointTypeNone             SpawnPointType = 0
	SpawnPointTypeTrailerPos       SpawnPointType = 1
	SpawnPointTypeUnloadEasyPos    SpawnPointType = 2
	SpawnPointTypeGasPos           SpawnPointType = 3
	SpawnPointTypeServicePos       SpawnPointType = 4
	SpawnPointTypeTruckStopPos     SpawnPointType = 5
	SpawnPointTypeWeightStationPos SpawnPointType = 6
	SpawnPointTypeTruckDealerPos   SpawnPointType = 7
	SpawnPointTypeHotel            SpawnPointType = 8
	SpawnPointTypeCustom           SpawnPointType = 9
	SpawnPointTypeParking          SpawnPointType = 10
	SpawnPointTypeTask             SpawnPointType = 11
	SpawnPointTypeMeetPos          SpawnPointType = 12
	SpawnPointTypeCompanyPos       SpawnPointType = 13
	SpawnPointTypeGaragePos        SpawnPointType = 14
	SpawnPointTypeBuyPos           SpawnPointType = 15
	SpawnPointTypeRecruitmentPos   SpawnPointType = 16
	SpawnPointTypeCameraPoint      SpawnPointType = 17
	SpawnPointTypeBusStation       SpawnPointType = 18
	SpawnPointTypeUnloadMediumPos  SpawnPointType = 19
	SpawnPointTypeUnloadHardPos    SpawnPointType = 20
	SpawnPointTypeUnloadRigidPos   SpawnPointType = 21
	SpawnPointTypeWeightCatPos     SpawnPointType = 22
)

type TrafficSemaphoreType int

const (
	TrafficSemaphoreProfile               TrafficSemaphoreType = 0
	TrafficSemaphoreModelOnly             TrafficSemaphoreType = 1
	TrafficSemaphoreTrafficLight          TrafficSemaphoreType = 2
	TrafficSemaphoreTrafficLightMinor     TrafficSemaphoreType = 3
	TrafficSemaphoreTrafficLightMajor     TrafficSemaphoreType = 4
	TrafficSemaphoreBarrierManualTimed    TrafficSemaphoreType = 5
	TrafficSemaphoreBarrierDistance       TrafficSemaphoreType = 6
	TrafficSemaphoreTrafficLightBlockable TrafficSemaphoreType = 7
	TrafficSemaphoreBarrierGas            TrafficSemaphoreType = 8
	TrafficSemaphoreTrafficLightVirtual   TrafficSemaphoreType = 9
	TrafficSemaphoreBarrierAutomatic      TrafficSemaphoreType = 10
)

// FacilityIcon is a POI icon token (REQ-MAP §3.6).
type FacilityIcon string

const (
	FacilityIconParking      FacilityIcon = "parking_ico"
	FacilityIconGas          FacilityIcon = "gas_ico"
	FacilityIconService      FacilityIcon = "service_ico"
	FacilityIconWeighStation FacilityIcon = "weigh_station_ico"
	FacilityIconDealer       FacilityIcon = "dealer_ico"
	FacilityIconGarageLarge  FacilityIcon = "garage_large_ico"
	FacilityIconRecruitment  FacilityIcon = "recruitment_ico"
)

// FacilitySpawnPointTypes lists spawn point types that are rendered as facilities.
var FacilitySpawnPointTypes = map[SpawnPointType]bool{
	SpawnPointTypeGasPos:           true,
	SpawnPointTypeServicePos:       true,
	SpawnPointTypeWeightStationPos: true,
	SpawnPointTypeTruckDealerPos:   true,
	SpawnPointTypeBuyPos:           true,
	SpawnPointTypeRecruitmentPos:   true,
}

// ToFacilityIcon maps a facility spawn point type to its POI icon.
func ToFacilityIcon(t SpawnPointType) (FacilityIcon, error) {
	switch t {
	case SpawnPointTypeGasPos:
		return FacilityIconGas, nil
	case SpawnPointTypeServicePos:
		return FacilityIconService, nil
	case SpawnPointTypeWeightStationPos:
		return FacilityIconWeighStation, nil
	case SpawnPointTypeTruckDealerPos:
		return FacilityIconDealer, nil
	case SpawnPointTypeBuyPos:
		return FacilityIconGarageLarge, nil
	case SpawnPointTypeRecruitmentPos:
		return FacilityIconRecruitment, nil
	default:
		return "", fmt.Errorf("%d is not a facility", t)
	}
}
