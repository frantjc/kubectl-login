package kubectllogin

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Provider interface {
	Available(context.Context) (bool, error)
	Token(context.Context, string) (*Token, error)
}

type registeredProvider struct {
	scheme   string
	provider Provider
}

var (
	// providers is ordered by registration so that, when more than one
	// Provider is available, which one supplies the token is deterministic.
	providers  []registeredProvider
	providerMu sync.Mutex
)

// ExpirySkew is how long before a cached token's expiration it stops being
// used, so that a token is not handed out only to expire in flight.
const ExpirySkew = time.Minute

// RegisterProvider registers p under each of the given schemes. Providers
// are tried by NewToken in the order that they were registered.
func RegisterProvider(p Provider, scheme string, schemes ...string) {
	providerMu.Lock()
	defer providerMu.Unlock()

	for _, s := range append([]string{scheme}, schemes...) {
		for _, rp := range providers {
			if rp.scheme == s {
				panic("attempt to reregister scheme: " + s)
			}
		}

		providers = append(providers, registeredProvider{scheme: s, provider: p})
	}
}

// NewToken returns a token for audience from the first registered Provider
// that either has an unexpired token for audience in cache or is available.
func NewToken(ctx context.Context, audience string, cache Cache) (*Token, time.Time, error) {
	providerMu.Lock()
	registered := append([]registeredProvider(nil), providers...)
	providerMu.Unlock()

	var errs []error

	for _, rp := range registered {
		if ce, ok, err := cache.Load(rp.scheme, audience); err != nil {
			errs = append(errs, err)
		} else if ok && ce.Token != nil && time.Now().Add(ExpirySkew).Before(ce.Exp) {
			return ce.Token, ce.Exp, nil
		}

		if available, err := rp.provider.Available(ctx); available {
			if token, err := rp.provider.Token(ctx, audience); err != nil {
				errs = append(errs, err)
			} else {
				claims, ok := token.Claims.(jwt.MapClaims)
				if !ok {
					return nil, time.Time{}, fmt.Errorf("get token claims")
				}

				exp, ok := claims["exp"].(float64)
				if !ok {
					return nil, time.Time{}, fmt.Errorf("get token exp")
				}

				expirationTimestamp := time.Unix(int64(exp), 0)

				_ = cache.Store(rp.scheme, audience, &CacheEntry{
					Token: token,
					Exp:   expirationTimestamp,
				})

				return token, expirationTimestamp, nil
			}
		} else {
			errs = append(errs, err)
		}
	}

	return nil, time.Time{}, errors.Join(errs...)
}
