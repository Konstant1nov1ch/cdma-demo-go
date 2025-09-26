package main

import (
	"fmt"
	"os"
	"time"

	"cdma-demo/common/cdma"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Printf("Использование: %s <station_id> <walsh_code>\n", os.Args[0])
		fmt.Printf("Пример: %s A \"1,1,1,1,1,1,1,1\"\n", os.Args[0])
		os.Exit(1)
	}

	stationID := os.Args[1]
	walshCodeStr := os.Args[2]

	walshCode, err := cdma.ParseWalshCode(walshCodeStr)
	if err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}

	fmt.Printf("=== ПРИЁМНИК %s ===\n", stationID)
	fmt.Printf("Код Уолша для декодирования: %v\n", walshCode)

	fmt.Println("Ожидание общего эфира CDMA...")

	var combinedSignal []int

	for i := 0; i < 10; i++ {
		var sharedChannel cdma.Signal
		err := cdma.ReadJSONFromFile("shared_channel.json", &sharedChannel)
		if err == nil {
			combinedSignal = sharedChannel.Data
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	if len(combinedSignal) == 0 {
		fmt.Println("Не удалось получить сигнал из общего эфира")
		os.Exit(1)
	}

	fmt.Printf("Получен общий эфир CDMA: %d чипов\n", len(combinedSignal))
	fmt.Printf("Объединенный сигнал (первые 20 значений): %v\n", combinedSignal[:cdma.Min(20, len(combinedSignal))])

	decodedBinary := cdma.DecodeWithWalsh(combinedSignal, walshCode)
	decodedMessage := cdma.BinaryToString(decodedBinary)

	fmt.Printf("\n=== РЕЗУЛЬТАТ ДЕКОДИРОВАНИЯ ===\n")
	fmt.Printf("Станция: %s\n", stationID)
	fmt.Printf("Декодированное сообщение: '%s'\n", decodedMessage)

	result := cdma.Result{
		StationID:      stationID,
		DecodedMessage: decodedMessage,
		Timestamp:      time.Now().Format("15:04:05.000"),
	}

	resultFilename := fmt.Sprintf("result_%s.json", stationID)
	err = cdma.WriteJSONToFile(resultFilename, result)
	if err != nil {
		fmt.Printf("Ошибка записи результата: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Результат записан в файл: %s\n", resultFilename)
	fmt.Printf("=== ПРИЁМ ЗАВЕРШЁН ===\n")
}
