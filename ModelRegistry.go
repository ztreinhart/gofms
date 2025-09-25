package main

import "bitbucket.org/smds/gofms/godelmar"

//type ModelRecord struct {
//	Name            string
//	Q               string
//	MsgType         string
//	SubAssem        bool
//	Solverlist      string
//	InputContracts  []string
//	OutputContracts []string
//}

type ModelRegistry interface {
	GetRecord(n string) goDelMar.ModelRecord
	GetQ(n string) string
	GetMsgType(n string) string
	GetSolverList(n string) []string
	IsSubAssembly(n string) bool
	GetSubAssemParams(n string) map[string]interface{}
	RegisterModelRecord(m goDelMar.ModelRecord)
	RegisterModelSimple(name, queue, msg string, subm bool, list string)
	DeRegisterModel(n string)
	ListRegisteredRecords() []goDelMar.ModelRecord
	ListRegisteredNames() []string
}