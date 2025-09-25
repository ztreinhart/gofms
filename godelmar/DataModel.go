package goDelMar

import (
	"fmt"
	"time"
	"database/sql"
)

import (
	"github.com/jinzhu/gorm"
	"github.com/jinzhu/gorm/dialects/postgres"
)

//TODO: Might want to think about changing NullStrings/NullInts to pointers.....
type ModelRecord struct {
	UUID            string `gorm:"PRIMARY_KEY;INDEX;NOT NULL"`
	Name            string `gorm:"INDEX;NOT NULL;UNIQUE"`
	Description     string
	IncomingQueue   string
	MsgType         string
	SubAssem        bool
	SolverList      sql.NullString
	SubAssemParams 	postgres.Jsonb
	InputContracts  []*MsgContractRecord `gorm:"many2many:input_contracts"`
	OutputContracts []*MsgContractRecord `gorm:"many2many:output_contracts"`
	MajorVersion    sql.NullInt64
	MinorVersion    sql.NullInt64
	Author          *UserRecord
	AuthorID        uint
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

type MsgContractRecord struct {
	UUID                string `gorm:"PRIMARY_KEY;INDEX;NOT NULL"`
	Name                string `gorm:"INDEX;NOT NULL;UNIQUE"`
	Description         string
	VariableDescription []*ContractVar
	WhereUsedInput      []*ModelRecord `gorm:"many2many:input_contracts"`
	WhereUsedOutput     []*ModelRecord `gorm:"many2many:output_contracts"`
	MajorVersion        sql.NullInt64
	MinorVersion        sql.NullInt64
	Author              *UserRecord
	AuthorID            uint
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

type ContractVar struct {
	//gorm.Model
	MsgContractRecordUUID string	`gorm:"PRIMARY_KEY"`
	VarName               string	`gorm:"PRIMARY_KEY"`
	VarType               string
	//CreatedAt           time.Time
	//UpdatedAt           time.Time
	//DeletedAt           *time.Time
}

type UserRecord struct {
	gorm.Model
	FirstName sql.NullString
	LastName  sql.NullString
	UserID    string `gorm:"UNIQUE;NOT NULL;INDEX"`
	Email     string `gorm:"UNIQUE;NOT NULL;INDEX"`
}

func MigrateSchema(DB *gorm.DB) []error {
	return DB.AutoMigrate(&ModelRecord{}, &MsgContractRecord{}, &ContractVar{}, &UserRecord{}).GetErrors()
}

//func GetModelbyUUID(DB *gorm.DB, uuid string) (ModelRecord,error) {
//	var model ModelRecord
//
//	notfound := DB.Where("uuid = ?", uuid).First(&model).RecordNotFound()
//
//	if notfound {
//		return model, errors.New("Model not found")
//	}
//
//
//	return model, nil
//}
//
//func GetModelRecordbyName(DB *gorm.DB, name string) (ModelRecord,error) {
//	return ModelRecord{},nil
//}

func (m ModelRecord) GetAuthorFullName() string {
	// TODO: Might not even be necessary.
	if m.Author != nil {
		if m.Author.FirstName.Valid && m.Author.LastName.Valid {
			return fmt.Sprintf("%s %s", m.Author.FirstName.String, m.Author.LastName.String)
		} else if m.Author.UserID != "" {
			return m.Author.UserID
		}
	}

	return "Unknown"
}

func (u UserRecord) GetAuthorFullName() string {
	if u.FirstName.Valid && u.LastName.Valid {
		return fmt.Sprintf("%s %s", u.FirstName.String, u.LastName.String)
	} else if u.UserID != "" {
		return u.UserID
	}

	return "Unknown"
}
