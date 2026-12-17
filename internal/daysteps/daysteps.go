package daysteps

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

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return fmt.Errorf("не верное количество данных")
	}
	stepsCount, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("%v: %w", errorConvToInt, err)
	}
	if stepsCount <= 0 {
		return fmt.Errorf("Некорректный параметр steps")
	}
	t, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return fmt.Errorf("%v: %w", errorConvtoTime, err)
	}
	if t <= 0 {
		return fmt.Errorf("Некорректный параметр time")
	}
	ds.Steps = stepsCount
	ds.Duration = t
	return
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceWay := spentenergy.Distance(ds.Steps, float64(ds.Height))
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, float64(ds.Height), ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distanceWay, spentCalories), nil
}
