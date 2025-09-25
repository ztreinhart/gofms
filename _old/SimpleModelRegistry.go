package old

import (
	"sync"
	"bitbucket.org/smds/godelmar"
	"strings"
	"encoding/json"
	"os"
	"bufio"
	"database/sql"
)

type SimpleModelRegistry struct {
	lock    *sync.RWMutex
	RegList map[string]goDelMar.ModelRecord
}

func NewSimpleModelRegistry() *SimpleModelRegistry {
	m := &SimpleModelRegistry{}
	m.lock = &sync.RWMutex{}
	m.RegList = make(map[string]goDelMar.ModelRecord)
	return m
}

func (r *SimpleModelRegistry) GetRecord(n string) goDelMar.ModelRecord {
	var rec goDelMar.ModelRecord

	r.lock.RLock()

	rec = r.RegList[n]

	r.lock.RUnlock()

	return rec
}

func (r *SimpleModelRegistry) GetQ(n string) string {
	rec := r.GetRecord(n)
	//if rec.Name == "" {
	//	return n
	//}
	return rec.IncomingQueue
}

func (r *SimpleModelRegistry) GetMsgType(n string) string {
	rec := r.GetRecord(n)
	return rec.MsgType
}

func (r *SimpleModelRegistry) IsSubAssembly(n string) bool {
	rec := r.GetRecord(n)
	return rec.SubAssem
}

func (r *SimpleModelRegistry) GetSolverlist(n string) []string {
	rec := r.GetRecord(n)

	if rec.SubAssem == false {
		var list []string
		return list
	}

	return strings.Split(rec.SolverList.String, ",")
}

func (r *SimpleModelRegistry) RegisterModelRecord(m goDelMar.ModelRecord) {
	r.lock.Lock()

	r.RegList[m.Name] = m

	r.lock.Unlock()
}

func (r *SimpleModelRegistry) RegisterModelSimple(name, queue, msg string, subm bool, list string) {
	r.RegisterModelRecord(
		goDelMar.ModelRecord{
			Name:          name,
			IncomingQueue: queue,
			MsgType:       msg,
			SubAssem:      subm,
			SolverList:    sql.NullString{list, true},
		})
}

func (r *SimpleModelRegistry) DeRegisterModel(n string) {
	r.lock.Lock()

	delete(r.RegList, n)

	r.lock.Unlock()
}

func (r *SimpleModelRegistry) ListRegisteredRecords() []goDelMar.ModelRecord {
	r.lock.RLock()

	list := make([]goDelMar.ModelRecord, len(r.RegList))

	i := 0
	for _, value := range r.RegList {
		list[i] = value
		i++
	}

	r.lock.RUnlock()

	return list
}

func (r *SimpleModelRegistry) ListRegisteredNames() []string {
	r.lock.RLock()

	list := make([]string, len(r.RegList))

	i := 0
	for key := range r.RegList {
		list[i] = key
		i++
	}

	r.lock.RUnlock()

	return list
}

func (r *SimpleModelRegistry) ImportPropFile(filename string) {
	props := goDelMar.ReadPropFile(filename)

	solvernames := strings.Split(props.Get("solvers"), ",")
	qnames := strings.Split(props.Get("qnames"), ",")
	msgtypes := strings.Split(props.Get("msgtypes"), ",")

	//var emptyList []string

	for i := 0; i < len(solvernames); i++ {
		r.RegisterModelSimple(solvernames[i], qnames[i], msgtypes[i], false, "")
	}

}

func (r *SimpleModelRegistry) ExportJSONStr() string {
	r.lock.RLock()
	defer r.lock.RUnlock()

	j, err := json.MarshalIndent(r.RegList, "", "   ")
	if err != nil {
		panic(err)
	}

	jstr := string(j[:])

	return jstr
}

func (r *SimpleModelRegistry) ImportJSONStr(j string) {
	r.lock.Lock()
	defer r.lock.Unlock()

	jarr := []byte(j)
	err := json.Unmarshal(jarr, &r.RegList)
	if err != nil {
		panic(err)
	}
}

func (r *SimpleModelRegistry) WriteJSONFile(fname string) error {
	r.lock.RLock()
	defer r.lock.RUnlock()

	f, err := os.Create(fname)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriter(f)
	defer bw.Flush()

	jenc := json.NewEncoder(bw)
	jenc.SetIndent("", "   ")

	err = jenc.Encode(r.RegList)
	if err != nil {
		return err
	}

	return nil
}

func (r *SimpleModelRegistry) ReadJSONFile(fname string) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	f, err := os.Open(fname)
	if err != nil {
		return err
	}
	defer f.Close()

	br := bufio.NewReader(f)
	jdec := json.NewDecoder(br)

	err = jdec.Decode(&r.RegList)
	if err != nil {
		return err
	}

	return nil
}
