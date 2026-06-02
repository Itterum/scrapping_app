package sources

import "time"

type Source struct {
	ID                 string    `bson:"_id" json:"id"`
	Name               string    `bson:"name" json:"name"`
	BaseURL            string    `bson:"baseUrl" json:"baseUrl"`
	Type               string    `bson:"type" json:"type"`
	Enabled            bool      `bson:"enabled" json:"enabled"`
	Schedule           string    `bson:"schedule" json:"schedule"`
	ParserScript       string    `bson:"parserScript" json:"parserScript"`
	Concurrency        int       `bson:"concurrency" json:"concurrency"`
	RateLimitPerMinute int       `bson:"rateLimitPerMinute" json:"rateLimitPerMinute"`
	CreatedAt          time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt          time.Time `bson:"updatedAt" json:"updatedAt"`
}
