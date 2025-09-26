package main

import (
	"fmt"
	"os"

	"cdma-demo/common/cdma"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Printf("Использование: %s <station_id> <message> <walsh_code>\n", os.Args[0])
		fmt.Printf("Пример: %s A GOD \"1,1,1,1,1,1,1,1\"\n", os.Args[0])
		os.Exit(1)
	}

	stationID := os.Args[1]
	message := os.Args[2]
	walshCodeStr := os.Args[3]

	walshCode, err := cdma.ParseWalshCode(walshCodeStr)
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}

	// Создаем станцию
	station := cdma.Station{
		ID:      stationID,
		Message: message,
		Code:    walshCode,
	}

	fmt.Printf("=== ПЕРЕДАТЧИК %s ===\n", station.ID)
	fmt.Printf("Передача сообщения: '%s'\n", station.Message)
	fmt.Printf("Код Уолша: %v\n", station.Code)

	binaryData := cdma.StringToBinary(station.Message)
	fmt.Printf("Двоичные данные: %v\n", binaryData)

	encodedData := cdma.EncodeWithWalsh(binaryData, station.Code)
	fmt.Printf("Закодированный сигнал (первые 20 значений): %v\n", encodedData[:cdma.Min(20, len(encodedData))])

	err = cdma.AddToSharedChannel(encodedData, station.ID)
	if err != nil {
		fmt.Printf("Ошибка передачи в общий эфир: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Сигнал добавлен к общему эфиру CDMA\n")
	fmt.Printf("=== ПЕРЕДАЧА ЗАВЕРШЕНА ===\n")
}
