package intelligence

import (
	"fmt"

	"github.com/divijg19/Atlas/internal/evidence"
	"github.com/divijg19/Atlas/internal/facts"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

// Maintenance calibration. A portfolio is well-maintained (High) when at least
// maintenanceHighRatio of repositories are actively maintained, and moderately
// maintained (Moderate) at or above maintenanceModerateRatio.
const (
	maintenanceHighRatio     = 0.7
	maintenanceModerateRatio = 0.4
)

// MaintenanceIntelligence quantifies how actively the portfolio is maintained.
// Aggregated from per-repository Repository Intelligence.
type MaintenanceIntelligence struct {
	dimensionBase
	Level           Level
	MaintainedRatio float64
	StaleRepos      int
	ArchivedRepos   int
	Confidence      Confidence
}

func buildMaintenance(repos []repositoryintelligence.RepositoryIntelligence, f *facts.RepositoryFacts) MaintenanceIntelligence {
	dim := MaintenanceIntelligence{}
	dim.name = "maintenance"

	total := len(repos)
	if total == 0 || f == nil {
		dim.Level = LevelUnknown
		dim.Confidence = ConfidenceLow
		dim.summary = "Maintenance is unknown (no repositories)."
		dim.evidence = []evidence.EvidenceGroup{
			group("maintenance", factItem("repositories", 0)),
		}
		return dim
	}

	var maintained, stale, archived int
	for _, r := range repos {
		if r.Maintenance.Level == repositoryintelligence.LevelMaintained {
			maintained++
		}
		if r.Maintenance.Level == repositoryintelligence.LevelInactive {
			stale++
		}
		if r.Maintenance.Archived {
			archived++
		}
	}

	// Maintained share is a canonical RepositoryFacts aggregate; read it here to
	// keep a single computation path for the portfolio maintenance ratio.
	ratio := f.MaintenanceShare()
	dim.MaintainedRatio = ratio
	dim.StaleRepos = stale
	dim.ArchivedRepos = archived
	dim.Level = levelFromRatio(ratio, maintenanceHighRatio, maintenanceModerateRatio)
	dim.Confidence = confidenceFor(len(repos), true)
	dim.evidence = []evidence.EvidenceGroup{
		groupFrom(repos, "maintenance", []string{"maintenance"},
			factItem("maintained repositories", maintained),
			factItem("repositories", total),
			factItem("stale repositories", stale),
			factItem("archived repositories", archived),
		),
	}
	dim.summary = fmt.Sprintf("Maintenance is %s (%d of %d repositories actively maintained).", dim.Level, maintained, total)
	return dim
}
