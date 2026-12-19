package spentenergy

import (
	"fmt"
	"time"
	"log"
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
		return 0, fmt.Errorf("Кол-во шагов должно быть больше нуля\n")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность должна быть больше нуля\n")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Рост должен быть больше нуля\n")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Вес должен быть больше нуля\n")
	}
	durationInMinutes := duration.Minutes()
	meanSpeed := MeanSpeed(steps, height, duration)
	return ((weight * meanSpeed * durationInMinutes) / 60.0) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Кол-во шагов должно быть больше нуля\n")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность должна быть больше нуля\n")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Рост должен быть больше нуля\n")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Вес должен быть больше нуля\n")
	}
	durationInMinutes := duration.Minutes()
	meanSpeed := MeanSpeed(steps, height, duration)
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		log.Println("Кол-во шагов должно быть больше нуля")
		return 0
	}
	if duration <= 0 {
		log.Println("Продолжительность должна быть больше нуля")
		return 0
	}
	if height <= 0 {
		log.Println("Рост должен быть больше нуля")
		return 0
	}
	time := duration.Hours()
	if time <= 0{
		log.Println("Кол-во шагов должно быть больше нуля")
		return 0
	}
	dist := Distance(steps, height)
	averageSpeed := dist / time
	return averageSpeed
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		log.Println("Кол-во шагов должно быть больше нуля")
		return 0
	}
	if height <= 0 {
		log.Println("Рост должен быть больше нуля")
		return 0
	}
	return float64(steps) * (height * stepLengthCoefficient) / float64(mInKm)
}
