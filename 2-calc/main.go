package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Проверяем количество аргументов
	if len(os.Args) < 3 {
		fmt.Println("Использование: go run main.go <OPERATION> <NUMBERS>")
		fmt.Println("OPERATION: AVG (среднее), SUM (сумма), MED (медиана)")
		fmt.Println("NUMBERS: числа через запятую (например: 2,10,9)")
		os.Exit(1)
	}

	operation := strings.ToUpper(os.Args[1])
	numbersStr := os.Args[2]

	// Разбиваем строку на числа
	strNumbers := strings.Split(numbersStr, ",")
	numbers := make([]float64, len(strNumbers))

	// Конвертируем строки в числа
	for i, str := range strNumbers {
		num, err := strconv.ParseFloat(strings.TrimSpace(str), 64)
		if err != nil {
			fmt.Printf("Ошибка: '%s' не является числом\n", str)
			os.Exit(1)
		}
		numbers[i] = num
	}

	// Выполняем операцию
	switch operation {
	case "AVG":
		result := calculateAverage(numbers)
		fmt.Printf("Среднее: %.2f\n", result)
	case "SUM":
		result := calculateSum(numbers)
		fmt.Printf("Сумма: %.2f\n", result)
	case "MED":
		result := calculateMedian(numbers)
		fmt.Printf("Медиана: %.2f\n", result)
	default:
		fmt.Println("Неизвестная операция. Используйте: AVG, SUM или MED")
		os.Exit(1)
	}
}

// calculateAverage вычисляет среднее значение
func calculateAverage(numbers []float64) float64 {
	sum := calculateSum(numbers)
	return sum / float64(len(numbers))
}

// calculateSum вычисляет сумму
func calculateSum(numbers []float64) float64 {
	var sum float64
	for _, num := range numbers {
		sum += num
	}
	return sum
}

// calculateMedian вычисляет медиану
func calculateMedian(numbers []float64) float64 {
	// Создаем копию чтобы не менять оригинальный slice
	sorted := make([]float64, len(numbers))
	copy(sorted, numbers)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 0 {
		// Четное количество - среднее двух центральных
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	// Нечетное количество - центральный элемент
	return sorted[n/2]
}
