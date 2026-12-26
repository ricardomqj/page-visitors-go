package main

// visitEvent is the JSON body of POST /events.
type visitEvent struct {
	VisitorID string `json:"visitor_id"`
	URL       string `json:"url"`
}

// visitorsResponse is the JSON body returned by GET /visitors
type visitorsResponse struct {
	URL            string `json:"url"`
	UniqueVisitors int    `json:"unique_visitors"`
}
