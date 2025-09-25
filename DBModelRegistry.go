package main

import (
	"bitbucket.org/smds/gofms/godelmar"
	"github.com/jinzhu/gorm"
	"github.com/satori/go.uuid"
	"strings"
	"database/sql"
	"encoding/json"
)

type DBModelRegistry struct {
	db *gorm.DB
}

func NewDBModelRegistry(db *gorm.DB) *DBModelRegistry {
	return &DBModelRegistry{db}
}

func (r *DBModelRegistry) GetRecord(n string) goDelMar.ModelRecord {
	var record goDelMar.ModelRecord
	r.db.Where("Name = ?", n).Or("UUID = ?", n).First(&record)
	return record
}

func (r *DBModelRegistry) GetQ(n string) string {
	record := r.GetRecord(n)

	//if record.IncomingQueue == "" {
	//	return n
	//}

	return record.IncomingQueue
}

func (r *DBModelRegistry) GetMsgType(n string) string {
	record := r.GetRecord(n)
	return record.MsgType
}

func (r *DBModelRegistry) GetSolverList(n string) []string {
	rec := r.GetRecord(n)
	if rec.SolverList.Valid {
		return strings.Split(rec.SolverList.String, ",")
	}
	return []string{}
}

func (r *DBModelRegistry) IsSubAssembly(n string) bool {
	record := r.GetRecord(n)
	return record.SubAssem
}

func (r *DBModelRegistry) GetSubAssemParams(n string) map[string]interface{} {
	rec := r.GetRecord(n)
	var j map[string]interface{}
	err := json.Unmarshal(rec.SubAssemParams.RawMessage, &j)
	if err != nil {
		goDelMar.FailOnError(err, "Failed to unmarshal subassembly parameters.")
	}
	return j
}

func (r *DBModelRegistry) RegisterModelRecord(m goDelMar.ModelRecord) {
	var temp goDelMar.ModelRecord
	notfound := r.db.First(&temp, "uuid = ?", m.UUID).RecordNotFound()
	if notfound {
		r.db.Create(&m)
	} else {
		r.db.Update(&m)
	}
}

func (r *DBModelRegistry) RegisterModelSimple(name, queue, msg string, subm bool, list string) {
	r.RegisterModelRecord(
		goDelMar.ModelRecord{
			UUID:          uuid.NewV4().String(),
			Name:          name,
			IncomingQueue: queue,
			MsgType:       msg,
			SubAssem:      subm,
			SolverList:    sql.NullString{list, true},
		})
}

func (r *DBModelRegistry) DeRegisterModel(n string) {
	var temp goDelMar.ModelRecord
	notfound := r.db.First(&temp, "name = ?", n).RecordNotFound()
	if !notfound {
		r.db.Delete(&temp)
	}
}

func (r *DBModelRegistry) ListRegisteredRecords() []goDelMar.ModelRecord {
	var records []goDelMar.ModelRecord
	r.db.Find(&records)
	return records
}

func (r *DBModelRegistry) ListRegisteredNames() []string {
	records := r.ListRegisteredRecords()
	names := make([]string, len(records))

	for i, record := range (records) {
		names[i] = record.Name
	}

	return names
}



func (r *DBModelRegistry) RegisterModel(
	uuid, name, descr, SolverList, AuthorID string,
	Sub bool,
	MajVer, MinVer uint) {

	model := goDelMar.ModelRecord{
		UUID:         uuid,
		Name:         name,
		Description:  descr,
		SolverList:   sql.NullString{SolverList, true},
		SubAssem:     Sub,
		MajorVersion: sql.NullInt64{int64(MajVer), true},
		MinorVersion: sql.NullInt64{int64(MinVer), true},
	}

	var user goDelMar.UserRecord
	notfound := r.db.First(&user, "user_id = ?", AuthorID).RecordNotFound()
	if !notfound {
		model.Author = &user
	}

	r.RegisterModelRecord(model)
}

func (r *DBModelRegistry) ImportPropFile(filename string) {
	props := goDelMar.ReadPropFile(filename)

	solvernames := strings.Split(props.Get("solvers"), ",")
	qnames := strings.Split(props.Get("qnames"), ",")
	msgtypes := strings.Split(props.Get("msgtypes"), ",")

	for i := 0; i < len(solvernames); i++ {
		r.RegisterModelSimple(solvernames[i], qnames[i], msgtypes[i], false, "")
	}

}
