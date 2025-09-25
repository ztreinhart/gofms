package goDelMar

import (
	"encoding/json"
	"errors"
	"strings"
	"reflect"
)

type GenericMsg struct {
	SolverList   []string  `json:"solverlist"`
	Index        int       `json:"index,omitempty"`
	//InitialState int       `json:"initial_state,omitempty"`
	//StopCrit     int       `json:"stop_crit,omitempty"`
	//TypeDefn     string    `json:"type_defn,omitempty"`
	//Next         string    `json:"next,omitempty"`
	JobID        string `json:"job_id,omitempty"`
	ModelPayload map[string]interface{}
}

func (g *GenericMsg) UnmarshalJSON(data []byte) error {
	var payload map[string]interface{}
	e := json.Unmarshal(data, &payload)
	if e != nil {
		return e
	}

	sl := payload["solverlist"]
	if sl == nil {
		return errors.New("solverlist not found.")
	}
	g.SolverList = strings.Split(sl.(string), ",")
	delete(payload, "solverlist")

	i := payload["index"]
	if i != nil {
		g.Index = int(i.(float64))
		delete(payload, "index")
	} else {
		g.Index = -1
	}

	//init := payload["initial_state"]
	//if init == nil {
	//	return errors.New("initial_state not found.")
	//} else {
	//	g.InitialState = int(init.(float64))
	//	delete(payload, "initial_state")
	//}

	//stop := payload["stop_crit"]
	//if stop == nil {
	//	return errors.New("stop_crit not found.")
	//} else {
	//	g.StopCrit = int(stop.(float64))
	//	delete(payload, "stop_crit")
	//}

	//t := payload["type_defn"]
	//if t == nil {
	//	return errors.New("type_defn not found.")
	//} else {
	//	g.TypeDefn = t.(string)
	//	delete(payload, "type_defn")
	//}

	//n := payload["next"]
	//if n == nil {
	//	g.Next = ""
	//} else {
	//	g.Next = n.(string)
	//	delete(payload, "next")
	//}

	id := payload["job_id"]
	if id == nil {
		g.JobID = ""
	} else {
		g.JobID = id.(string)
		delete(payload, "job_id")
	}

	g.ModelPayload = payload

	return nil
}

func (g GenericMsg) MarshalJSON() ([]byte, error) {
	payload := g.ModelPayload
	payload["solverlist"] = strings.Join(g.SolverList, ",")
	if g.Index != -1 {
		payload["index"] = g.Index
	}
	//payload["initial_state"] = g.InitialState
	//payload["stop_crit"] = g.StopCrit
	//payload["type_defn"] = g.TypeDefn
	//payload["next"] = g.Next
	payload["job_id"] = g.JobID

	return json.Marshal(payload)
}

func (g GenericMsg) GetJSONFields() ([]string) {
	fieldNames := make([]string, 6)

	//From here: https://stackoverflow.com/questions/40864840/how-to-get-the-json-field-names-of-a-struct-in-golang
	val := reflect.ValueOf(g)
	for i := 0; i < val.Type().NumField(); i++ {
		// skips fields without json tag
		if tag, ok := val.Type().Field(i).Tag.Lookup("json"); ok {
			tag = strings.TrimSuffix(tag, ",omitempty")
			fieldNames = append(fieldNames, tag)
		}
	}

	return fieldNames
}

func (g GenericMsg) GetJSONFieldsSet() map[string]struct{} {
	fieldSet := make(map[string]struct{})

	val := reflect.ValueOf(g)
	for i := 0; i < val.Type().NumField(); i++ {
		// skips fields without json tag
		if tag, ok := val.Type().Field(i).Tag.Lookup("json"); ok {
			tag = strings.TrimSuffix(tag, ",omitempty")
			fieldSet[tag] = struct{}{}
		}
	}

	return fieldSet
}
