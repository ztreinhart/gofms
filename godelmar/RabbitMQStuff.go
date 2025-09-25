package goDelMar

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"time"
	"strconv"
)

import (
	"github.com/rickar/props"
	"github.com/streadway/amqp"
)

func GetenvDefault(key, def string) string {
	val, set := os.LookupEnv(key)
	if set == true {
		return val
	} else {
		return def
	}
}

func FailOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
		panic(fmt.Sprintf("%s: %s", msg, err))
	}
}

func ReadPropFile(filename string) *props.Properties {
	file, err := os.Open(filename)
	FailOnError(err, "Failed to open file")

	properties, err := props.Read(bufio.NewReader(file))
	FailOnError(err, "Failed to read file")

	return properties
}

func ReadRMQprops(rmqdotprop string) amqp.URI {
	rmqprop := ReadPropFile(rmqdotprop)

	return amqp.URI{
		Scheme:   "amqp",
		Host:     rmqprop.Get("host"),
		Port:     5672,
		Username: rmqprop.Get("username"),
		Password: rmqprop.Get("password"),
		Vhost:    rmqprop.Get("vhost"),
	}
}

func ReadRMQENV() amqp.URI {
	var port int
	var err error

	portStr := os.Getenv("RMQ_PORT")

	if portStr == "" {
		port = 5672
	} else {
		port, err = strconv.Atoi(portStr)
		if err != nil {
			FailOnError(err, "Non-integer port specified.")
		}
	}

	return amqp.URI{
		Scheme:   "amqp",
		Host:     GetenvDefault("RMQ_HOST", "127.0.0.1"),
		Port:     port,
		Username: GetenvDefault("RMQ_USER", "fed_model"),
		Password: GetenvDefault("RMQ_PASS", "fed_model"),
		Vhost:    GetenvDefault("RMQ_VHOST", "fed_model"),
	}
}

func OpenRMQConnection(conProps amqp.URI) (*amqp.Connection, func()) {
	conn, err := amqp.Dial(conProps.String())
	FailOnError(err, "Failed to connect to RabbitMQ server.")
	return conn, func() {
		conn.Close()
	}
}

func DeclareQueue(conn *amqp.Connection, qname string) amqp.Queue {
	ch, err := conn.Channel()
	FailOnError(err, "Failed to open a channel.")
	defer ch.Close()

	q, err := ch.QueueDeclare(
		qname, // qname
		false, // durable
		false, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	FailOnError(err, "Failed to declare a queue.")
	return q
}

func DeclareQueueAutoDel(conn *amqp.Connection, qname string) amqp.Queue {
	ch, err := conn.Channel()
	FailOnError(err, "Failed to open a channel.")
	defer ch.Close()

	//var ttl int32
	//ttl = 1000
	//args := make(map[string]interface{})
	//args["x-expires"] = ttl;

	q, err := ch.QueueDeclare(
		qname, // qname
		false, // durable
		true, // delete when unused
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	)
	FailOnError(err, "Failed to declare a queue.")
	return q
}

func DeclareAndConsume(conn *amqp.Connection, qname string, autoack bool) (<-chan amqp.Delivery, func()) {
	q := DeclareQueue(conn, qname)
	ch, err := conn.Channel()
	if err != nil {
		FailOnError(err, "Failed to open an RMQ channel.")
	}

	msgs, err := ch.Consume(
		q.Name,  // queue
		"",      // consumer
		autoack, // auto-ack
		false,   // exclusive
		false,   // no-local
		false,   // no-wait
		nil,     // args
	)
	if err != nil {
		FailOnError(err, "Failed to register a consumer.")
	}
	return msgs, func() {
		ch.Close()
	}
}

func SendToQueue(conn *amqp.Connection, q amqp.Queue, b []byte) {
	ch, err := conn.Channel()
	FailOnError(err, "Failed to open a channel.")
	defer ch.Close()

	err = ch.Publish(
		"",     // exchange
		q.Name, // routing key
		false,  // mandatory
		false,  // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        b,
		})
	FailOnError(err, "Failed to publish a message!")
}

//This function will auto-ack deliveries.
func GetSingleDeliveryBlocking(conn *amqp.Connection, q amqp.Queue) amqp.Delivery {
	ch, err := conn.Channel()
	FailOnError(err, "Failed to open a channel!")
	defer ch.Close()

	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	FailOnError(err, "Failed to register a consumer!")

	d := <-msgs

	return d
}

func GetSingleDeliveryTimeout(conn *amqp.Connection, q amqp.Queue, t time.Duration) (amqp.Delivery, bool, error) {
	ch, err := conn.Channel()
	FailOnError(err, "Failed to open a channel!")
	defer ch.Close()

	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	FailOnError(err, "Failed to register a consumer!")

	select {
	case d := <-msgs:
		return d, true, nil
	case <-time.After(t):
		return amqp.Delivery{}, false, nil
	}
	return amqp.Delivery{}, false, errors.New("Something unexpected happened.")
}
