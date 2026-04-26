package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	info := strings.Split(datastring, ",")
	if len(info) != 2 {
		return fmt.Errorf("Неверный формат данных: ожидается 'шаги,продолжительность'")
	}
	steps, err := strconv.Atoi(info[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования количества шагов: %w", err)
	}
	if steps < 1 {
		return fmt.Errorf("Количество шагов должно быть больше 0")
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(info[1])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования продолжительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("Продолжительность должна быть больше 0")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Ошибка при вычислении калорий: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), err
}
