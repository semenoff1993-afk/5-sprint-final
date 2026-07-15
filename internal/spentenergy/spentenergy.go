package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories рассчитывает количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 || weight <= 0 || height <= 0 || steps <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH * walkingCaloriesCoefficient, nil
}

// RunningSpentCalories рассчитывает количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration <= 0 || weight <= 0 || height <= 0 || steps <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	speed := MeanSpeed(steps, height, duration)
	// Расчет без дополнительного коэффициента, согласно условиям.
	return (weight * speed * duration.Minutes()) / minInH, nil
}

// MeanSpeed рассчитывает среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Distance рассчитывает пройденную дистанцию в км.
func Distance(steps int, height float64) float64 {
	return (float64(steps) * stepLengthCoefficient * height) / mInKm
}
