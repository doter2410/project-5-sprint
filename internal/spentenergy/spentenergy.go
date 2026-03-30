package spentenergy

import (
	"errors"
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

var (
	// обязаны быть строго > 0
	ErrNonPositiveValue = errors.New("value must be greater than zero")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("steps %d: %w", steps, ErrNonPositiveValue)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration: %w", ErrNonPositiveValue)
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("invalid params weight %.1f or height %.1f: %w", weight, height, ErrNonPositiveValue)
	}
	meanSpeedVal := MeanSpeed(steps, height, duration)
	calories := (weight * meanSpeedVal * duration.Minutes()) / float64(minInH)
	calories = calories * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("steps %d: %w", steps, ErrNonPositiveValue)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration: %w", ErrNonPositiveValue)
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("invalid params weight %.1f or height %.1f: %w", weight, height, ErrNonPositiveValue)
	}

	meanSpeedVal := MeanSpeed(steps, height, duration)
	calories := (weight * meanSpeedVal * duration.Minutes()) / float64(minInH)
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}

	if duration <= 0 {
		return 0
	}

	distanceVal := Distance(steps, height)
	meanSpeedVal := distanceVal / float64(duration.Hours())
	return meanSpeedVal
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	lenStep := height * stepLengthCoefficient
	totalSteps := float64(steps) * lenStep
	distanceVal := totalSteps / float64(mInKm)
	return distanceVal
}
