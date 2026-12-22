package kubectllogin_test

import (
	"context"
	"testing"
	"time"

	kubectllogin "github.com/frantjc/kubectl-login"
	"github.com/frantjc/kubectl-login/internal/mock"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

type fakeProvider struct {
	available bool
	calls     int
}

func (p *fakeProvider) Available(context.Context) (bool, error) {
	return p.available, nil
}

func (p *fakeProvider) Token(_ context.Context, audience string) (*kubectllogin.Token, error) {
	p.calls++
	return &kubectllogin.Token{
		Raw: audience,
		Claims: jwt.MapClaims{
			"aud": audience,
			"exp": float64(time.Now().Add(time.Hour).Unix()),
		},
	}, nil
}

func TestNewTokenKeysCacheByAudience(t *testing.T) {
	kubectllogin.ResetProviders(t)
	p := &fakeProvider{available: true}
	kubectllogin.RegisterProvider(p, "fake")
	cache := mock.NewMockCache(gomock.NewController(t))

	var stored *kubectllogin.CacheEntry
	gomock.InOrder(
		cache.EXPECT().Load("fake", "a.example.com").Return(nil, false, nil),
		cache.EXPECT().Store("fake", "a.example.com", gomock.Any()).
			DoAndReturn(func(_, _ string, ce *kubectllogin.CacheEntry) error { stored = ce; return nil }),
		cache.EXPECT().Load("fake", "b.example.com").Return(nil, false, nil),
		cache.EXPECT().Store("fake", "b.example.com", gomock.Any()).Return(nil),
		cache.EXPECT().Load("fake", "a.example.com").
			DoAndReturn(func(string, string) (*kubectllogin.CacheEntry, bool, error) { return stored, true, nil }),
	)

	for _, audience := range []string{"a.example.com", "b.example.com", "a.example.com"} {
		token, _, err := kubectllogin.NewToken(t.Context(), audience, cache)
		require.NoError(t, err)
		require.Equal(t, audience, token.Raw)
	}

	require.Equal(t, 2, p.calls, "third should hit cache")
}

func TestNewTokenPrefersFirstRegistered(t *testing.T) {
	kubectllogin.ResetProviders(t)
	first, second := &fakeProvider{available: true}, &fakeProvider{available: true}
	kubectllogin.RegisterProvider(first, "first")
	kubectllogin.RegisterProvider(second, "second")
	cache := mock.NewMockCache(gomock.NewController(t))

	// No expectations on "second": any call to the cache for it fails the test.
	cache.EXPECT().Load("first", "aud").Return(nil, false, nil).Times(20)
	cache.EXPECT().Store("first", "aud", gomock.Any()).Return(nil).Times(20)

	for range 20 {
		_, _, err := kubectllogin.NewToken(t.Context(), "aud", cache)
		require.NoError(t, err)
	}

	require.Equal(t, 20, first.calls)
	require.Zero(t, second.calls)
}

func TestNewTokenSkipsUnavailable(t *testing.T) {
	kubectllogin.ResetProviders(t)
	first, second := &fakeProvider{available: false}, &fakeProvider{available: true}
	kubectllogin.RegisterProvider(first, "first")
	kubectllogin.RegisterProvider(second, "second")
	cache := mock.NewMockCache(gomock.NewController(t))

	gomock.InOrder(
		cache.EXPECT().Load("first", "aud").Return(nil, false, nil),
		cache.EXPECT().Load("second", "aud").Return(nil, false, nil),
		cache.EXPECT().Store("second", "aud", gomock.Any()).Return(nil),
	)

	_, _, err := kubectllogin.NewToken(t.Context(), "aud", cache)
	require.NoError(t, err)

	require.Zero(t, first.calls)
	require.Equal(t, 1, second.calls)
}

func TestNewTokenRefreshesNearlyExpired(t *testing.T) {
	kubectllogin.ResetProviders(t)
	p := &fakeProvider{available: true}
	kubectllogin.RegisterProvider(p, "fake")
	cache := mock.NewMockCache(gomock.NewController(t))

	gomock.InOrder(
		cache.EXPECT().Load("fake", "aud").Return(&kubectllogin.CacheEntry{
			Token: &kubectllogin.Token{Raw: "stale"},
			Exp:   time.Now().Add(kubectllogin.ExpirySkew / 2),
		}, true, nil),
		cache.EXPECT().Store("fake", "aud", gomock.Any()).Return(nil),
	)

	token, _, err := kubectllogin.NewToken(t.Context(), "aud", cache)
	require.NoError(t, err)

	require.NotEqual(t, "stale", token.Raw)
	require.Equal(t, 1, p.calls)
}

func TestRegisterProviderPanicsOnDuplicateScheme(t *testing.T) {
	kubectllogin.ResetProviders(t)
	kubectllogin.RegisterProvider(&fakeProvider{}, "fake")

	require.Panics(t, func() { kubectllogin.RegisterProvider(&fakeProvider{}, "fake") })
}
