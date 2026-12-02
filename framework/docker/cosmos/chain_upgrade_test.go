package cosmos

import (
	"context"
	"testing"

	"github.com/celestiaorg/tastora/framework/docker/container"
	"github.com/stretchr/testify/require"
)

func TestParseUpgradeVersion(t *testing.T) {
	for _, test := range []struct {
		name       string
		version    string
		repository string
		tag        string
		err        string
	}{
		{name: "bare tag", version: "v4.0.0", tag: "v4.0.0"},
		{name: "repo and tag", version: "celestia-app:v4.0.0", repository: "celestia-app", tag: "v4.0.0"},
		{name: "registry repo and tag", version: "ghcr.io/celestiaorg/celestia-app:v4.0.0", repository: "ghcr.io/celestiaorg/celestia-app", tag: "v4.0.0"},
		{name: "registry with port", version: "localhost:5000/celestia-app:local", repository: "localhost:5000/celestia-app", tag: "local"},
		{name: "digest", version: "ghcr.io/celestiaorg/celestia-app@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", err: "digest references are not supported"},
		{name: "tag and digest", version: "ghcr.io/celestiaorg/celestia-app:v4.0.0@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", err: "digest references are not supported"},
		{name: "repository without tag", version: "ghcr.io/celestiaorg/celestia-app", err: "must include a tag"},
		{name: "registry with port without tag", version: "localhost:5000/celestia-app", err: "must include a tag"},
		{name: "empty tag", version: "ghcr.io/celestiaorg/celestia-app:", err: "must include a tag"},
		{name: "empty repository", version: ":v4.0.0", err: "missing repository"},
		{name: "trailing slash", version: "ghcr.io/celestiaorg/:v4.0.0", err: "missing repository"},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository, tag, err := parseUpgradeVersion(test.version)
			if test.err != "" {
				require.ErrorContains(t, err, test.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.repository, repository)
			require.Equal(t, test.tag, tag)
		})
	}
}

func TestSetImageVersion(t *testing.T) {
	newChain := func() *Chain {
		node := func(repository string) *ChainNode {
			return &ChainNode{Node: &container.Node{Image: container.NewImage(repository, "v3.0.0", "10001:10001")}}
		}
		return &Chain{
			Config:     ChainConfig{Image: container.NewImage("ghcr.io/celestiaorg/celestia-app", "v3.0.0", "10001:10001")},
			Validators: ChainNodes{node("ghcr.io/celestiaorg/celestia-app"), node("ghcr.io/celestiaorg/celestia-app")},
			FullNodes:  ChainNodes{node("ghcr.io/celestiaorg/celestia-app-fullnode")},
		}
	}
	refs := func(c *Chain) []string {
		var refs []string
		for _, n := range c.Nodes() {
			refs = append(refs, n.Image.Ref())
			require.Equal(t, "10001:10001", n.Image.UIDGID)
		}
		return refs
	}

	t.Run("bare tag keeps each repository", func(t *testing.T) {
		c := newChain()
		c.setImageVersion("", "v4.0.0")
		require.Equal(t, "ghcr.io/celestiaorg/celestia-app:v4.0.0", c.Config.Image.Ref())
		require.Equal(t, []string{
			"ghcr.io/celestiaorg/celestia-app:v4.0.0",
			"ghcr.io/celestiaorg/celestia-app:v4.0.0",
			"ghcr.io/celestiaorg/celestia-app-fullnode:v4.0.0",
		}, refs(c))
	})

	t.Run("full reference switches registry", func(t *testing.T) {
		c := newChain()
		repository, tag, err := parseUpgradeVersion("localhost:5000/celestia-app:local")
		require.NoError(t, err)
		c.setImageVersion(repository, tag)
		require.Equal(t, "localhost:5000/celestia-app:local", c.Config.Image.Ref())
		require.Equal(t, []string{
			"localhost:5000/celestia-app:local",
			"localhost:5000/celestia-app:local",
			"localhost:5000/celestia-app:local",
		}, refs(c))
	})

	t.Run("invalid reference fails before touching containers or images", func(t *testing.T) {
		c := newChain()
		err := c.UpgradeVersion(context.Background(), "ghcr.io/celestiaorg/celestia-app@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
		require.ErrorContains(t, err, "digest references are not supported")
		require.Equal(t, "ghcr.io/celestiaorg/celestia-app:v3.0.0", c.Config.Image.Ref())
		require.Equal(t, []string{
			"ghcr.io/celestiaorg/celestia-app:v3.0.0",
			"ghcr.io/celestiaorg/celestia-app:v3.0.0",
			"ghcr.io/celestiaorg/celestia-app-fullnode:v3.0.0",
		}, refs(c))
	})
}
