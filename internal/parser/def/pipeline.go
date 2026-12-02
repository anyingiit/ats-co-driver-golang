package def

import (
	"fmt"
	"regexp"
	"strings"

	"ats-co-driver/internal/parser/logger"
)

// PPDParser parses one prefab description buffer (injectable for tests/future
// binary-package integration).
type PPDParser func(b []byte) (*PrefabDescription, error)

// PMGParser parses one building model buffer.
type PMGParser func(b []byte) (*ModelDescription, error)

// Options configures the def pipeline.
type Options struct {
	// Application selects the DLC guard table (ATS default).
	Application Application
	// Logger receives parser progress/warnings; nil disables logging.
	Logger *logger.Logger
	// ParsePPD overrides the built-in prefab parser.
	ParsePPD PPDParser
	// ParsePMG overrides the built-in model parser.
	ParsePMG PMGParser
}

var (
	defMainFilePattern       = regexp.MustCompile("^(city|country|company|cargo|ferry)\.")
	worldFilePattern         = regexp.MustCompile("^(prefab|road_look|sign|model)\.")
	achievementsFilePattern  = regexp.MustCompile("^achievements\.(\w+\.)?sii$")
	routeFilePattern         = regexp.MustCompile("^route\.(\w+\.)?sii$")
)

type pipeline struct {
	entries Entries
	app     Application
	log     *logger.Logger
	parsePPD PPDParser
	parsePMG PMGParser
	result  *Result
	files   []string
}

// Parse runs the full def pipeline over entries (REQ-PARSER-DEF-001..032).
func Parse(entries Entries, opts Options) (*Result, error) {
	if entries == nil {
		return nil, fmt.Errorf("nil entries")
	}
	app := opts.Application
	if app == "" {
		app = ATS
	}
	p := &pipeline{
		entries:  entries,
		app:      app,
		log:      opts.Logger,
		parsePPD: opts.ParsePPD,
		parsePMG: opts.ParsePMG,
		result:   newResult(),
	}
	if p.parsePPD == nil {
		p.parsePPD = ParsePPD
	}
	if p.parsePMG == nil {
		p.parsePMG = ParsePMG
	}
	if err := p.checkRequiredDirs(); err != nil {
		return nil, err
	}
	infof(p.log, "parsing %s def, prefab .ppd, and model .pmg files...", app)
	if err := p.parseMainDefs(); err != nil {
		return nil, err
	}
	if err := p.completeCompanyDirs(); err != nil {
		return nil, err
	}
	if err := p.parseWorldDefs(); err != nil {
		return nil, err
	}
	if err := p.parseMileageTargets(); err != nil {
		return nil, err
	}
	if err := p.parsePhotoAlbum(); err != nil {
		return nil, err
	}
	if err := p.parseAchievements(); err != nil {
		return nil, err
	}
	if err := p.parseRoutes(); err != nil {
		return nil, err
	}
	p.logCounts()
	return p.result, nil
}

func (p *pipeline) checkRequiredDirs() error {
	has := func(dir string) bool { return dirExists(p.entries, dir) }
	if err := ValidateDirs(has); err != nil {
		return err
	}
	return nil
}

// parseMainDefs drives the first def loop: city/country/company/cargo/ferry
// include roots (REQ-PARSER-DEF-002..012).
func (p *pipeline) parseMainDefs() error {
	files, err := p.entries.Files("def")
	if err != nil {
		return err
	}
	p.files = files
	for _, name := range files {
		if !defMainFilePattern.MatchString(name) || !strings.HasSuffix(name, ".sii") {
			continue
		}
		if hasSeasonalSuffix(name) {
			continue
		}
		guard := resolveDLCGuard(p.log, name, p.app)
		includes, err := p.collectIncludeRoot("def/" + name)
		if err != nil {
			return err
		}
		for _, includePath := range includes {
			if err := p.processDefInclude(includePath, name, guard); err != nil {
				return err
			}
		}
	}
	return nil
}

