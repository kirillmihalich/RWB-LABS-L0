package main

import (
	"os"
	"log"
	"github.com/nats-io/stan.go"
)

func main() {
	data, err := os.ReadFile("model.json")
	if err != nil {
		log.Fatal("Не найден model.json:", err)
	}

	sc, err := stan.Connect("test-cluster", "publisher", stan.NatsURL("nats://localhost:4222"))
	if err != nil {
		log.Fatal(err)
	}
	defer sc.Close()

	err = sc.Publish("orders", data)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Заказ из model.json отправлен!")
}