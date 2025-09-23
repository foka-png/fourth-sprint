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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var (
	ErrSplit             = errors.New("ошибка разбиения строки")
	ErrConvertaion       = errors.New("ошибка конвертации")
	ErrStepsIncorrect    = errors.New("ошибка некорректное число шагов")
	ErrParsDuration      = errors.New("ошибка парсинга времени")
	ErrDurationIncorrect = errors.New("ошибка некорректная продолжительность")
	ErrWeightIncorrect   = errors.New("ошибка некорректный вес")
	ErrHeightIncorrect   = errors.New("ошибка некорректный рост")
	ErrUnknownTraining   = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, ErrSplit
	}

	//Первая часть
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, ErrConvertaion
	}
	if steps <= 0 {
		return 0, "", 0, ErrStepsIncorrect
	}

	//Вторая часть
	activityType := parts[1]

	//Третья часть
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, ErrParsDuration
	}
	if duration <= 0 {
		return 0, "", 0, ErrDurationIncorrect
	}
	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient //Длина шага
	distance := (float64(steps) * stepLength) / mInKm
	return distance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch trainingType {
	case "Ходьба":
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, errWalk := WalkingSpentCalories(steps, weight, height, duration)
		if errWalk != nil {
			return "", errWalk
		}
		infoWalk := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingType, duration.Hours(), dist, speed, calories)
		return infoWalk, nil
	case "Бег":
		dist := distance(steps, height)
		speed := meanSpeed(steps, height, duration)
		calories, errRun := RunningSpentCalories(steps, weight, height, duration)
		if errRun != nil {
			return "", errRun
		}
		infoRun := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			trainingType, duration.Hours(), dist, speed, calories)
		return infoRun, nil
	default:
		return "", ErrUnknownTraining
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsIncorrect
	}
	if weight <= 0 {
		return 0, ErrWeightIncorrect
	}
	if height <= 0 {
		return 0, ErrHeightIncorrect
	}
	if duration <= 0 {
		return 0, ErrDurationIncorrect
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH // Число затраченных калорий
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrStepsIncorrect
	}
	if weight <= 0 {
		return 0, ErrWeightIncorrect
	}
	if height <= 0 {
		return 0, ErrHeightIncorrect
	}
	if duration <= 0 {
		return 0, ErrDurationIncorrect
	}
	meanSpeed := meanSpeed(steps, height, duration)
	calories := ((weight * meanSpeed * duration.Minutes()) / minInH) * walkingCaloriesCoefficient // Число затраченных калорий с учетом коэф.
	return calories, nil
}
