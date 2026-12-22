package directory

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	kubectllogin "github.com/frantjc/kubectl-login"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func newEntry(t *testing.T, audience string) *kubectllogin.CacheEntry {
	t.Helper()
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"aud": audience}).SignedString([]byte("test"))
	require.NoError(t, err)
	token, _, err := jwt.NewParser().ParseUnverified(raw, jwt.MapClaims{})
	require.NoError(t, err)
	return &kubectllogin.CacheEntry{
		Token: (*kubectllogin.Token)(token),
		Exp:   time.Now().Add(time.Hour).Truncate(time.Second),
	}
}

func TestCacheKeysByProviderAndAudience(t *testing.T) {
	c := Cache(filepath.Join(t.TempDir(), "login"))

	keys := [][2]string{
		{"aws", "api.k8s.west.aws.logsqua.red"},
		{"aws", "api.k8s.us-west-2.aws.logsqua.red"},
		{"gha", "api.k8s.us-west-2.aws.logsqua.red"},
		{"gha", "https://example.com/path/to/audience"},
		{"gha", "../escape"},
	}

	for _, k := range keys {
		require.NoError(t, c.Store(k[0], k[1], newEntry(t, k[0]+k[1])), "store %v", k)
	}

	for _, k := range keys {
		ce, ok, err := c.Load(k[0], k[1])
		require.NoError(t, err, "load %v", k)
		require.True(t, ok, "load %v", k)
		aud, err := ce.Token.Claims.GetAudience()
		require.NoError(t, err)
		require.Equal(t, jwt.ClaimStrings{k[0] + k[1]}, aud, "load %v", k)
	}

	// Every file landed directly in the cache directory.
	entries, err := os.ReadDir(c.String())
	require.NoError(t, err)
	require.Len(t, entries, len(keys))
	for _, e := range entries {
		require.False(t, e.IsDir(), "unexpected directory %s in cache directory", e.Name())
	}
}

func TestCacheFileNameUnchangedForHostnameAudience(t *testing.T) {
	// Keeps existing cache files, such as ~/.kube/cache/login/aws-api.k8s.west.aws.logsqua.red.json, valid.
	c := Cache("/cache")
	require.Equal(t, "/cache/aws-api.k8s.west.aws.logsqua.red.json", c.path("aws", "api.k8s.west.aws.logsqua.red"))
}

func TestCacheLoadMiss(t *testing.T) {
	c := Cache(t.TempDir())
	_, ok, err := c.Load("aws", "nope")
	require.NoError(t, err)
	require.False(t, ok)
}
