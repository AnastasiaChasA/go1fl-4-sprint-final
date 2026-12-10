package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 2 {
		return 0, time.Duration(0), fmt.Errorf("incorrect data %s", data)
	}
	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, time.Duration(0), fmt.Errorf("incorrect steps %s", dataSplit[0])
	}
	if steps <= 0 {
		return 0, time.Duration(0), fmt.Errorf("incorrect steps %d", steps)
	}
	duration, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return 0, time.Duration(0), fmt.Errorf("incorrect duration %s", dataSplit[1])
	}
	if duration <= time.Duration(0) {
		return 0, time.Duration(0), fmt.Errorf("incorrect duration %v", duration)
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}
	distM := stepLength * float64(steps)
	distKm := distM / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n", steps, distKm, calories)
}
