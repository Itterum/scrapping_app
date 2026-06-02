package results

import "time"

type Result struct {
	ID          string                 `bson:"_id" json:"id"`
	SourceID    string                 `bson:"sourceId" json:"sourceId"`
	URL         string                 `bson:"url" json:"url"`
	Data        map[string]interface{} `bson:"data" json:"data"`
	Raw         map[string]interface{} `bson:"raw" json:"raw"`
	FirstSeenAt time.Time              `bson:"firstSeenAt" json:"firstSeenAt"`
	LastSeenAt  time.Time              `bson:"lastSeenAt" json:"lastSeenAt"`
}
