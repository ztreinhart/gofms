package old

import (
	"bitbucket.org/smds/godelmar"
	"encoding/json"
)

type NaiveScheduler struct {
	Registry ModelRegistry
}

func (s NaiveScheduler) ScheduleGenericMsg(incoming goDelMar.GenericMsg) []ScheduledJob {
	job := make([]ScheduledJob, 1)

	newidx := findNextIndex(incoming)
	nextsolver := incoming.SolverList[newidx]

	incoming.Index = newidx

	dest := s.Registry.GetQ(nextsolver)
	if dest == "" {
		dest = nextsolver
	}

	newbody, err := json.Marshal(incoming)
	goDelMar.FailOnError(err, "Failed to marshal outgoing message")

	job[0] = ScheduledJob{dest, newbody}

	return job
}

func (s NaiveScheduler) Schedule(message []byte) []ScheduledJob {
	//job := make([]ScheduledJob, 1)
	var incoming goDelMar.GenericMsg

	err := json.Unmarshal(message, &incoming)
	goDelMar.FailOnError(err, "Failed to unmarshal incoming message")

	return s.ScheduleGenericMsg(incoming)
	//newidx := findNextIndex(incoming)
	//nextsolver := incoming.SolverList[newidx]
	//
	//incoming.Index = newidx
	//
	//dest := s.Registry.GetQ(nextsolver)
	//if dest == "" {
	//	dest = nextsolver
	//}
	//
	//newbody, err := json.Marshal(incoming)
	//goDelMar.FailOnError(err, "Failed to marshal outgoing message")
	//
	//job[0] = ScheduledJob{dest, newbody}
	//
	//return job
}