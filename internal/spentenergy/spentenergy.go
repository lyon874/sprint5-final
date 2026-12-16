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
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("Некорректный параметр steps")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Некорректный параметр weight")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Некорректный параметр height")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Некорректный параметр duration")
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	caloriesCount := (weight * avgSpeed * durationInMinutes) / minInH
	return caloriesCount * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("Некорректный параметр steps")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Некорректный параметр weight")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Некорректный параметр height")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Некорректный параметр duration")
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * avgSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	distanceWay := Distance(steps, height)
	return distanceWay / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
