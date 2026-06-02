package runs

import "time"

type JobRun struct {
	ID         string     `bson:"_id" json:"id"`
	SourceID   string     `bson:"sourceId" json:"sourceId"`
	Status     string     `bson:"status" json:"status"`
	TotalJobs  int        `bson:"totalJobs" json:"totalJobs"`
	Success    int        `bson:"success" json:"success"`
	Failed     int        `bson:"failed" json:"failed"`
	Pending    int        `bson:"pending" json:"pending"`
	StartedAt  time.Time  `bson:"startedAt" json:"startedAt"`
	FinishedAt *time.Time `bson:"finishedAt" json:"finishedAt"`
}
