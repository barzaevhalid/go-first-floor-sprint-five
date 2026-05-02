package spentenergy

import (
	"log"
	"time"

	"github.com/Yandex-Practicum/tracker/pkg/utils"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if err := utils.ValidateRunningParams(steps, weight, height, duration); err != nil {
		return 0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * averageSpeed * duration.Minutes()) / minInH
	spentCalories := calories * walkingCaloriesCoefficient

	return spentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if err := utils.ValidateRunningParams(steps, weight, height, duration); err != nil {
		return 0, err
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * averageSpeed * durationInMinutes) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	averageSpeed := distance / duration.Hours()

	return averageSpeed

}

func Distance(steps int, height float64) float64 {

	if steps <= 0 {
		log.Println("steps must be positive")
		return 0
	}
	if height <= 0 {
		log.Println("height must be positive")
		return 0
	}
	stepLength := height * stepLengthCoefficient
	totalDistance := (float64(steps) * stepLength) / mInKm

	return totalDistance
}
