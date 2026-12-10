package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 3 {
		return 0, "", time.Duration(0), fmt.Errorf("incorrect data %s", data)
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, "", time.Duration(0), fmt.Errorf("incorrect steps %s", dataSplit[0])
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("incorrect steps %d", steps)
	}
	duration, err := time.ParseDuration(dataSplit[2])
	if err != nil || duration <= time.Duration(0) {
		return 0, "", time.Duration(0), fmt.Errorf("incorrect duration %s", dataSplit[1])
	}
	if duration <= time.Duration(0) {
		return 0, "", time.Duration(0), fmt.Errorf("incorrect duration %v", duration)
	}
	return steps, dataSplit[1], duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := stepLengthCoefficient * height
	return stepLength * float64(steps) / float64(mInKm)

}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= time.Duration(0) {
		return 0
	}
	distance := distance(steps, height)
	return distance / (duration.Hours())
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	var calories float64
	switch activity {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	distKm := distance(steps, height)
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\nСкорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n", activity, duration.Hours(), distKm, meanSpeed, calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("incorrect duration %v", duration)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("incorrect height %.2f", height)
	}
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect steps %d", steps)
	}
	meanSpeed := meanSpeed(steps, height, duration)
	return (weight * meanSpeed * duration.Minutes()) / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if duration <= time.Duration(0) {
		return 0, fmt.Errorf("incorrect duration %v", duration)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("incorrect weight %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("incorrect height %.2f", height)
	}
	if steps <= 0 {
		return 0, fmt.Errorf("incorrect steps %d", steps)
	}
	meanSpeed := meanSpeed(steps, height, duration)
	return (weight * meanSpeed * duration.Minutes()) / float64(minInH) * walkingCaloriesCoefficient, nil
}
