package main

import (
	FedHyperSupport "bitbucket.org/smds/gofms/go-hyper-support"
	"fmt"
	"strings"
	"encoding/json"
	"bitbucket.org/smds/gofms/godelmar"
	//"bitbucket.org/smds/gofms/go-hyper-support"
	"github.com/streadway/amqp"
	"github.com/satori/go.uuid"
)

type SubAssemblyScheduler struct {
	Registry ModelRegistry
	RMQConn  *amqp.Connection
}

func (s SubAssemblyScheduler) Init(props amqp.URI, reg ModelRegistry) error {
	s.Registry = reg
	// fmt.Printf("%s: Dialing RMQ and opening connection.\n", inQname)
	var err error
	s.RMQConn, err = amqp.Dial(props.String())
	if err != nil {
		return err
	}
	return nil
}

func (s SubAssemblyScheduler) ScheduleGenericMsg(incoming goDelMar.GenericMsg) []ScheduledJob {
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

	fmt.Printf("Is the %s model a subassembly? ", nextsolver)
	if s.Registry.IsSubAssembly(nextsolver) {
		fmt.Println("YES!")
		return s.RunSubAssem(incoming, nextsolver)
	}

	fmt.Println("NO.")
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

func (s SubAssemblyScheduler) Schedule(message []byte) []ScheduledJob {

	var incoming goDelMar.GenericMsg

	err := json.Unmarshal(message, &incoming)
	goDelMar.FailOnError(err, "Failed to unmarshal incoming message")

	//fmt.Println(incoming.ModelPayload["26614f2c-5aff-4fc0-ba72-f16d9c22703f"])

	return s.ScheduleGenericMsg(incoming)

}

func (s SubAssemblyScheduler) RunSubAssem(urmsg goDelMar.GenericMsg, name string) []ScheduledJob {
	// Generate an ID for the subassembly job.
	id := uuid.NewV4()
	fmt.Printf("SUB: Generate an ID for the subassembly job: %s\n", id.String())

	// Declare the queue where the subassembly results will go.
	fmt.Print("SUB: Declaring the subassembly results queue... ")
	goDelMar.DeclareQueue(s.RMQConn, id.String())
	fmt.Println("Done.")

	// Build our subassembly job message.
	fmt.Print("SUB: Building subassembly job message... ")
	//Deep copy the payload.
	subPayload := make(map[string]interface{})
	for key, value := range urmsg.ModelPayload {
		subPayload[key] = value
	}

	submsg := goDelMar.GenericMsg{
		SolverList:   s.Registry.GetSolverList(name),
		Index:        -1,
		//InitialState: urmsg.InitialState,
		//StopCrit:     urmsg.StopCrit,
		//TypeDefn:     s.Registry.GetMsgType(name),
		JobID:        id.String(),
		ModelPayload: subPayload,
	}
	submsg.SolverList = append(submsg.SolverList, id.String())
	fmt.Println("Done.")
	fmt.Printf("SUB:\tSubmodel solverlist: %s\n", strings.Join(submsg.SolverList, ","))

	// Handle substitution of subassembly parameters, if present in the registry.
	revert := make([]string, 0, 5)
	remove := make([]string, 0, 5)
	subParams := s.Registry.GetSubAssemParams(name)
	if subParams != nil {
		for k, v := range subParams {
			// Insert the key and value into submessage.
			submsg.ModelPayload[k] = v

			// If the key exists in the sub params *and* the original payload:
			if _, ok := urmsg.ModelPayload[k]; ok {
				// Mark key for reversion after subassembly runs.
				revert = append(revert, k)
			} else { //If the key exists in the sub params but not in the original payload:
				//Mark key for removal after subassembly is run.
				remove = append(remove, k)
			}
		}
	}

	// Send the subassembly job through the scheduler.
	fmt.Print("SUB: Scheduling subassembly job... ")
	jobs := s.ScheduleGenericMsg(submsg)
	fmt.Println("Done.")

	// Send the scheduled job(s) on to models.
	fmt.Print("SUB: Sending the scheduled job(s) on to the models... ")
	for _, job := range jobs {
		s.sendJob(job)
		// go s.sendJob(job) //Concurrent version.
	}
	fmt.Println("Done.")

	// Wait for results.
	fmt.Println("SUB: Waiting for results... ")
	delivery := s.waitForResults(id)
	fmt.Println("Done.")

	// Unmarshal into our subassembly GenericMsg
	fmt.Print("SUB: Unmarshaling results into the submsg we created earlier... ")
	err := json.Unmarshal(delivery.Body, &submsg)
	goDelMar.FailOnError(err, "Failed to unmarshal incoming message")
	fmt.Println("Done.")

	//Remove and revert subassembly parameters.
	for _, r := range remove {
		delete(submsg.ModelPayload, r)
	}

	for _, r := range revert {
		submsg.ModelPayload[r] = urmsg.ModelPayload[r]
	}

	// Update the original message with subassembly results.
	fmt.Print("SUB: Updating the original payload with subassembly results... ")
	urmsg.ModelPayload = submsg.ModelPayload
	urmsg.Index++
	fmt.Println("Done.")

	// Send the original message back through the scheduler.
	fmt.Print("SUB: Scheduling the updated original message... ")
	jobs = s.ScheduleGenericMsg(urmsg)
	fmt.Println("Done.")

	return jobs
}

func (s SubAssemblyScheduler) sendJob(j ScheduledJob) {
	q := goDelMar.DeclareQueue(s.RMQConn, j.Destination)
	goDelMar.SendToQueue(s.RMQConn, q, j.Body)
}

func (s SubAssemblyScheduler) waitForResults(id uuid.UUID) amqp.Delivery {
	var del amqp.Delivery

	// Open a new RMQ channel.
	ch, err := s.RMQConn.Channel()
	goDelMar.FailOnError(err, "Failed to open a channel.")

	// Register a consumer for the results.
	msgs, err := ch.Consume(
		id.String(), // queue
		id.String(), // consumer
		true,        // auto-ack
		true,        // exclusive
		false,       // no-local
		false,       // no-wait
		nil,         // args
	)
	goDelMar.FailOnError(err, "Failed to register a consumer.")

	// Get the first message, then close the RMQ channel, dropping all others.
	for msg := range msgs {
		del = msg
		ch.Close()
		break
	}

	return del
}
