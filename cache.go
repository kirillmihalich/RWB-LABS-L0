package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"sync"
)

type Cache struct {
	mu    sync.RWMutex
	items map[string]Order
}

func NewCache() *Cache {
	return &Cache{items: make(map[string]Order)}
}

func (c *Cache) Set(id string, order Order) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[id] = order
}

func (c *Cache) Get(id string) (Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	order, ok := c.items[id]
	return order, ok
}

func (c *Cache) LoadFromDB(db *sql.DB) {
	rows, err := db.Query("SELECT id, payload FROM orders")
	if err != nil {
		log.Printf("Ошибка загрузки из БД: %v", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		var payload []byte
		if err := rows.Scan(&id, &payload); err != nil {
			log.Printf("Ошибка сканирования строки: %v", err)
			continue
		}
		var order Order
		if err := json.Unmarshal(payload, &order); err != nil {
			log.Printf("Невалидный JSON для заказа %s", id)
			continue
		}
		c.Set(id, order)
	}
	log.Printf("Кэш восстановлен из БД: %d заказов", len(c.items))
}