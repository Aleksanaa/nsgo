package windows

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// credTargetName formats item's Credential Manager target name as
// "<service>/<account>", percent-encoding '%' and '/' in each component so
// distinct (Service, Account) pairs never collide while plain names remain
// unchanged.
func credTargetName(item driver.SecretItem) string {
	return escapeCredPart(item.Service) + "/" + escapeCredPart(item.Account)
}

func escapeCredPart(s string) string {
	if !strings.ContainsAny(s, "%/") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + 4)
	for i := range len(s) {
		switch s[i] {
		case '%':
			b.WriteString("%25")
		case '/':
			b.WriteString("%2F")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
