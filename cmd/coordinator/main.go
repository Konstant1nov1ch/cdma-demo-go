package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"

	"cdma-demo/common/cdma"
)

func main() {
	fmt.Println("=== СИМУЛЯЦИЯ СИСТЕМЫ CDMA ===")

	cleanupFiles()

	fmt.Println("Инициализация общего эфира CDMA...")

	stations := []cdma.Station{
		{ID: "A", Message: "GOD"},
		{ID: "B", Message: "CAT"},
		{ID: "C", Message: "HAM"},
		{ID: "D", Message: "SUN"},
	}

	// Автоматически вычисляем размер кодов Уолша для заданного количества станций
	numStations := len(stations)
	walshCodeSize := cdma.CalculateWalshCodeSize(numStations)
	walshCodes := cdma.GenerateWalshCodes(walshCodeSize)

	fmt.Printf("Количество станций: %d\n", numStations)

	for i := range stations {
		stations[i].Code = walshCodes[i]
	}

	fmt.Println("\n=== ИНФОРМАЦИЯ О СТАНЦИЯХ ===")
	for _, station := range stations {
		fmt.Printf("Станция %s: сообщение '%s', код Уолша: %v\n",
			station.ID, station.Message, station.Code)
	}

	fmt.Println("\n=== КОМПИЛЯЦИЯ ПРОГРАММ ===")
	if err := compilePrograms(); err != nil {
		fmt.Printf("Ошибка компиляции: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n=== ЗАПУСК ПЕРЕДАТЧИКОВ ===")
	fmt.Println("(Последовательно для корректной эмуляции общего эфира)")

	for _, station := range stations {
		fmt.Printf("Запуск передатчика %s...\n", station.ID)
		err := runTransmitter(station)
		if err != nil {
			fmt.Printf("Ошибка запуска передатчика %s: %v\n", station.ID, err)
			os.Exit(1)
		}
	}
	fmt.Println("Все передатчики завершили работу")
	fmt.Println("Общий эфир CDMA создан передатчиками: shared_channel.json")

	fmt.Println("\n=== ЗАПУСК ПРИЁМНИКОВ ===")

	var wg sync.WaitGroup
	for _, station := range stations {
		wg.Add(1)
		go func(s cdma.Station) {
			defer wg.Done()
			err := runReceiver(s)
			if err != nil {
				fmt.Printf("Ошибка запуска приёмника %s: %v\n", s.ID, err)
			}
		}(station)
	}

	wg.Wait()
	fmt.Println("Все приёмники завершили работу")

	fmt.Println("\n=== РЕЗУЛЬТАТЫ ДЕКОДИРОВАНИЯ ===")
	showResults(stations)

	fmt.Println("\n=== ДЕМОНСТРАЦИЯ ОРТОГОНАЛЬНОСТИ КОДОВ УОЛША ===")
	showOrthogonality(walshCodes)

	cleanupFiles()
	fmt.Println("\n=== ДЕМОНСТРАЦИЯ ЗАВЕРШЕНА ===")
}

func cleanupFiles() {
	files := []string{
		"result_A.json", "result_B.json", "result_C.json", "result_D.json",
		// shared_channel.json сохраняется для изучения общего эфира CDMA
	}

	for _, file := range files {
		os.Remove(file)
	}
}

func compilePrograms() error {
	programs := []string{"transmitter", "receiver"}

	for _, program := range programs {
		fmt.Printf("Компилируя %s...\n", program)
		cmd := exec.Command("go", "build", "-o", program, "./cmd/"+program)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Ошибка компиляции %s: %s\n", program, string(output))
			return err
		}
	}

	fmt.Println("Компиляция завершена успешно")
	return nil
}

func runTransmitter(station cdma.Station) error {
	codeStr := cdma.WalshCodeToString(station.Code)

	fmt.Printf("Запуск передатчика %s...\n", station.ID)
	cmd := exec.Command("./transmitter", station.ID, station.Message, codeStr)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Ошибка передатчика %s: %s\n", station.ID, string(output))
		return err
	}

	fmt.Printf("Передатчик %s: %s\n", station.ID, strings.TrimSpace(string(output)))
	return nil
}

func runReceiver(station cdma.Station) error {
	codeStr := cdma.WalshCodeToString(station.Code)

	fmt.Printf("Запуск приёмника %s...\n", station.ID)
	cmd := exec.Command("./receiver", station.ID, codeStr)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Ошибка приёмника %s: %s\n", station.ID, string(output))
		return err
	}

	fmt.Printf("Приёмник %s: %s\n", station.ID, strings.TrimSpace(string(output)))
	return nil
}

func showResults(stations []cdma.Station) {
	for _, station := range stations {
		filename := fmt.Sprintf("result_%s.json", station.ID)

		var result cdma.Result
		err := cdma.ReadJSONFromFile(filename, &result)
		if err != nil {
			fmt.Printf("Станция %s: ошибка чтения результата - %v\n", station.ID, err)
			continue
		}

		fmt.Printf("Станция %s:\n", station.ID)
		fmt.Printf("  Ожидаемое сообщение: '%s'\n", station.Message)
		fmt.Printf("  Декодированное сообщение: '%s'\n", result.DecodedMessage)
		fmt.Printf("  Время декодирования: %s\n", result.Timestamp)

	}
}

func showOrthogonality(walshCodes []cdma.WalshCode) {
	numCodes := len(walshCodes)
	codeLength := len(walshCodes[0])

	fmt.Printf("Проверяем ортогональность %d кодов длиной %d:\n\n", numCodes, codeLength)

	fmt.Println("Используемые коды Уолша:")
	for i := 0; i < numCodes; i++ {
		fmt.Printf("  Код %d: %v\n", i, walshCodes[i])
	}
	fmt.Println()

	fmt.Println("АВТОКОРРЕЛЯЦИЯ (код с самим собой):")
	for i := 0; i < numCodes; i++ {
		correlation := 0
		for k := 0; k < codeLength; k++ {
			correlation += walshCodes[i][k] * walshCodes[i][k]
		}
		fmt.Printf("  Код %d ⋅ Код %d = %d (должно быть %d)\n", i, i, correlation, codeLength)
	}
	fmt.Println()

	fmt.Println("ВЗАИМНАЯ КОРРЕЛЯЦИЯ (ортогональность):")
	for i := 0; i < numCodes; i++ {
		for j := 0; j < numCodes; j++ {
			if i != j {
				correlation := 0
				for k := 0; k < codeLength; k++ {
					correlation += walshCodes[i][k] * walshCodes[j][k]
				}
				fmt.Printf("  Код %d ⋅ Код %d = %d (должно быть 0)\n", i, j, correlation)
			}
		}
	}
	fmt.Println()
}
