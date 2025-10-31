package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
)

func startHTTPServer(cache *Cache) {
	http.HandleFunc("/order/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/order/")
		if id == "" || id == "/" {
			http.Error(w, "Укажите ID заказа", http.StatusBadRequest)
			return
		}

		order, ok := cache.Get(id)
		if !ok {
			http.Error(w, "Заказ не найден", http.StatusNotFound)
			return
		}

		tmpl := `
<!DOCTYPE html>
<html><head><title>Заказ {{.OrderUID}}</title></head>
<body>
<h1>Заказ {{.OrderUID}}</h1>
<p><b>Клиент:</b> {{.Delivery.Name}} ({{.Delivery.Phone}})</p>
<p><b>Адрес:</b> {{.Delivery.Address}}, {{.Delivery.City}}, {{.Delivery.Region}}, {{.Delivery.Zip}}</p>
<p><b>Сумма:</b> ${{.Payment.Amount}}</p>
<p><b>Товаров:</b> {{len .Items}}</p>
</body></html>`
		t, _ := template.New("order").Parse(tmpl)
		t.Execute(w, order)
	})

	log.Println("HTTP-сервер запущен на :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}