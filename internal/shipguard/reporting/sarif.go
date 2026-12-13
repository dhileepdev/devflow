package reporting

import (
	"encoding/json"
	"io"
	"net/url"
	"strings"
)

const sarifSchema = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"

type sarifDocument struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool        sarifTool         `json:"tool"`
	Results     []sarifResult     `json:"results"`
	Invocations []sarifInvocation `json:"invocations"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name    string      `json:"name"`
	Version string      `json:"version"`
	Rules   []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID                   string             `json:"id"`
	Name                 string             `json:"name"`
	ShortDescription     sarifMessage       `json:"shortDescription"`
	FullDescription      *sarifMessage      `json:"fullDescription,omitempty"`
	HelpURI              string             `json:"helpUri,omitempty"`
	DefaultConfiguration sarifConfiguration `json:"defaultConfiguration"`
}

type sarifConfiguration struct {
	Level Severity `json:"level"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifResult struct {
	RuleID              string            `json:"ruleId"`
	RuleIndex           int               `json:"ruleIndex"`
	Level               Severity          `json:"level"`
	Message             sarifMessage      `json:"message"`
	Locations           []sarifLocation   `json:"locations"`
	PartialFingerprints map[string]string `json:"partialFingerprints"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           *sarifRegion          `json:"region,omitempty"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn,omitempty"`
}

type sarifInvocation struct {
	ExecutionSuccessful bool `json:"executionSuccessful"`
}

func artifactURI(file string) string {
	segments := strings.Split(file, "/")

	for i := range segments {
		segments[i] = url.PathEscape(segments[i])
	}

	return strings.Join(segments, "/")
}

func WriteSARIF(writer io.Writer, input Report) error {
	report, err := Normalize(input)
	if err != nil {
		return err
	}

	run := sarifRun{
		Tool: sarifTool{
			Driver: sarifDriver{
				Name:    "ShipGuard",
				Version: report.ToolVersion,
				Rules:   make([]sarifRule, 0),
			},
		},
		Results: make([]sarifResult, 0),
		Invocations: []sarifInvocation{
			{
				ExecutionSuccessful: report.Status ==
					StatusComplete,
			},
		},
	}

	indexes := make(map[string]int)

	for index, rule := range report.Rules {
		indexes[rule.ID] = index

		entry := sarifRule{
			ID:   rule.ID,
			Name: rule.Name,
			ShortDescription: sarifMessage{
				Text: rule.Name,
			},
			HelpURI: rule.HelpURI,
			DefaultConfiguration: sarifConfiguration{
				Level: rule.Severity,
			},
		}

		if rule.Description != "" {
			entry.FullDescription = &sarifMessage{
				Text: rule.Description,
			}
		}

		run.Tool.Driver.Rules = append(
			run.Tool.Driver.Rules,
			entry,
		)
	}

	for _, finding := range report.Findings {
		physical := sarifPhysicalLocation{
			ArtifactLocation: sarifArtifactLocation{
				URI: artifactURI(
					finding.Location.Path,
				),
			},
		}

		if finding.Location.Line > 0 {
			physical.Region = &sarifRegion{
				StartLine:   finding.Location.Line,
				StartColumn: finding.Location.Column,
			}
		}

		result := sarifResult{
			RuleID:    finding.RuleID,
			RuleIndex: indexes[finding.RuleID],
			Level:     finding.Severity,
			Message: sarifMessage{
				Text: finding.Message,
			},
			Locations: []sarifLocation{
				{
					PhysicalLocation: physical,
				},
			},
			PartialFingerprints: map[string]string{
				"shipguardFindingIdentity/v1": finding.Fingerprint,
			},
		}

		run.Results = append(run.Results, result)
	}

	document := sarifDocument{
		Schema:  sarifSchema,
		Version: "2.1.0",
		Runs:    []sarifRun{run},
	}

	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")

	return encoder.Encode(document)
}

func WriteJSON(writer io.Writer, input Report) error {
	report, err := Normalize(input)
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")

	return encoder.Encode(report)
}
