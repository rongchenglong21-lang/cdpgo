package tab

// TargetInfo describes a browser target (usually a tab).
type TargetInfo struct {
	TargetID string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	URL      string `json:"url"`
}

// AttachedTarget is delivered when a new target is auto-attached
// (Target.attachedToTarget), carrying the already-created child session.
type AttachedTarget struct {
	SessionID          string
	TargetID           string
	Type               string
	URL                string
	WaitingForDebugger bool
}
