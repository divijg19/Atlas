package intelligence

import (
	"context"
	"errors"
	"time"

	"github.com/divijg19/Atlas/internal/index"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

// BuildCandidateIntelligence produces the deterministic semantic interpretation
// of a Profile. It is pure: identical Profile and referenceTime yield a
// byte-identical CandidateIntelligence.
//
// Candidate Intelligence is an aggregation layer: it derives every portfolio
// dimension by aggregating the per-repository RepositoryIntelligence of each
// repository in the Profile. It never reads RepositoryVestige facts directly for
// these dimensions; Repository Intelligence is the single owner of repository
// interpretation. See docs/REPOSITORY_INTELLIGENCE.md §7.
func BuildCandidateIntelligence(ctx context.Context, p *index.Profile, referenceTime time.Time) (*CandidateIntelligence, error) {
	if p == nil {
		return nil, errors.New("intelligence: nil profile")
	}

	// Reuse the cached per-repository interpretation stored on the Profile when
	// available; otherwise derive it from RepositoryVestige (e.g. when building
	// from a Profile that was loaded without RepositoryIntel). This keeps the
	// assembly deterministic and avoids recomputing Repository Intelligence on
	// every search/query result.
	repos := p.RepositoryIntel
	if repos == nil {
		repos = make([]repositoryintelligence.RepositoryIntelligence, 0, len(p.Repositories))
		for _, r := range p.Repositories {
			repos = append(repos, *repositoryintelligence.BuildRepositoryIntelligence(ctx, r, referenceTime))
		}
	}

	ci := &CandidateIntelligence{
		Username:      p.Username,
		ReferenceTime: referenceTime,
		Ownership:     buildOwnership(repos, p.Facts),
		Delivery:      buildDelivery(repos),
		Breadth:       buildBreadth(repos),
		Focus:         buildFocus(repos),
		Maintenance:   buildMaintenance(repos, p.Facts),
		Project:       buildProject(repos),
		Collaboration: buildCollaboration(repos),
		Documentation: buildDocumentation(repos),
		Portfolio:     buildPortfolio(repos, p.Metadata, referenceTime),
		Topology:      buildTopology(repos, p.Facts),
		Technology:    buildTechnology(repos, p.Facts),
	}
	return ci, nil
}
