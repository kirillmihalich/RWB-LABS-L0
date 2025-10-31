package main

import (
	"log"
)

func main() {
	log.Println("Инициализация БД...")
	initDB()

	log.Println("Создание кэша...")
	cache := NewCache()
	cache.LoadFromDB(db)

	log.Println("Запуск подписки на NATS...")
	go startNATSSubscriber(db, cache)

	log.Println("Запуск HTTP-сервера...")
	startHTTPServer(cache)
}