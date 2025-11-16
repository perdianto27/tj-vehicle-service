package rabbitmq

import (
	"log"
)

func StartGeofenceWorker() {
	conn := GetConnection()
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	exchange := "fleet.events"
	queueName := "geofence_alerts"

	if _, err := ch.QueueDeclare(queueName, true, false, false, false, nil); err != nil {
		log.Fatal(err)
	}

	if err := ch.ExchangeDeclare(
			exchange, // name
			"fanout", // type
			true,     // durable
			false,    // auto-delete
			false,    // internal
			false,    // no-wait
			nil,      // args
	); err != nil {
			log.Fatal("Failed to declare exchange:", err)
	}

	if err := ch.QueueBind(queueName, "", exchange, false, nil); err != nil {
		log.Fatal(err)
	}

	msgs, err := ch.Consume(queueName, "", true, false, false, false, nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Geofence worker started, waiting for messages...")

	go func() {
		for d := range msgs {
			log.Printf("Received geofence event: %s", d.Body)
			// TODO: kirim notifikasi, simpan history, dsb
		}
	}()
}