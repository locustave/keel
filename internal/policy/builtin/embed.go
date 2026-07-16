package builtin

import _ "embed"

//go:embed none.rego
var NoneRego string

//go:embed lite.rego
var LiteRego string

//go:embed active.rego
var ActiveRego string

//go:embed lockdown.rego
var LockdownRego string

// BundleRego returns the embedded Rego source for the given bundle name.
// Returns empty string for "none" (no enforcement) and unknown bundle names.
func BundleRego(name string) string {
	switch name {
	case "none":
		return ""
	case "lite":
		return LiteRego
	case "active":
		return ActiveRego
	case "lockdown":
		return LockdownRego
	default:
		return ""
	}
}
