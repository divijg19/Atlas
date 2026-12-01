package intelligence

import (
	"fmt"

	"github.com/divijg19/Atlas/internal/evidence"
	"github.com/divijg19/Atlas/internal/provenance"
	"github.com/divijg19/Atlas/internal/repositoryintelligence"
)

func levelFromRatio(ratio, high, moderate float64) Level {
	switch {
	case ratio >= high:
		return LevelHigh
	case ratio >= moderate:
		return LevelModerate
	default:
		return LevelLow
	}
}

func pct(ratio float64) int {
	return int(ratio*100 + 0.5)
}

// Confidence calibration constants. Confidence reflects how much the underlying
// observations support a dimension's conclusion. It is NOT a constant and it is
// NOT a judgment of whether a conclusion is favourable — only how well-evidenced
// it is. The thresholds are documented calibration constants, not magic numbers.
const (
	// confidenceLowSample is the sample size at or below which a conclusion is
	// too weakly supported to trust (e.g. a single repository).
	confidenceLowSample = 2
	// confidenceModerateSample is the sample size below which support is partial
	// but informative; at or above it, the portfolio is large enough that the
	// aggregate is not dominated by one outlier.
	confidenceModerateSample = 10
)

// confidenceForSample measures sample sufficiency: how large the evidence base
// is. An empty or tiny sample yields low confidence, a moderate sample yields
// moderate, and a substantial sample yields high.
func confidenceForSample(n int) Confidence {
	switch {
	case n <= confidenceLowSample:
		return ConfidenceLow
	case n < confidenceModerateSample:
		return ConfidenceModerate
	default:
		return ConfidenceHigh
	}
}

// confidenceFor is the single canonical confidence computation used by every
// dimension. It composes two orthogonal axes and returns the minimum, so that a
// weakly-supported conclusion can never be marked confident:
//
//   - sample sufficiency: how many observations back the conclusion
//     (confidenceForSample).
//   - observation completeness: whether the observations the dimension actually
//     needs were present. A dimension built over language data, for example,
//     must not be marked confident when no languages were observed.
//
// Passing complete=true asserts the relevant observations existed; passing
// complete=false (or a zero sample) floors confidence at low. Keeping the
// computation in one place guarantees every dimension answers "how trustworthy
// is this conclusion?" identically.
func confidenceFor(sampleSize int, complete bool) Confidence {
	sufficiency := confidenceForSample(sampleSize)
	if !complete {
		return ConfidenceLow
	}
	return sufficiency
}

func factItem(description string, value interface{}) evidence.Evidence {
	return evidence.Evidence{Kind: "fact", Description: description, Value: fmt.Sprintf("%v", value)}
}

func group(signal string, items ...evidence.Evidence) evidence.EvidenceGroup {
	return evidence.EvidenceGroup{Signal: signal, Items: items}
}

// repoRefs records which repositories contributed to a portfolio conclusion and,
// for each, which repository intelligence dimensions were consumed. Aggregation
// reorganizes knowledge; it never flattens it. Following a RepositoryRef back to
// the repository intelligence view yields that repository's full provenance
// chain without duplicating it here.
func repoRefs(repos []repositoryintelligence.RepositoryIntelligence, dims ...string) []provenance.RepositoryRef {
	if len(repos) == 0 || len(dims) == 0 {
		return nil
	}
	refs := make([]provenance.RepositoryRef, 0, len(repos)*len(dims))
	for _, r := range repos {
		for _, d := range dims {
			refs = append(refs, provenance.RepositoryRef{Repository: r.Repository, Dimension: d})
		}
	}
	return refs
}

// groupFrom builds a candidate evidence group whose provenance names the
// contributing repositories and the repository dimensions consumed.
func groupFrom(repos []repositoryintelligence.RepositoryIntelligence, signal string, dims []string, items ...evidence.Evidence) evidence.EvidenceGroup {
	return evidence.EvidenceGroup{
		Signal:     signal,
		Items:      items,
		Provenance: provenance.Chain{Repositories: repoRefs(repos, dims...)},
	}
}
