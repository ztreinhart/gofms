package old

import (
	"bitbucket.org/smds/godelmar"
	"bitbucket.org/smds/gofms"
	"encoding/json"
	"bitbucket.org/smds/go-hyper-support"
	"fmt"
)

type GluingNaiveScheduler struct {
	Registry 	ModelRegistry
}

func (s GluingNaiveScheduler) ScheduleGenericMsg(incoming goDelMar.GenericMsg) []ScheduledJob {
	job := make([]ScheduledJob, 1)

	newidx := findNextIndex(incoming)
	nextsolver := incoming.SolverList[newidx]

	for nextsolver == "GlueModels" {
		fmt.Printf("Found GlueModels reference at index: %d. ", newidx)

		glueArray := incoming.ModelPayload[FedHyperSupport.GlueID].([]interface{})
		tags := glueArray[newidx+1].(map[string]interface{})

		if len(tags) != 0 {
			fmt.Println("Gluing needed at this index.")
			incoming.ModelPayload[FedHyperSupport.IOtagID] = tags
		} else {
			fmt.Println("No gluing needed at this index.")
		}

		fmt.Println("Moving on to the next entry in SolverList.")
		newidx++
		if newidx >= len(incoming.SolverList) {
			newidx = 0
		}
		nextsolver = incoming.SolverList[newidx]
		fmt.Printf("Next index: %d. Next solver: %s.\n", newidx, nextsolver)
	}

	incoming.Index = newidx

	dest := s.Registry.GetQ(nextsolver)
	if dest == "" {
		dest = nextsolver
	}

	newbody, err := json.Marshal(incoming)
	goDelMar.FailOnError(err,"Failed to marshal outgoing message")

	job[0] = ScheduledJob{dest, newbody}

	return job
}

func (s GluingNaiveScheduler) Schedule(message []byte) []ScheduledJob {
	//job := make([]ScheduledJob,1)
	var incoming goDelMar.GenericMsg

	err := json.Unmarshal(message, &incoming)
	goDelMar.FailOnError(err,"Failed to unmarshal incoming message")

	return s.ScheduleGenericMsg(incoming)
	//newidx := findNextIndex(incoming)
	//nextsolver := incoming.SolverList[newidx]
	//
	//for nextsolver == "GlueModels" {
	//	fmt.Printf("Found GlueModels reference at index: %d. ", newidx)
	//
	//	glueArray := incoming.ModelPayload[FedHyperSupport.GlueID].([]interface{})
	//	tags := glueArray[newidx+1].(map[string]interface{})
	//
	//	if len(tags) != 0 {
	//		fmt.Println("Gluing needed at this index.")
	//		incoming.ModelPayload[FedHyperSupport.IOtagID] = tags
	//	} else {
	//		fmt.Println("No gluing needed at this index.")
	//	}
	//
	//	fmt.Println("Moving on to the next entry in SolverList.")
	//	newidx++
	//	if newidx >= len(incoming.SolverList) {
	//		newidx = 0
	//	}
	//	nextsolver = incoming.SolverList[newidx]
	//	fmt.Printf("Next index: %d. Next solver: %s.\n", newidx, nextsolver)
	//}
	//
	//incoming.Index = newidx
	//
	//dest := s.Registry.GetQ(nextsolver)
	//if dest == "" {
	//	dest = nextsolver
	//}
	//
	//newbody, err := json.Marshal(incoming)
	//goDelMar.FailOnError(err,"Failed to marshal outgoing message")
	//
	//job[0] = ScheduledJob{dest, newbody}
	//
	//return job
}


