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
		return 0, fmt.Errorf("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Неверно указан вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Неверно указан рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Неверно указано продолжительность тренировки")
	}

	// рассчитаем среднюю скорость
	averageSpeed := MeanSpeed(steps, height, duration)

	minutes := duration.Minutes()

	spentCalories := (weight * averageSpeed * minutes) / minInH

	walkingCalories := spentCalories * walkingCaloriesCoefficient

	return walkingCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// сделаем проверку входных значений
	if steps <= 0 {
		return 0, fmt.Errorf("Неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Неверно указан вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Неверно указан рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Неверно указано продолжительность тренировки")
	}

	// рассчитаем среднюю скорость
	averageSpeed := MeanSpeed(steps, height, duration)

	minutes := duration.Minutes()

	spentCalories := (weight * averageSpeed * minutes) / minInH
	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	//hours :=
	averageSpeed := Distance(steps, height) / duration.Hours()
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient

	distance := (float64(steps) * stepLength) / float64(mInKm)
	return distance
}
