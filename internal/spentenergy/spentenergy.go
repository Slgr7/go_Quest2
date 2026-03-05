package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps must be more 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weigh must be more 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be more 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("time must be more 0")
	}

	return ((weight * MeanSpeed(steps, height, duration) * float64(duration.Minutes())) / minInH) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("steps must be more 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weigh must be more 0")
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be more 0")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("time must be more 0")
	}

	return (weight * MeanSpeed(steps, height, duration) * float64(duration.Minutes())) / float64(minInH), nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	return (stepLength * float64(steps)) / float64(mInKm)
}
