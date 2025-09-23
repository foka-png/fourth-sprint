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

var (
	ErrSplit             = errors.New("ошибка разбиения строки")
	ErrConvertaion       = errors.New("ошибка конвертации")
	ErrStepsIncorrect    = errors.New("ошибка некорректное число шагов")
	ErrParsDuration      = errors.New("ошибка парсинга времени")
	ErrDurationIncorrect = errors.New("ошибка некорректная продолжительность")
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, ErrSplit
	}

	//Первая часть
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, ErrConvertaion

	}
	if steps <= 0 {
		return 0, 0, ErrStepsIncorrect
	}

	//Вторая часть
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, ErrParsDuration
	}
	if duration <= 0 {
		return 0, 0, ErrDurationIncorrect
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	distance := (float64(steps) * stepLength) / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	actions := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)
	return actions
}
