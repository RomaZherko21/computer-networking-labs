package http4

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type Http4Client struct {
	Conn net.Conn
}

func NewHttp4ClientConnection(host string) *Http4Client {
	conn, err := net.Dial("tcp", host)
	if err != nil {
		fmt.Println("http4request: Ошибка при подключении к серверу:", err)
		return nil
	}

	return &Http4Client{
		Conn: conn,
	}
}

func (h Http4Client) Http4request(message string, header string) string {
	_, err := h.Conn.Write([]byte(header + " SPLITTER " + message + "\n"))
	if err != nil {
		fmt.Println("Ошибка при отправке сообщения:", err)
		return ""
	}

	response, err := bufio.NewReader(h.Conn).ReadString('\n')
	if err != nil {
		fmt.Println("Ошибка при получении ответа:", err)
		return ""
	}

	return response
}

func (h Http4Client) CloseConnection() {
	h.Conn.Close()
}

// FOR SERVER
type Http4Listener struct {
	ln net.Listener
}

func NewHttp4ServerListener(port string) *Http4Listener {
	ln, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Ошибка при запуске сервера:", err)
		return nil
	}

	return &Http4Listener{
		ln: ln,
	}
}

func (h Http4Listener) ListenHandshakes() {
	for {
		conn, err := h.ln.Accept()
		if err != nil {
			fmt.Println("Ошибка при принятии подключения:", err)
			continue
		}

		go h.Http4parseMessage(conn)
	}
}

func (h Http4Listener) Http4parseMessage(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Ошибка при чтении сообщения:", err)
			return
		}

		res := strings.Split(message, " SPLITTER ")

		fmt.Printf("Полученный Header: %s \n", res[0])
		fmt.Printf("Полученный Body: %s \n", res[1])

		resMessage := message
		if res[0] == "Upper" {
			resMessage = strings.ToUpper(message)
		}

		_, err = conn.Write([]byte(resMessage))
		if err != nil {
			fmt.Println("Ошибка при отправке ответа:", err)
			return
		}
	}
}

func (h Http4Listener) CloseListener() {
	h.ln.Close()
}
