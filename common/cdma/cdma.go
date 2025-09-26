package cdma

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
)

type WalshCode []int

var sharedChannelMutex sync.Mutex

type Station struct {
	ID      string    `json:"id"`
	Message string    `json:"message"`
	Code    WalshCode `json:"code"`
}

type Signal struct {
	Data      []int  `json:"data"`
	StationID string `json:"station_id"`
}

type Result struct {
	StationID      string `json:"station_id"`
	DecodedMessage string `json:"decoded_message"`
	Timestamp      string `json:"timestamp"`
}

func GenerateWalshCodes(size int) []WalshCode {
	if size == 1 {
		return []WalshCode{{1}}
	}

	prevCodes := GenerateWalshCodes(size / 2)
	codes := make([]WalshCode, size)

	for i := 0; i < size/2; i++ {
		codes[i] = append(prevCodes[i], prevCodes[i]...)
		codes[i+size/2] = append(prevCodes[i], negateCode(prevCodes[i])...)
	}

	return codes
}

func negateCode(code WalshCode) WalshCode {
	result := make(WalshCode, len(code))
	for i, val := range code {
		result[i] = -val
	}
	return result
}

func StringToBinary(s string) []int {
	var binary []int
	for _, char := range s {
		for i := 7; i >= 0; i-- {
			bit := (int(char) >> i) & 1
			binary = append(binary, bit)
		}
	}
	return binary
}

func BinaryToString(binary []int) string {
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

func EncodeWithWalsh(data []int, code WalshCode) []int {
	var encoded []int
	for _, bit := range data {
		for _, codeChip := range code {
			dataBit := bit*2 - 1
			encoded = append(encoded, dataBit*codeChip)
		}
	}
	return encoded
}

func DecodeWithWalsh(signal []int, code WalshCode) []int {
	var decoded []int
	chipsPerBit := len(code)

	for i := 0; i < len(signal); i += chipsPerBit {
		if i+chipsPerBit <= len(signal) {
			correlation := 0
			for j := 0; j < chipsPerBit; j++ {
				correlation += signal[i+j] * code[j]
			}
			if correlation > 0 {
				decoded = append(decoded, 1)
			} else {
				decoded = append(decoded, 0)
			}
		}
	}
	return decoded
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func WriteJSONToFile(filename string, data interface{}) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func ReadJSONFromFile(filename string, data interface{}) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	return decoder.Decode(data)
}

func WalshCodeToString(code WalshCode) string {
	if len(code) == 0 {
		return ""
	}

	result := fmt.Sprintf("%d", code[0])
	for i := 1; i < len(code); i++ {
		result += fmt.Sprintf(",%d", code[i])
	}
	return result
}

func ParseWalshCode(walshCodeStr string) (WalshCode, error) {
	parts := strings.Split(walshCodeStr, ",")
	code := make(WalshCode, len(parts))
	for i, part := range parts {
		val, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("ошибка парсинга кода Уолша: %v", err)
		}
		code[i] = val
	}
	return code, nil
}

func NextPowerOfTwo(n int) int {
	if n <= 1 {
		return 1
	}
	return int(math.Pow(2, math.Ceil(math.Log2(float64(n)))))
}

func CalculateWalshCodeSize(numStations int) int {
	return NextPowerOfTwo(numStations)
}

func AddToSharedChannel(newSignal []int, stationID string) error {
	const sharedChannelFile = "shared_channel.json"

	sharedChannelMutex.Lock()
	defer sharedChannelMutex.Unlock()

	var existingChannel Signal
	err := ReadJSONFromFile(sharedChannelFile, &existingChannel)
	if err != nil {
		existingChannel = Signal{
			Data:      make([]int, len(newSignal)),
			StationID: "SHARED_CHANNEL",
		}
	}

	if len(existingChannel.Data) == 0 {
		existingChannel.Data = make([]int, len(newSignal))
	}

	if len(existingChannel.Data) != len(newSignal) {
		return fmt.Errorf("длина сигнала (%d) не совпадает с длиной эфира (%d)", len(newSignal), len(existingChannel.Data))
	}

	for i := 0; i < len(newSignal); i++ {
		existingChannel.Data[i] += newSignal[i]
	}

	err = WriteJSONToFile(sharedChannelFile, existingChannel)
	if err != nil {
		return fmt.Errorf("ошибка записи в общий эфир: %v", err)
	}

	return nil
}
