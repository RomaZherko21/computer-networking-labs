package main

import (
	"fmt"
	"log"
	"syscall"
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
	fmt.Println("Запуск receiver...")

	// Создаем raw socket для приема
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_RAW, 255) // 255 - наш протокол
	if err != nil {
		log.Fatal("Ошибка создания raw socket:", err)
	}
	defer syscall.Close(fd)

	fmt.Println("Raw socket создан, ожидаем пакеты...")
	buffer := make([]byte, 1024)

	for {
		fmt.Println("Ожидаем пакет...")
		n, addr, err := syscall.Recvfrom(fd, buffer, 0)
		if err != nil {
			log.Println("Ошибка приема:", err)
			continue
		}

		fmt.Printf("Получен пакет размером %d байт от %v\n", n, addr)

		if n < 28 { // Минимальный размер IP + наш заголовок
			fmt.Println("Пакет слишком маленький, пропускаем")
			continue
		}

		// Парсим IP заголовок
		ipHeader := (*IPHeader)(unsafe.Pointer(&buffer[0]))
		fmt.Printf("Протокол: %d, Source: %d.%d.%d.%d, Dest: %d.%d.%d.%d\n",
			ipHeader.Protocol,
			ipHeader.SourceIP[0], ipHeader.SourceIP[1], ipHeader.SourceIP[2], ipHeader.SourceIP[3],
			ipHeader.DestIP[0], ipHeader.DestIP[1], ipHeader.DestIP[2], ipHeader.DestIP[3])

		// Парсим наш заголовок
		customHeader := (*CustomHeader)(unsafe.Pointer(&buffer[20]))
		fmt.Printf("Магическое число: 0x%X\n", customHeader.Magic)

		// Проверяем магическое число
		if customHeader.Magic == 0xDEADBEEF {
			data := buffer[28:n]
			fmt.Printf("✅ Получен наш пакет: %s\n", string(data))
			fmt.Printf("Тип: %d, Длина: %d\n", customHeader.Type, customHeader.Length)
		} else {
			fmt.Printf("❌ Не наш пакет (магическое число: 0x%X)\n", customHeader.Magic)
		}
		fmt.Println("---")
	}
}
