package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
)

func echoHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем имя хоста (удобно, чтобы видеть, какой Pod ответил)
	host, _ := os.Hostname()

	// Первая строка — метод, путь и адрес пода
	fmt.Fprintf(w, "[%s] %s %s (from pod: %s)\n", r.Proto, r.Method, r.URL.Path, host)

	// Копируем тело запроса обратно в ответ
	// Для GET запросов будет написано (empty body)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	if len(body) > 0 {
		w.Write(body)
	} else {
		fmt.Fprintln(w, "(empty body)")
	}
}

func main() {
	http.HandleFunc("/", echoHandler)

	addr := net.JoinHostPort("", "8080")
	fmt.Println("Starting echo server on", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		panic(err)
	}
}
