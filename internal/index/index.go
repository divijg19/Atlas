package index

import (
	"time"

	"github.com/divijg19/Atlas/internal/contributions"
	"github.com/divijg19/Atlas/internal/facts"
	"github.com/divijg19/Atlas/internal/observations"
	"github.com/divijg19/Atlas/internal/profile"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

// Profile is the canonical candidate aggregate. It stores what Atlas knows
// about a candidate before evaluation: repository facts, indicators,
// activity facts, metadata, and contributions.
// It never stores scores, confidence, or evaluation results.

type Profile struct {
	Username      string                           `json:"username"`
	Signals       map[string]float64               `json:"signals"`
	Repositories  []observations.RepositoryVestige `json:"repositories,omitempty"`
	Facts         *facts.RepositoryFacts           `json:"facts,omitempty"`
	Metadata      *profile.UserMetadata            `json:"metadata,omitempty"`
	Contributions *contributions.Summary           `json:"contributions,omitempty"`
	ActivityFacts *facts.ActivityFacts             `json:"activity_facts,omitempty"`
	// RepositoryIntel is the per-repository interpretation, computed once when
	// the Profile is assembled. Candidate Intelligence aggregates over this slice
	// rather than re-deriving it from RepositoryVestige on every call, so the
	// Profile is the single source of truth and repeated intelligence builds are
	// deterministic and cheap. Omitted from JSON to keep datasets compact.
	RepositoryIntel []repositoryintelligence.RepositoryIntelligence `json:"-"`
	// ReferenceTime is the explicit "now" used for every time-relative
	// derivation when this Profile was assembled. Storing it makes the Profile a
	// self-contained, reproducible snapshot: replaying it always yields identical
	// intelligence. It is omitted from JSON when zero so legacy datasets remain
	// compatible.
	ReferenceTime time.Time `json:"reference_time,omitempty"`
}

type Index struct {
	Profiles []Profile `json:"profiles"`
}

func (i *Index) Add(p Profile) {
	i.Profiles = append(i.Profiles, p)
}

func (i *Index) All() []Profile {
	profiles := make([]Profile, len(i.Profiles))
	copy(profiles, i.Profiles)

	return profiles
}
