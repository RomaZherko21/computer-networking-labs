package main

import (
	"fmt"
	"lab-2-tcp-client/http4"
	"time"
)

func main() {
	conn := http4.NewHttp4ClientConnection("127.0.0.1:8080")
	defer conn.CloseConnection()

	i := 1
	for {
		message := fmt.Sprintf("Hello, TCP server! Message: %d", i)
		header := "Nothing"
		if i%2 == 0 {
			header = "Upper"
		}

		response := conn.Http4request(message, header)
		fmt.Printf("Получен ответ от сервера: %s", response)

		time.Sleep(5 * time.Second)
		i++
	}
}
