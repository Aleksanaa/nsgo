package contract_test

import (
	"testing"

	_ "github.com/nsgo-dev/nsgo"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// Each contract lives in its own top-level test so single-app targets
// (iOS, tvOS, watchOS, Android, Web, HarmonyOS) run every contract in a fresh
// host process under `nsgo test -target <target> ./internal/testhost/testdata/contract`.

func TestBackendContractLifecycleAndDisposal(t *testing.T) {
	nsgotest.ContractLifecycleAndDisposal(t)
}

func TestBackendContractClippingAndHitTesting(t *testing.T) {
	nsgotest.ContractClippingAndHitTesting(t)
}

func TestBackendContractFocusAndUnmount(t *testing.T) {
	nsgotest.ContractFocusAndUnmount(t)
}

func TestBackendContractGesturesAndInput(t *testing.T) {
	nsgotest.ContractGesturesAndInput(t)
}

func TestBackendContractAccessibilityParity(t *testing.T) {
	nsgotest.ContractAccessibilityParity(t)
}

func TestBackendContractDeterministicFallbacks(t *testing.T) {
	nsgotest.ContractDeterministicFallbacks(t)
}
