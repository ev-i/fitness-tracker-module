package daysteps

import (
	"errors"
	"fmt"
	"log"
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
	parsedData := strings.Split(data, ",")
	if len(parsedData) != 2 {
		return 0, time.Duration(0), errors.New("data parse error")
	}

	steps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if steps <= 0 {
		return 0, time.Duration(0), errors.New("steps <= 0")
	}

	duration, err := time.ParseDuration(parsedData[1])
	if err != nil {
		return 0, time.Duration(0), err
	}
	if duration <= 0 {
		err := errors.New("duration <= 0")
		log.Println(err)
		return 0, time.Duration(0), err

	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		log.Println(err)
		return ""
	}
	distanceM := float64(steps) * stepLength
	distanceKm := distanceM / mInKm
	cal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}
	result := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, steps, distanceKm, cal)
	// fmt.Println(result)
	return result
}
