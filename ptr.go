package pantech

// Ptr returns a pointer to v. Optional request fields are pointers, so a field
// left nil is not sent, and Ptr sets one inline:
//
//	pantech.CreateVolumeRequest{Name: "data", DiskOfferingSlug: "small-5gb", SizeGB: pantech.Ptr(50)}
func Ptr[T any](v T) *T { return &v }

// derefOr returns *p, or def when p is nil.
func derefOr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

// redactedIfSet stands in for a secret in String output: "…" when it is set,
// "" when it is not, never the value itself.
func redactedIfSet(p *string) string {
	if p == nil || *p == "" {
		return ""
	}
	return "…"
}
