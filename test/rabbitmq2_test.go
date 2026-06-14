package test

import (
	"github.com/streadway/amqp"
	"log"
	"testing"
)

func TestRabbitmq2(t *testing.T) {
	conn, err := amqp.Dial("amqp://admin:admin@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	consume, err := ch.Consume("queueName2", "queueName2", false, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}
	for msg := range consume {
		log.Printf("Received a message: %s", msg.Body)
		msg.Ack(false)
	}

}
