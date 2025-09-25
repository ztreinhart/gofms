package goDelMar

import "github.com/streadway/amqp"

type InitFunction func() (interface{}, error)

type RMQConnectionPool struct {
	size int
	conn chan *amqp.Connection
}

/**
 Call the init function size times. If the init function fails during any call, then
 the creation of the pool is considered a failure.
 We call the same function size times to make sure each connection shares the same
 state.
*/
func (p *RMQConnectionPool) InitPool(size int, uri amqp.URI) error {
	// Create a buffered channel allowing size senders
	p.conn = make(chan *amqp.Connection, size)
	for x := 0; x < size; x++ {
		conn, err := openPoolConnection(uri)
		if err != nil {
			return err
		}

		// If the init function succeeded, add the connection to the channel
		p.conn <- conn
	}
	p.size = size
	return nil
}

func (p *RMQConnectionPool) GetConnection() *amqp.Connection {
	return <-p.conn
}

func (p *RMQConnectionPool) ReleaseConnection(conn *amqp.Connection) {
	p.conn <- conn
}

func (p *RMQConnectionPool) CloseAllConnections() {
	for i := 0; i < p.size; i++ {
		conn := p.GetConnection()
		conn.Close()
	}
}

func openPoolConnection(conProps amqp.URI) (*amqp.Connection, error) {
	conn, err := amqp.Dial(conProps.String())
	return conn, err
}