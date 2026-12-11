package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCredTargetNamePreventsCollisions(t *testing.T) {
	// Plain service and account names remain unchanged for compatibility.
	if got := credTargetName(driver.SecretItem{Service: "com.example.app", Account: "refresh-token"}); got != "com.example.app/refresh-token" {
		t.Fatalf("plain target = %q, want %q", got, "com.example.app/refresh-token")
	}

	// Distinct (Service, Account) pairs with '/' or '%' must produce distinct targets.
	items := []driver.SecretItem{
		{Service: "a/b", Account: "c"},
		{Service: "a", Account: "b/c"},
		{Service: "a%2Fb", Account: "c"},
		{Service: "a", Account: "b%2Fc"},
		{Service: "a%252Fb", Account: "c"},
		{Service: "app#plugin-a", Account: "sub/token"},
		{Service: "app#plugin-a/sub", Account: "token"},
	}
	seen := make(map[string]driver.SecretItem, len(items))
	for _, it := range items {
		target := credTargetName(it)
		if prev, dup := seen[target]; dup {
			t.Fatalf("collision: %+v and %+v both map to %q", prev, it, target)
		}
		seen[target] = it
	}
}
