package main

import (
	"flag"
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	version = "dev"
	commit  = "none"
)

func main() {
	var (
		format  = flag.String("format", "table", "Output format: table, json")
		timeout = flag.Int("timeout", 30, "HTTP timeout in seconds")
		elOnly  = flag.Bool("el-only", false, "Show only Execution Layer clients")
		clOnly  = flag.Bool("cl-only", false, "Show only Consensus Layer clients")
		showVer = flag.Bool("version", false, "Show version")
	)
	flag.Parse()

	if *showVer {
		fmt.Printf("eth-client-versions %s (commit: %s)\n", version, commit)
		os.Exit(0)
	}

	// Filter clients based on flags
	clients := FilterClients(EthereumClients, *elOnly, *clOnly)

	if len(clients) == 0 {
		fmt.Fprintln(os.Stderr, "No clients selected")
		os.Exit(1)
	}

	// Create fetcher and fetch versions
	fetcher := NewFetcher(time.Duration(*timeout) * time.Second)
	versions := fetchAllVersions(clients, fetcher)

	// Output results
	switch *format {
	case "json":
		OutputJSON(versions)
	default:
		OutputTable(versions)
	}
}

// fetchAllVersions fetches versions for all clients in parallel
func fetchAllVersions(clients []Client, fetcher *Fetcher) []ClientVersion {
	results := make([]ClientVersion, len(clients))
	var wg sync.WaitGroup

	for i, client := range clients {
		wg.Add(1)
		go func(idx int, c Client) {
			defer wg.Done()

			cv, err := fetcher.FetchLatestRelease(c.Repo)

			if err != nil {
				results[idx] = ClientVersion{
					Client: c,
					Error:  err,
				}
			} else {
				results[idx] = *cv
				results[idx].Client = c
			}
		}(i, client)
	}

	wg.Wait()
	return results
}
