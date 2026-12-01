package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/divijg19/Atlas/internal/acquisition"
	"github.com/divijg19/Atlas/internal/index"
	"github.com/divijg19/Atlas/internal/intelligence"
)

// runIntelligence is the canonical consumer of the Candidate Intelligence
// layer. It exposes the domain object exactly: no added interpretation, no
// removed fields, no presentation tricks. --json serializes the object; the
// default renders each dimension with its deterministic Summary and Evidence.
func runIntelligence(args []string) error {
	options, showHelp, err := parseIntelligenceArgs(args)
	if err != nil {
		return err
	}
	if showHelp {
		printIntelligenceHelp(os.Stdout)
		return nil
	}

	ci, err := buildCandidateIntelligence(options.Username)
	if err != nil {
		return err
	}

	if options.JSON {
		return writeJSON(ci)
	}

	printCandidateIntelligence(ci)
	return nil
}

type intelligenceOptions struct {
	Username string
	JSON     bool
}

func parseIntelligenceArgs(args []string) (intelligenceOptions, bool, error) {
	options := intelligenceOptions{}

	for _, arg := range args {
		value := strings.TrimSpace(arg)
		if value == "" {
			continue
		}

		switch value {
		case "--help", "-h":
			return intelligenceOptions{}, true, nil
		case "--json":
			options.JSON = true
		default:
			if strings.HasPrefix(value, "-") {
				return intelligenceOptions{}, false, fmt.Errorf("unknown intelligence option %q", value)
			}
			if options.Username != "" {
				return intelligenceOptions{}, false, fmt.Errorf("unexpected extra argument %q", value)
			}
			options.Username = value
		}
	}

	if options.Username == "" {
		return intelligenceOptions{}, false, fmt.Errorf("missing GitHub username")
	}

	return options, false, nil
}

// buildCandidateIntelligence assembles a Profile via the single canonical owner
// (index.BuildProfile) and synthesizes the deterministic interpretation.
func buildCandidateIntelligence(username string) (*intelligence.CandidateIntelligence, error) {
	if strings.TrimSpace(username) == "" {
		return nil, fmt.Errorf("missing GitHub username")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	profile, err := index.BuildProfile(ctx, acquisition.NewClient(), username, time.Now())
	if err != nil {
		return nil, err
	}
	return intelligence.BuildCandidateIntelligence(ctx, &profile, time.Now())
}

// printCandidateIntelligence renders the canonical object: every dimension with
// its Summary (a deterministic rendering of Evidence) and its Evidence groups.
func printCandidateIntelligence(ci *intelligence.CandidateIntelligence) {
	fmt.Printf("Candidate Intelligence: %s\n\n", ci.Username)
	for _, d := range ci.Dimensions() {
		fmt.Printf("%s\n", d.Name())
		fmt.Printf("  %s\n", d.Summary())
		if ev := d.Evidence(); len(ev) > 0 {
			fmt.Println("  Evidence:")
			for _, g := range ev {
				for _, item := range g.Items {
					fmt.Printf("    - %s\n", item.Description)
				}
			}
		}
		fmt.Println()
	}
}
