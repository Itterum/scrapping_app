package jobs

import "time"

type Job struct {
	ID           string    `bson:"_id" json:"id"`
	RunID        string    `bson:"runId" json:"runId"`
	SourceID     string    `bson:"sourceId" json:"sourceId"`
	URL          string    `bson:"url" json:"url"`
	JobType      string    `bson:"jobType" json:"jobType"`
	ParserScript string    `bson:"parserScript" json:"parserScript"`
	ProfileID    string    `bson:"profileId" json:"profileId"`
	ProxyID      *string   `bson:"proxyId" json:"proxyId"`
	Status       string    `bson:"status" json:"status"`
	Attempt      int       `bson:"attempt" json:"attempt"`
	MaxAttempts  int       `bson:"maxAttempts" json:"maxAttempts"`
	CreatedAt    time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time `bson:"updatedAt" json:"updatedAt"`
}

type ParseJobMessage struct {
	JobID        string  `json:"jobId"`
	RunID        string  `json:"runId"`
	SourceID     string  `json:"sourceId"`
	URL          string  `json:"url"`
	JobType      string  `json:"jobType"`
	ParserScript string  `json:"parserScript"`
	ProfileID    string  `json:"profileId"`
	ProxyID      *string `json:"proxyId"`
	Attempt      int     `json:"attempt"`
	MaxAttempts  int     `json:"maxAttempts"`
	CreatedAt    string  `json:"createdAt"`
}
