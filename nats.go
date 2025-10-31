package main

import (
	"database/sql"
	"encoding/json"
	"log"

	"github.com/nats-io/stan.go"
)

func startNATSSubscriber(db *sql.DB, cache *Cache) {
	sc, err := stan.Connect("test-cluster", "order-service", stan.NatsURL("nats://localhost:4222"))
	if err != nil {
		log.Fatal("Не удалось подключиться к NATS Streaming:", err)
	}
	log.Println("Подключён к NATS Streaming")

	_, err = sc.Subscribe("orders", func(msg *stan.Msg) {
		var order Order
		if err := json.Unmarshal(msg.Data, &order); err != nil {
			log.Printf("Невалидное сообщение: %v", err)
			return
		}
		if order.OrderUID == "" {
			log.Println("Пропущено сообщение: пустой order_uid")
			return
		}

		payload, _ := json.Marshal(order)
		_, err := db.Exec(`
			INSERT INTO orders (id, payload)
			VALUES ($1, $2)
			ON CONFLICT (id) DO NOTHING`,
			order.OrderUID, payload)
		if err != nil {
			log.Printf("Ошибка записи в БД: %v", err)
			return
		}

		cache.Set(order.OrderUID, order)
		log.Printf("Сохранён заказ %s", order.OrderUID)
		log.Printf("В кэше теперь: %+v", order)
	})
	if err != nil {
		log.Fatal("Не удалось подписаться на канал:", err)
	}
}