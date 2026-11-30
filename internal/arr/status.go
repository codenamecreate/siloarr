package arr

// ItemStatus is a normalized download/monitoring label for UI.
const (
	StatusDownloaded   = "downloaded"
	StatusMissing      = "missing"
	StatusUnmonitored  = "unmonitored"
	StatusDownloading  = "downloading"
)

// StatusLabel returns a stable status string for calendar rows.
func StatusLabel(monitored, hasFile bool) string {
	if hasFile {
		return StatusDownloaded
	}
	if monitored {
		return StatusMissing
	}
	return StatusUnmonitored
}