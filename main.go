package main

import (
	"fmt"
	"sync"
	"time"
)

// WalshCode представляет код Уолша для CDMA
type WalshCode []int

// Station представляет базовую станцию CDMA
type Station struct {
	ID      string
	Message string
	Code    WalshCode
}

// Signal представляет переданный сигнал
type Signal struct {
	Data      []int
	StationID string
}

// CDMASystem представляет всю систему CDMA
type CDMASystem struct {
	Stations []Station
	Channel  chan []int // Общий канал для передачи сигналов
	mu       sync.Mutex
}

// generateWalshCodes генерирует коды Уолша для заданного размера
func generateWalshCodes(size int) []WalshCode {
	if size == 1 {
		return []WalshCode{{1}}
	}

	// Рекурсивное построение матрицы Адамара
	prevCodes := generateWalshCodes(size / 2)
	codes := make([]WalshCode, size)

	for i := 0; i < size/2; i++ {
		// Верхняя половина: [H H]
		codes[i] = append(prevCodes[i], prevCodes[i]...)
		// Нижняя половина: [H -H]
		codes[i+size/2] = append(prevCodes[i], negateCode(prevCodes[i])...)
	}

	return codes
}

// negateCode инвертирует код Уолша
func negateCode(code WalshCode) WalshCode {
	result := make(WalshCode, len(code))
	for i, val := range code {
		result[i] = -val
	}
	return result
}

// stringToBinary преобразует строку в двоичное представление (ASCII)
func stringToBinary(s string) []int {
	var binary []int
	for _, char := range s {
		// Преобразуем символ в 8-битное двоичное представление
		for i := 7; i >= 0; i-- {
			bit := (int(char) >> i) & 1
			binary = append(binary, bit)
		}
	}
	return binary
}

// binaryToString преобразует двоичное представление обратно в строку
func binaryToString(binary []int) string {
	var result string
	for i := 0; i < len(binary); i += 8 {
		if i+7 < len(binary) {
			var charCode int
			for j := 0; j < 8; j++ {
				charCode = charCode*2 + binary[i+j]
			}
			result += string(rune(charCode))
		}
	}
	return result
}

// encodeWithWalsh кодирует данные с помощью кода Уолша
func encodeWithWalsh(data []int, code WalshCode) []int {
	var encoded []int
	for _, bit := range data {
		for _, codeChip := range code {
			// Биполярное кодирование: 0 -> -1, 1 -> 1
			dataBit := bit*2 - 1
			encoded = append(encoded, dataBit*codeChip)
		}
	}
	return encoded
}

// decodeWithWalsh декодирует сигнал с помощью кода Уолша
func decodeWithWalsh(signal []int, code WalshCode) []int {
	var decoded []int
	chipsPerBit := len(code)

	for i := 0; i < len(signal); i += chipsPerBit {
		if i+chipsPerBit <= len(signal) {
			correlation := 0
			for j := 0; j < chipsPerBit; j++ {
				correlation += signal[i+j] * code[j]
			}
			// Решение на основе корреляции
			if correlation > 0 {
				decoded = append(decoded, 1)
			} else {
				decoded = append(decoded, 0)
			}
		}
	}
	return decoded
}

// transmit симулирует передачу данных станцией
func (s *Station) transmit(system *CDMASystem, wg *sync.WaitGroup) {
	defer wg.Done()

	// Конвертируем сообщение в двоичный код
	binaryData := stringToBinary(s.Message)

	// Кодируем с помощью кода Уолша
	encodedData := encodeWithWalsh(binaryData, s.Code)

	fmt.Printf("Станция %s передает сообщение: '%s'\n", s.ID, s.Message)
	fmt.Printf("Двоичные данные: %v\n", binaryData)
	fmt.Printf("Код Уолша станции %s: %v\n", s.ID, s.Code)
	fmt.Printf("Закодированный сигнал: %v\n\n", encodedData[:min(20, len(encodedData))])

	// Отправляем в общий канал
	system.Channel <- encodedData
}

