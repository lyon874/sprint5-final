package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	errorConvToInt  = errors.New("Ошибка преобразования в целое число")
	errorConvtoTime = errors.New("Ошибка преобразования строки во время")
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	stringSlice := strings.Split(datastring, ",")
	if len(stringSlice) != 3 {
		return fmt.Errorf("невалидные данные")
	}
	stepsCount, err := strconv.Atoi(stringSlice[0])
	if err != nil {
		return errorConvToInt
	}
	if stepsCount <= 0 {
		return fmt.Errorf("Некорректный параметр steps")
	}
	timeDuration, err := time.ParseDuration(stringSlice[2])
	if err != nil {
		return errorConvtoTime
	}
	if timeDuration <= 0 {
		return fmt.Errorf("Некорректный параметр time")
	}
	t.Steps = stepsCount
	t.TrainingType = stringSlice[1]
	t.Duration = timeDuration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceWay := spentenergy.Distance(t.Steps, float64(t.Height))
	avgSpeed := spentenergy.MeanSpeed(t.Steps, float64(t.Height), t.Duration)
	switch t.TrainingType {
	case "Бег":
		spentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, float64(t.Height), t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distanceWay, avgSpeed, spentCalories), nil
	case "Ходьба":
		spentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, float64(t.Height), t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distanceWay, avgSpeed, spentCalories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
