package main

// Layer represents the Ethereum network layer
type Layer string

const (
	ExecutionLayer Layer = "EL"
	ConsensusLayer Layer = "CL"
)

// Client represents an Ethereum client
type Client struct {
	Name  string
	Repo  string // Format: "owner/repo"
	Layer Layer
}

// EthereumClients is the list of all tracked Ethereum clients
var EthereumClients = []Client{
	// Execution Layer (EL)
	{Name: "Geth", Repo: "ethereum/go-ethereum", Layer: ExecutionLayer},
	{Name: "Nethermind", Repo: "NethermindEth/nethermind", Layer: ExecutionLayer},
	{Name: "Besu", Repo: "hyperledger/besu", Layer: ExecutionLayer},
	{Name: "Erigon", Repo: "erigontech/erigon", Layer: ExecutionLayer},
	{Name: "Reth", Repo: "paradigmxyz/reth", Layer: ExecutionLayer},

	// Consensus Layer (CL)
	{Name: "Prysm", Repo: "prysmaticlabs/prysm", Layer: ConsensusLayer},
	{Name: "Lighthouse", Repo: "sigp/lighthouse", Layer: ConsensusLayer},
	{Name: "Teku", Repo: "Consensys/teku", Layer: ConsensusLayer},
	{Name: "Lodestar", Repo: "ChainSafe/lodestar", Layer: ConsensusLayer},
	{Name: "Nimbus", Repo: "status-im/nimbus-eth2", Layer: ConsensusLayer},
	{Name: "Grandine", Repo: "grandinetech/grandine", Layer: ConsensusLayer},
}

// FilterClients filters clients based on layer preference
func FilterClients(clients []Client, elOnly, clOnly bool) []Client {
	if !elOnly && !clOnly {
		return clients
	}

	var filtered []Client
	for _, c := range clients {
		if elOnly && c.Layer == ExecutionLayer {
			filtered = append(filtered, c)
		}
		if clOnly && c.Layer == ConsensusLayer {
			filtered = append(filtered, c)
		}
	}
	return filtered
}
