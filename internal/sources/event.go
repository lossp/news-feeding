package sources

import "time"

type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Country     string    `json:"country"`
	Category    string    `json:"category"`
	Importance  string    `json:"importance"`
	ReleaseTime time.Time `json:"release_time"`
	Period      string    `json:"period"`
	Previous    string    `json:"previous"`
	Forecast    string    `json:"forecast"`
	Actual      string    `json:"actual"`
	Source      string    `json:"source"`
}

func (e Event) Released(now time.Time) bool {
	return !e.ReleaseTime.After(now)
}

func (e Event) HasActual() bool {
	return e.Actual != ""
}
