package intelligence

import (
	"fmt"
	"sort"

	"github.com/divijg19/Atlas/internal/evidence"
	"github.com/divijg19/Atlas/internal/facts"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

// Technology calibration. A single-language footprint (diversification at or
// below technologySingleLangThreshold) is low; persistent focus (specialization
// at or above technologySpecializationThreshold) is high; spanning at least
// technologyBroadLangThreshold languages is broad. Documented constants, not
// magic numbers.
const (
	technologySingleLangThreshold     = 1
	technologySpecializationThreshold = 0.8
	technologyBroadLangThreshold      = 5
)

func sortInts(s []int) {
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
}

// TechnologyIntelligence synthesizes the candidate's technology trajectory from
// the lossless TechnologyTimeline: diversification (languages ever used),
// specialization (dominant-language persistence), and transitions (languages
// appearing or disappearing between creation years). It is deterministic
// synthesis over existing facts; it collects nothing new.
type TechnologyIntelligence struct {
	dimensionBase
	Level           Level
	Diversification int
	Specialization  float64
	Transitions     int
	LatestLanguages []string
	Confidence      Confidence
}

func buildTechnology(repos []repositoryintelligence.RepositoryIntelligence, f *facts.RepositoryFacts) TechnologyIntelligence {
	dim := TechnologyIntelligence{}
	dim.name = "technology"

	if f == nil {
		dim.Level = LevelUnknown
		dim.Confidence = ConfidenceLow
		dim.summary = "Technology is unknown (no language observations)."
		dim.evidence = []evidence.EvidenceGroup{
			group("technology", factItem("creation years with languages", 0)),
		}
		return dim
	}

	timeline := f.TechnologyTimeline
	if len(timeline) == 0 {
		dim.Level = LevelUnknown
		dim.Confidence = ConfidenceLow
		dim.summary = "Technology is unknown (no language observations)."
		dim.evidence = []evidence.EvidenceGroup{
			groupFrom(repos, "technology", []string{"facts"}, factItem("creation years with languages", 0)),
		}
		return dim
	}

	// Diversification: distinct languages observed across all creation years.
	seen := make(map[string]bool)
	years := make([]int, 0, len(timeline))
	for y, langs := range timeline {
		years = append(years, y)
		for _, l := range langs {
			seen[l] = true
		}
	}
	dim.Diversification = len(seen)

	// Specialization: the most common dominant language across years, expressed
	// as its share of years in which a language appears.
	dim.Specialization, dim.LatestLanguages = technologySpecialization(timeline, years)

	// Transitions: languages appearing in a later year that were absent in all
	// earlier years (adoption), or disappearing after appearing (drop).
	dim.Transitions = technologyTransitions(timeline, years)

	dim.Level = technologyLevel(dim.Diversification, dim.Specialization)
	dim.Confidence = confidenceFor(len(years), true)
	dim.evidence = []evidence.EvidenceGroup{
		groupFrom(repos, "technology", []string{"facts"},
			factItem("creation years with languages", len(years)),
			factItem("distinct languages", dim.Diversification),
			factItem("specialization", fmt.Sprintf("%.2f", dim.Specialization)),
			factItem("technologies adopted after first year", dim.Transitions),
			factItem("latest-year languages", joinLang(dim.LatestLanguages)),
		),
	}
	dim.summary = fmt.Sprintf("Technology is %s (%d distinct languages; specialization %.2f; %d transitions).", dim.Level, dim.Diversification, dim.Specialization, dim.Transitions)
	return dim
}

// technologySpecialization returns the share of creation years in which the
// single most persistent language appears, plus the languages of the latest
// creation year (the current technology footprint).
func technologySpecialization(timeline map[int][]string, years []int) (float64, []string) {
	yearLangCount := make(map[string]int)
	for _, langs := range timeline {
		for _, l := range langs {
			yearLangCount[l]++
		}
	}
	top := 0
	for _, c := range yearLangCount {
		if c > top {
			top = c
		}
	}
	specialization := 0.0
	if len(years) > 0 {
		specialization = float64(top) / float64(len(years))
	}

	sortInts(years)
	latest := years[len(years)-1]
	latestLangs := append([]string(nil), timeline[latest]...)
	sort.Strings(latestLangs)
	return specialization, latestLangs
}

// technologyTransitions counts the number of distinct languages adopted after a
// candidate's first creation year. It is a deterministic, interpretable measure
// of how many new technologies entered the portfolio over time: every language
// present in some later year but absent from the earliest creation year counts
// once. Languages present from the start, and languages that later dropped, do
// not inflate the count. This avoids double-counting adoptions and drops for the
// same language.
func technologyTransitions(timeline map[int][]string, years []int) int {
	if len(years) <= 1 {
		return 0
	}
	sortInts(years)
	firstYear := years[0]
	firstLangs := make(map[string]bool)
	for _, l := range timeline[firstYear] {
		firstLangs[l] = true
	}
	adopted := make(map[string]bool)
	for _, y := range years[1:] {
		for _, l := range timeline[y] {
			if !firstLangs[l] {
				adopted[l] = true
			}
		}
	}
	return len(adopted)
}

func technologyLevel(diversification int, specialization float64) Level {
	switch {
	case diversification <= technologySingleLangThreshold:
		return LevelLow // single-language footprint
	case specialization >= technologySpecializationThreshold:
		return LevelHigh // persistent focus despite breadth
	case diversification >= technologyBroadLangThreshold:
		return LevelBroad
	default:
		return LevelModerate
	}
}

func joinLang(langs []string) string {
	out := ""
	for i, l := range langs {
		if i > 0 {
			out += ", "
		}
		out += l
	}
	if out == "" {
		out = "none"
	}
	return out
}
