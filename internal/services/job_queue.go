package services

type Job struct {
	JobID string
	From  string
	To    string
}

var JobQueue = make(chan Job, 100)
