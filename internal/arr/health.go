package arr

// HealthIssue is one health check from *arr.
type HealthIssue struct {
	Source  string `json:"source"`
	Type    string `json:"type"`
	Message string `json:"message"`
	WikiURL string `json:"wikiUrl"`
}

// HealthReport aggregates health for one instance.
type HealthReport struct {
	Source     string        `json:"source"`
	InstanceID string        `json:"instance_id,omitempty"`
	ArrApp     string        `json:"arr_app,omitempty"`
	OK         bool          `json:"ok"`
	Issues     []HealthIssue `json:"issues,omitempty"`
	Error      string        `json:"error,omitempty"`
}