package main

import "bitbucket.org/smds/gofms/godelmar"

type ScheduledJob struct {
	Destination string
	Body        []byte
}

type FMSscheduler interface {
	ScheduleGenericMsg(incoming goDelMar.GenericMsg) []ScheduledJob
	Schedule(message []byte) []ScheduledJob
}

func findNextIndex(msg goDelMar.GenericMsg) int {
	idx := msg.Index

	if idx < 0 || idx >= len(msg.SolverList) {
		idx = 0
	} else {
		idx++
	}

	return idx
}