// collectIncludeRoot reads an include-only def root and returns the resolved
// include paths (REQ-PARSER-DEF-004).
func (p *pipeline) collectIncludeRoot(siiPath string) ([]string, error) {
	data, err := p.entries.Read(siiPath)
	if err != nil {
		return nil, err
	}
	root, includes, err := parseSIIText(data)
	if err != nil {
		errorf(p.log, "error parsing %s", siiPath)
		return nil, err
	}
	if root.Len() != 0 {
		return nil, fmt.Errorf("Non-@include directive encountered in %s", siiPath)
	}
	out := make([]string, 0, len(includes))
	for _, raw := range includes {
		if strings.HasPrefix(raw, "/") {
			out = append(out, strings.TrimPrefix(raw, "/"))
			continue
		}
		out = append(out, "def/"+raw)
	}
	return out, nil
}

// processDefInclude dispatches one include target by the include-root file name
// prefix (REQ-PARSER-DEF-005).
func (p *pipeline) processDefInclude(path, sourceFile string, guard int) error {
	switch {
	case strings.HasPrefix(sourceFile, "city."):
		return p.parseCityFile(path, guard)
	case strings.HasPrefix(sourceFile, "country."):
		return p.parseCountryFile(path)
	case strings.HasPrefix(sourceFile, "company."):
		return p.parseCompanyFile(path, guard)
	case strings.HasPrefix(sourceFile, "cargo."):
		return p.parseCargoFile(path, guard)
	case strings.HasPrefix(sourceFile, "ferry."):
		return p.parseFerryFile(path, guard)
	default:
		return fmt.Errorf("unsupported def include type for %s", sourceFile)
	}
}

// parseWorldDefs drives the def/world loop (REQ-PARSER-DEF-013..017).
func (p *pipeline) parseWorldDefs() error {
	files, err := p.entries.Files("def/world")
	if err != nil {
		return err
	}
	for _, name := range files {
		if !worldFilePattern.MatchString(name) || !strings.HasSuffix(name, ".sii") {
			continue
		}
		kind, err := classifyWorldFile(name)
		if err != nil {
			return err
		}
		root, err := p.readSII("def/world/" + name)
		if err != nil {
			return err
		}
		switch kind {
		case "prefab":
			if err := p.processPrefabJson(root); err != nil {
				return err
			}
		case "model":
			if err := p.processModelJson(root); err != nil {
				return err
			}
		case "sign":
			if err := p.processSignJson(root); err != nil {
				return err
			}
		case "road_look":
			if err := p.processRoadLookJson(root); err != nil {
				return err
			}
		}
	}
	return nil
}

// classifyWorldFile maps a def/world file name to its parser kind
// (REQ-PARSER-DEF-013).
func classifyWorldFile(name string) (string, error) {
	switch {
	case strings.HasPrefix(name, "prefab."):
		return "prefab", nil
	case strings.HasPrefix(name, "model"):
		return "model", nil
	case strings.HasPrefix(name, "sign"):
		return "sign", nil
	case strings.HasPrefix(name, "road_look."):
		return "road_look", nil
	default:
		return "", fmt.Errorf("unsupported def/world file type %s", name)
	}
}

func (p *pipeline) readSII(path string) (*jsonObject, error) {
	data, err := p.entries.Read(path)
	if err != nil {
		return nil, err
	}
	root, _, err := parseSIIText(data)
	if err != nil {
		errorf(p.log, "error parsing %s", path)
		return nil, err
	}
	return root, nil
}

func (p *pipeline) logCounts() {
	r := p.result
	infof(p.log, "parsed %d cities", r.Cities.Len())
	infof(p.log, "parsed %d states/countries", r.Countries.Len())
	infof(p.log, "parsed %d companies", r.Companies.Len())
	infof(p.log, "parsed %d cargoes", r.Cargoes.Len())
	infof(p.log, "parsed %d ferry/train terminals", r.Ferries.Len())
	infof(p.log, "parsed %d prefab defs", r.Prefabs.Len())
	infof(p.log, "parsed %d road looks", r.RoadLooks.Len())
	infof(p.log, "parsed %d editable sign defs", r.Signs.Len())
	infof(p.log, "parsed %d building models", r.Models.Len())
	infof(p.log, "parsed %d vegetation models", r.Vegetation.Len())
	infof(p.log, "parsed %d mileage targets", r.MileageTargets.Len())
	infof(p.log, "parsed %d viewpoints and photo trophies", r.Viewpoints.Len())
	infof(p.log, "parsed %d achievements", r.Achievements.Len())
	infof(p.log, "parsed %d special transport routes", r.Routes.Len())
}

// defaultLogger returns the effective logger (never nil for helpers).
func (p *pipeline) logger() *logger.Logger { return p.log }
