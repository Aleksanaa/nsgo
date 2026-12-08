package driver

// AgeDeclaration says how the platform determined an AgeRange.
type AgeDeclaration uint8

const (
	// AgeUnknown means the platform reported no declaration method or age signals do not apply.
	AgeUnknown AgeDeclaration = iota
	// AgeSelfDeclared means the user declared their own age.
	AgeSelfDeclared
	// AgeGuardianDeclared means a parent or legal guardian set or declared the user's age.
	AgeGuardianDeclared
	// AgeVerified means the platform verified the user's age (for example via government ID, payment method, or Apple's confirmed declaration).
	AgeVerified
)

var ageDeclarationNames = [...]string{"unknown", "selfDeclared", "guardianDeclared", "verified"}

// String returns the declaration's name.
func (d AgeDeclaration) String() string {
	if int(d) < len(ageDeclarationNames) {
		return ageDeclarationNames[d]
	}
	return "unknown"
}

// AgeSupervision is the parental supervision status reported on Android by Google Play Age Signals.
type AgeSupervision uint8

const (
	// AgeSupervisionNone means the account is not supervised or supervision does not apply.
	AgeSupervisionNone AgeSupervision = iota
	// AgeSupervisionActive means the user has a supervised account with no pending or denied approval changes.
	AgeSupervisionActive
	// AgeSupervisionApprovalPending means a supervising parent has not yet approved a pending significant change.
	AgeSupervisionApprovalPending
	// AgeSupervisionApprovalDenied means a supervising parent denied approval for a significant change.
	AgeSupervisionApprovalDenied
)

var ageSupervisionNames = [...]string{"none", "active", "approvalPending", "approvalDenied"}

// String returns the supervision status's name.
func (s AgeSupervision) String() string {
	if int(s) < len(ageSupervisionNames) {
		return ageSupervisionNames[s]
	}
	return "none"
}

// AgeRange is the age range and verification or supervision status the platform reported for the device's account.
type AgeRange struct {
	// Lower is the inclusive lower bound of the user's age range (0 when no lower bound applies).
	Lower int
	// Upper is the inclusive upper bound of the user's age range (0 for an open upper bound, such as 18+).
	Upper int
	// Declared says how the platform determined the age range.
	Declared AgeDeclaration
	// Supervision is the parental supervision status reported on Android (AgeSupervisionNone elsewhere).
	Supervision AgeSupervision
	// Declined reports that the user declined to share their age range when prompted.
	Declined bool
	// InstallID is the supervised-install identifier Google Play assigns (empty elsewhere).
	InstallID string
}

// AgeRangeRequest is an ItemAgeRange's request.
type AgeRangeRequest struct {
	// Gates are the app's strictly increasing age thresholds (for example 13, 16, 18), used on iOS 26+ by Apple's Declared Age Range framework.
	Gates []int
}

// Why an AgeRangeAnswer has no range to give.
const (
	AgeRangeUnsupported    = "unsupported"
	AgeRangeInvalidRequest = "invalidRequest"
	AgeRangeFailed         = "failed"
)

// AgeRangeAnswer is what EventAgeRange answers an ItemAgeRange with.
type AgeRangeAnswer struct {
	Range   AgeRange
	Error   string
	Message string
}
