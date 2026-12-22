package kubectllogin

import "testing"

// ResetProviders clears the registered Providers for the duration of t,
// restoring them when t completes.
func ResetProviders(t *testing.T) {
	t.Helper()
	saved := providers
	providers = nil
	t.Cleanup(func() { providers = saved })
}
