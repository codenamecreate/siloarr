package arr

// QueueRecord is a normalized queue row from Sonarr or Radarr.
type QueueRecord struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	Status        string  `json:"status"`
	Size          float64 `json:"size"`
	SizeLeft      float64 `json:"sizeLeft"`
	TimeLeft      string  `json:"timeleft"`
	EstimatedTime string  `json:"estimatedCompletionTime"`
	SeriesID      int     `json:"seriesId"`
	EpisodeID     int     `json:"episodeId"`
	MovieID       int     `json:"movieId"`
	TrackedPct    float64 `json:"-"`
	Source        string  `json:"source,omitempty"`
	InstanceID    string  `json:"instance_id,omitempty"`
	ArrApp        string  `json:"arr_app,omitempty"`
}

type queueResponse struct {
	Records []QueueRecord `json:"records"`
}

// QueueStatus is the queue status summary.
type QueueStatus struct {
	TotalCount int `json:"totalCount"`
}

// ProgressPercent estimates download percent from size fields.
func (q QueueRecord) ProgressPercent() float64 {
	if q.Size <= 0 {
		return 0
	}
	left := q.SizeLeft
	if left < 0 {
		left = 0
	}
	done := q.Size - left
	if done < 0 {
		return 0
	}
	return (done / q.Size) * 100
}

// IsDownloading reports whether the record represents an active download.
func (q QueueRecord) IsDownloading() bool {
	switch q.Status {
	case "downloading", "delay", "queued", "paused", "completed", "warning":
		return q.Status == "downloading" || q.Status == "queued"
	default:
		return q.Status == "downloading"
	}
}