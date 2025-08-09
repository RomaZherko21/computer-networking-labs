package main

import (
	"fmt"
	"lab-2-tcp-server/http4"
)

func main() {
	ln := http4.NewHttp4ServerListener(":8080")
	defer ln.CloseListener()

	fmt.Println("TCP сервер запущен и ожидает подключения...")

	ln.ListenHandshakes()
}
