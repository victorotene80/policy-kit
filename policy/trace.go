package policy

import "time"

type Trace struct {
	PolicyName string
	At         time.Time
	Final      Decision
	Fired      []TraceEntry
}

type TraceEntry struct {
	RuleName string
	Decision Decision
	Reason   string
	Tags     map[string]string
}
