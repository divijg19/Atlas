package intelligence

import (
	"fmt"

	"github.com/divijg19/Atlas/internal/evidence"
	"github.com/divijg19/Atlas/internal/facts"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

// Ownership calibration. A portfolio is considered original-dominated (High)
// when at least ownershipHighRatio of repositories are original, and moderately
// original (Moderate) at or above ownershipModerateRatio. These are documented
// calibration thresholds, not magic numbers.
const (
	ownershipHighRatio     = 0.7
	ownershipModerateRatio = 0.4
)

// OwnershipIntelligence quantifies how much of the portfolio is original work
// rather than forks. Aggregated from per-repository Repository Intelligence.
type OwnershipIntelligence struct {
	dimensionBase
	Level            Level
	OriginalityRatio float64
	ForkRatio        float64
	Collaborators    int
	Confidence       Confidence
}

func buildOwnership(repos []repositoryintelligence.RepositoryIntelligence, f *facts.RepositoryFacts) OwnershipIntelligence {
	dim := OwnershipIntelligence{}
	dim.name = "ownership"

	total := len(repos)
	if total == 0 || f == nil {
		dim.Level = LevelUnknown
		dim.Confidence = ConfidenceLow
		dim.summary = "Ownership is unknown (no repositories)."
		dim.evidence = []evidence.EvidenceGroup{
			group("ownership", factItem("repositories", 0)),
		}
		return dim
	}

	// Originality and fork ratio are canonical RepositoryFacts aggregates; reading
	// them here (rather than re-deriving from repos) keeps a single computation
	// path for every portfolio ratio.
	original := f.OriginalRepos
	forks := f.ForkRepos
	ratio := f.OriginalReposRatio()
	dim.OriginalityRatio = ratio
	dim.ForkRatio = f.ForkRatio
	dim.Collaborators = f.TotalCollaborators
	dim.Level = levelFromRatio(ratio, ownershipHighRatio, ownershipModerateRatio)
	dim.Confidence = confidenceFor(len(repos), true)
	dim.evidence = []evidence.EvidenceGroup{
		groupFrom(repos, "ownership", []string{"governance"},
			factItem("original repositories", original),
			factItem("repositories", total),
			factItem("fork repositories", forks),
			factItem("total collaborators", f.TotalCollaborators),
		),
	}
	dim.summary = fmt.Sprintf("Ownership is %s (%d%% of %d repositories are original).", dim.Level, pct(ratio), total)
	return dim
}
