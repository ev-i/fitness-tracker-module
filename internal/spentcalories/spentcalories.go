package spentcalories

import (
	"errors"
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
	parsedData := strings.Split(data, ",")
	if len(parsedData) != 3 {
		return 0, "", time.Duration(0), errors.New("data parse error")
	}

	steps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), errors.New("steps <= 0")
	}

	duration, err := time.ParseDuration(parsedData[2])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if duration <= 0 {
		return 0, "", time.Duration(0), errors.New("duration <= 0")
	}
	return steps, parsedData[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceM := stepLength * float64(steps)
	distanceKm := distanceM / mInKm
	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0.0
	}
	distance := distance(steps, height)
	durationH := duration.Hours()
	return distance / durationH
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	distanceKm := 0.0
	speedKmh := 0.0
	cal := 0.0
	if data == "" {
		err := errors.New("Empty data")
		log.Println(err)
		return "", err
	}
	if weight < 0 {
		err := errors.New("weight < 0")
		log.Println(err)
		return "", err
	}
	if height <= 0 {
		err := errors.New("height < 0")
		log.Println(err)
		return "", err
	}
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	switch trainingType {
	case "Бег":
		cal, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Ходьба":
		cal, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		err := errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	durationHours := duration.Hours()
	distanceKm = distance(steps, height)
	speedKmh = meanSpeed(steps, height, duration)

	result := fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, trainingType, durationHours, distanceKm, speedKmh, cal)
	// fmt.Println(result)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, errors.New("steps <= 0")
	}
	if weight <= 0 {
		return 0.0, errors.New("weight <= 0")
	}
	if height <= 0 {
		return 0.0, errors.New("height <= 0")
	}
	if duration <= 0 {
		return 0.0, errors.New("duration <= 0")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, errors.New("steps <= 0")
	}
	if weight <= 0 {
		return 0.0, errors.New("weight <= 0")
	}
	if height <= 0 {
		return 0.0, errors.New("height <= 0")
	}
	if duration <= 0 {
		return 0.0, errors.New("duration <= 0")
	}
	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient, nil
}
