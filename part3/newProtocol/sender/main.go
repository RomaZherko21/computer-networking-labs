package main

import (
	"fmt"
	"log"
	"net"
	"syscall"
	"time"
	"unsafe"
)

// IP заголовок
type IPHeader struct {
	VersionIHL     uint8
	TypeOfService  uint8
	TotalLength    uint16
	Identification uint16
	FlagsOffset    uint16
	TTL            uint8
	Protocol       uint8
	Checksum       uint16
	SourceIP       [4]byte
	DestIP         [4]byte
}

// Пользовательский протокол (простой заголовок)
type CustomHeader struct {
	Magic  uint32 // Магическое число для идентификации
	Length uint16 // Длина данных
	Type   uint8  // Тип сообщения
	Flags  uint8  // Флаги
}

func main() {
	// Создаем raw socket
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, syscall.IPPROTO_RAW)
	if err != nil {
		log.Fatal("Ошибка создания raw socket:", err)
	}
	defer syscall.Close(fd)

	// Разрешаем отправку собственных IP заголовков
	err = syscall.SetsockoptInt(fd, syscall.IPPROTO_IP, syscall.IP_HDRINCL, 1)
	if err != nil {
		log.Fatal("Ошибка установки IP_HDRINCL:", err)
	}

	// Получаем локальный IP адрес
	localIP := getLocalIP()
	fmt.Printf("Локальный IP: %s\n", localIP)

	// Создаем IP заголовок с localhost адресами
	ipHeader := &IPHeader{
		VersionIHL:     0x45, // IPv4, длина заголовка 20 байт
		TypeOfService:  0x00,
		TotalLength:    0x0028, // 40 байт (20 IP + 20 пользовательский)
		Identification: 0x1234,
		FlagsOffset:    0x4000, // Don't fragment
		TTL:            64,
		Protocol:       255, // Пользовательский протокол
		Checksum:       0,
		SourceIP:       [4]byte{127, 0, 0, 1}, // localhost
		DestIP:         [4]byte{127, 0, 0, 1}, // localhost
	}

	// Создаем пользовательский заголовок
	customHeader := &CustomHeader{
		Magic:  0xDEADBEEF,
		Length: 12, // Длина данных
		Type:   1,  // Тип сообщения
		Flags:  0,  // Флаги
	}

	// Отправляем пакет в цикле
	addr := &syscall.SockaddrInet4{
		Addr: [4]byte{127, 0, 0, 1}, // localhost
	}

	for i := 1; i <= 20; i++ {
		// Обновляем данные
		data := []byte(fmt.Sprintf("Hello, Raw IP! Message #%d", i))
		customHeader.Length = uint16(len(data))

		// Пересобираем пакет
		packet := make([]byte, 0)
		packet = append(packet, (*[20]byte)(unsafe.Pointer(ipHeader))[:]...)
		packet = append(packet, (*[8]byte)(unsafe.Pointer(customHeader))[:]...)
		packet = append(packet, data...)

		// Пересчитываем checksum
		ipHeader.Checksum = calculateChecksum(packet[:20])
		copy(packet[:20], (*[20]byte)(unsafe.Pointer(ipHeader))[:])

		err = syscall.Sendto(fd, packet, 0, addr)
		if err != nil {
			log.Fatal("Ошибка отправки:", err)
		}

		fmt.Printf("Пакет #%d отправлен успешно!\n", i)
		time.Sleep(2 * time.Second)
	}
}

func calculateChecksum(data []byte) uint16 {
	var sum uint32
	for i := 0; i < len(data)-1; i += 2 {
		sum += uint32(data[i])<<8 + uint32(data[i+1])
	}
	if len(data)%2 == 1 {
		sum += uint32(data[len(data)-1]) << 8
	}
	for sum > 0xffff {
		sum = (sum >> 16) + (sum & 0xffff)
	}
	return uint16(^sum)
}

// Добавить функцию для получения локального IP
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}
