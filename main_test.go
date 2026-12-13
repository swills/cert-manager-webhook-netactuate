//go:build !offline

package main

import (
	"os"
	"testing"

	acmetest "github.com/cert-manager/cert-manager/test/acme"
)

func TestRunsSuite(t *testing.T) { //nolint:paralleltest // The suite uses a shared DNS zone.
	// The manifest path should contain a file named config.json that is a
	// snippet of valid configuration that should be included on the
	// ChallengeRequest passed as part of the test cases.
	//

	// Uncomment the below fixture when implementing your custom DNS provider
	fixture := acmetest.NewFixture(&customDNSProviderSolver{},
		acmetest.SetResolvedZone(os.Getenv("TEST_ZONE_NAME")),
		acmetest.SetAllowAmbientCredentials(false),
		acmetest.SetManifestPath("testdata/netactuate"),
		acmetest.SetDNSServer("202.46.34.75:53"),
		// acmetest.SetBinariesPath("_test/kubebuilder/bin"),
	)
	// need to uncomment and  RunConformance delete runBasic and
	// runExtended once https://github.com/cert-manager/cert-manager/pull/4835 is merged
	// fixture.RunConformance(t)
	fixture.RunBasic(t)
	fixture.RunExtended(t)
}