// combineSignals объединяет все сигналы в эфире
func combineSignals(signals [][]int) []int {
	if len(signals) == 0 {
		return nil
	}

	maxLen := 0
	for _, signal := range signals {
		if len(signal) > maxLen {
			maxLen = len(signal)
		}
	}

	combined := make([]int, maxLen)
	for _, signal := range signals {
		for i, val := range signal {
			combined[i] += val
		}
	}

	return combined
}

// receive симулирует прием и декодирование сигналов
func (system *CDMASystem) receive(combinedSignal []int) {
	fmt.Println("=== ПРИЕМ И ДЕКОДИРОВАНИЕ ===")
	fmt.Printf("Объединенный сигнал в эфире (первые 20 значений): %v\n\n", combinedSignal[:min(20, len(combinedSignal))])

	for _, station := range system.Stations {
		// Декодируем сигнал для каждой станции
		decodedBinary := decodeWithWalsh(combinedSignal, station.Code)
		decodedMessage := binaryToString(decodedBinary)

		fmt.Printf("Декодирование для станции %s:\n", station.ID)
		fmt.Printf("  Код Уолша: %v\n", station.Code)
		fmt.Printf("  Декодированное сообщение: '%s'\n", decodedMessage)
		fmt.Printf("  Ожидаемое сообщение: '%s'\n", station.Message)

		if decodedMessage == station.Message {
			fmt.Printf("  ✅ УСПЕШНО ДЕКОДИРОВАНО!\n\n")
		} else {
			fmt.Printf("  ❌ ОШИБКА ДЕКОДИРОВАНИЯ!\n\n")
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Println("=== СИМУЛЯЦИЯ СИСТЕМЫ CDMA ===")

	// Генерируем коды Уолша для 4 станций (размер 8)
	walshCodes := generateWalshCodes(8)

	// Создаем 4 базовые станции
	stations := []Station{
		{ID: "A", Message: "GOD", Code: walshCodes[0]},
		{ID: "B", Message: "CAT", Code: walshCodes[1]},
		{ID: "C", Message: "HAM", Code: walshCodes[2]},
		{ID: "D", Message: "SUN", Code: walshCodes[3]},
	}

	// Создаем систему CDMA
	system := &CDMASystem{
		Stations: stations,
		Channel:  make(chan []int, 4),
	}

	fmt.Println("=== ИНФОРМАЦИЯ О СТАНЦИЯХ ===")
	for _, station := range stations {
		fmt.Printf("Станция %s: сообщение '%s', код Уолша: %v\n",
			station.ID, station.Message, station.Code)
	}
	fmt.Println()

	// Запускаем передатчики параллельно
	fmt.Println("=== ПЕРЕДАЧА ДАННЫХ ===")
	var wg sync.WaitGroup
	var receivedSignals [][]int
	var mu sync.Mutex

	// Горутина для сбора сигналов
	go func() {
		for i := 0; i < len(stations); i++ {
			signal := <-system.Channel
			mu.Lock()
			receivedSignals = append(receivedSignals, signal)
			mu.Unlock()
		}
	}()

	// Запускаем передатчики
	for i := range stations {
		wg.Add(1)
		go stations[i].transmit(system, &wg)
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond) // Даем время для сбора всех сигналов

	// Объединяем все сигналы (симуляция эфира)
	combinedSignal := combineSignals(receivedSignals)

	// Принимаем и декодируем
	system.receive(combinedSignal)

	fmt.Println("=== ДЕМОНСТРАЦИЯ ОРТОГОНАЛЬНОСТИ КОДОВ УОЛША ===")
	for i := 0; i < len(walshCodes) && i < 4; i++ {
		for j := i + 1; j < len(walshCodes) && j < 4; j++ {
			correlation := 0
			for k := 0; k < len(walshCodes[i]); k++ {
				correlation += walshCodes[i][k] * walshCodes[j][k]
			}
			fmt.Printf("Корреляция между кодами %d и %d: %d (должна быть 0)\n", i, j, correlation)
		}
	}
}
