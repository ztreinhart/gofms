package main

import (
	"fmt"
	"log"
	"os"
)

import (
	"bitbucket.org/smds/gofms/godelmar"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/postgres"
)

const OUTGOING_CONNECTIONS = 22

func main() {
	//Initialize logging.
	logCloser := initLogging()
	if logCloser != nil {
		defer logCloser()
	}

	//Read environment variables.
	fmt.Print("Reading environment variables... ")

	//solverPropFileName := goDelMar.GetenvDefault("SOLVERREG_FILE", "solverreg.prop")

	incomingUserQname := goDelMar.GetenvDefault("INCOMING_Q", "FMSUSER_REQCHANNEL")
	incomingFMSQname := goDelMar.GetenvDefault("OUTGOING_Q", "FMSINCHANNEL")

	connProps := goDelMar.ReadRMQENV()

	dbArgs := buildGORMArgs()

	fmt.Println("Done.")

	//Open the PostgreSQL connection.
	fmt.Print("Opening database connection... ")
	db, err := gorm.Open("postgres", dbArgs)
	if err != nil {
		panic("failed to connect database")
	}
	defer db.Close()
	fmt.Println("Done.")

	//Migrate the schema in case there've been any updates.
	fmt.Print("Migrating database schema... ")
	errs := goDelMar.MigrateSchema(db)
	if len(errs) != 0 {
		panic(errs)
	}
	fmt.Println("Done.")

	//Initialize the model registry and read in the solver registration file.
	fmt.Print("Reading solver registration file and initializing model registry... ")
	modelRegistry := NewDBModelRegistry(db)
	//modelRegistry := gofmslibs.NewSimpleModelRegistry()
	//modelRegistry.ImportPropFile(solverPropFileName)
	fmt.Println("Done.")

	//Initialize the outgoing connection pool. (See RMQConnectionPool.go in goDelMar project)
	fmt.Print("Initializing outgoing connection pool... ")
	connPool := &goDelMar.RMQConnectionPool{}
	connPool.InitPool(OUTGOING_CONNECTIONS,connProps)
	defer connPool.CloseAllConnections()
	fmt.Println("Done.")

	//Create an instance of an FMSscheduler to pass into message processors.
	//sched := gofmslibs.NaiveScheduler{modelRegistry}
	//sched := gofmslibs.GluingNaiveScheduler{modelRegistry}
	incomingSched := SubAssemblyScheduler{Registry: modelRegistry, RMQConn: connPool.GetConnection()}
	defer connPool.ReleaseConnection(incomingSched.RMQConn)
	//sched.Init(connProps,modelRegistry)

	internalSched := SubAssemblyScheduler{Registry: modelRegistry, RMQConn: connPool.GetConnection()}
	defer connPool.ReleaseConnection(internalSched.RMQConn)

	//Initialize and start up the message processors for the user queue and the FMS queue.
	fmt.Println("Initializing user facing message processor... ")
	userProc := IncomingMessageProcessor{}
	userProc.Init(incomingUserQname,connProps,connPool,incomingSched)
	defer userProc.StopProcessing()
	fmt.Println("Done.")

	fmt.Println("Initializing internal message processor... ")
	FMSProc := InternalMessageProcessor{}
	FMSProc.Init(incomingFMSQname,connProps,connPool,internalSched)
	defer FMSProc.StopProcessing()
	fmt.Println("Done.")

	fmt.Print("Starting user message processor... ")
	go userProc.ProcessMessages()
	fmt.Println("Done.")

	fmt.Print("Starting internal message processor... ")
	go FMSProc.ProcessMessages()
	fmt.Println("Done.")

	//Wait forever.
	fmt.Println("\nMain thread blocking forever.\n")
	blockForever()
}

func initLogging() func() {
	//Setup logging.
	fmt.Println("Setting up logging...")
	logFile := goDelMar.GetenvDefault("LOG_FILE", "gofms.log")
	fmt.Printf("Log filename: %s\n", logFile)
	f, err := os.Create(logFile)
	if err != nil {
		fmt.Println(err)
		return nil
	} else {
		log.SetOutput(f)
	}

	return func() {
		f.Close()
	}
}

func buildGORMArgs() string {
	host := goDelMar.GetenvDefault("DB_HOST", "127.0.0.1")
	user := goDelMar.GetenvDefault("DB_USER", "gorm_test")
	name := goDelMar.GetenvDefault("DB_NAME", "gorm_test")
	ssl := goDelMar.GetenvDefault("DB_SSL", "disable")
	pass := goDelMar.GetenvDefault("DB_PASS", "gorm")

	return fmt.Sprintf("host=%s user=%s dbname=%s sslmode=%s password=%s", host, user, name, ssl, pass)
}

func blockForever() {
	select{}
}