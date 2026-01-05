package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// JSONOutput represents the JSON output structure
type JSONOutput struct {
	FetchedAt      time.Time           `json:"fetched_at"`
	ExecutionLayer []JSONClientVersion `json:"execution_layer"`
	ConsensusLayer []JSONClientVersion `json:"consensus_layer"`
}

// JSONClientVersion represents a client version in JSON format
type JSONClientVersion struct {
	Name        string    `json:"name"`
	Repo        string    `json:"repo"`
	Version     string    `json:"version,omitempty"`
	PublishedAt time.Time `json:"published_at,omitempty"`
	URL         string    `json:"url,omitempty"`
	Prerelease  bool      `json:"prerelease,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// OutputTable prints results in a human-readable table format
func OutputTable(versions []ClientVersion) {
	elVersions := filterByLayer(versions, ExecutionLayer)
	clVersions := filterByLayer(versions, ConsensusLayer)

	if len(elVersions) > 0 {
		fmt.Println("Execution Layer (EL):")
		fmt.Printf("  %-14s %-16s %s\n", "CLIENT", "VERSION", "PUBLISHED")
		for _, v := range elVersions {
			printTableRow(v)
		}
		fmt.Println()
	}

	if len(clVersions) > 0 {
		fmt.Println("Consensus Layer (CL):")
		fmt.Printf("  %-14s %-16s %s\n", "CLIENT", "VERSION", "PUBLISHED")
		for _, v := range clVersions {
			printTableRow(v)
		}
		fmt.Println()
	}
}

func printTableRow(v ClientVersion) {
	if v.Error != nil {
		fmt.Printf("  %-14s %-16s %s\n", v.Client.Name, "ERROR", fmt.Sprintf("(%s)", v.Error))
	} else {
		published := v.PublishedAt.Format("2006-01-02")
		version := v.Version
		if v.Prerelease {
			version += " (pre)"
		}
		fmt.Printf("  %-14s %-16s %s\n", v.Client.Name, version, published)
	}
}

// OutputJSON prints results in JSON format
func OutputJSON(versions []ClientVersion) {
	output := JSONOutput{
		FetchedAt:      time.Now().UTC(),
		ExecutionLayer: toJSONVersions(filterByLayer(versions, ExecutionLayer)),
		ConsensusLayer: toJSONVersions(filterByLayer(versions, ConsensusLayer)),
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	encoder.Encode(output)
}

func filterByLayer(versions []ClientVersion, layer Layer) []ClientVersion {
	var filtered []ClientVersion
	for _, v := range versions {
		if v.Client.Layer == layer {
			filtered = append(filtered, v)
		}
	}
	return filtered
}

func toJSONVersions(versions []ClientVersion) []JSONClientVersion {
	result := make([]JSONClientVersion, len(versions))
	for i, v := range versions {
		jv := JSONClientVersion{
			Name: v.Client.Name,
			Repo: v.Client.Repo,
		}
		if v.Error != nil {
			jv.Error = v.Error.Error()
		} else {
			jv.Version = v.Version
			jv.PublishedAt = v.PublishedAt
			jv.URL = v.URL
			jv.Prerelease = v.Prerelease
		}
		result[i] = jv
	}
	return result
}
