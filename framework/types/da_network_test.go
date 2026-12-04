package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildCelestiaCustomEnvVar(t *testing.T) {
	const (
		addr1 = "/ip4/172.91.0.3/tcp/2121/p2p/12D3KooWPeerOne"
		addr2 = "/ip4/172.91.0.4/tcp/2121/p2p/12D3KooWPeerTwo"
	)

	tests := []struct {
		name             string
		chainID          string
		genesisBlockHash string
		p2pAddresses     []string
		expected         string
	}{
		{
			name:     "OnlyChainID",
			chainID:  "testchain",
			expected: "testchain",
		},
		{
			name:             "ChainIDAndGenesisBlock",
			chainID:          "testchain",
			genesisBlockHash: "hash123",
			expected:         "testchain:hash123",
		},
		{
			name:         "ChainIDAndP2PAddressWithoutGenesisBlock",
			chainID:      "testchain",
			p2pAddresses: []string{addr1},
			expected:     "testchain::" + addr1,
		},
		{
			name:             "AllValues",
			chainID:          "testchain",
			genesisBlockHash: "hash123",
			p2pAddresses:     []string{addr1},
			expected:         "testchain:hash123:" + addr1,
		},
		{
			name:             "MultipleP2PAddresses",
			chainID:          "testchain",
			genesisBlockHash: "hash123",
			p2pAddresses:     []string{addr1, addr2},
			expected:         "testchain:hash123:" + addr1 + "," + addr2,
		},
		{
			name:         "MultipleP2PAddressesWithoutGenesisBlock",
			chainID:      "testchain",
			p2pAddresses: []string{addr1, addr2},
			expected:     "testchain::" + addr1 + "," + addr2,
		},
		{
			name:             "EmptyP2PAddressesAreSkipped",
			chainID:          "testchain",
			genesisBlockHash: "hash123",
			p2pAddresses:     []string{"", addr1, "", addr2},
			expected:         "testchain:hash123:" + addr1 + "," + addr2,
		},
		{
			name:             "OnlyEmptyP2PAddresses",
			chainID:          "testchain",
			genesisBlockHash: "hash123",
			p2pAddresses:     []string{""},
			expected:         "testchain:hash123",
		},
		{
			name:     "EmptyValues",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BuildCelestiaCustomEnvVar(tt.chainID, tt.genesisBlockHash, tt.p2pAddresses...)
			require.Equal(t, tt.expected, result)
		})
	}
}
