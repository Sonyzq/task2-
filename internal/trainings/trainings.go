package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	info := strings.Split(datastring, ",")
	if len(info) != 3 {
		return fmt.Errorf("Неверный формат данных: ожидается 'шаги,активность,продолжительность'")
	}
	steps, err := strconv.Atoi(info[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования количества шагов: %w", err)
	}
	if steps < 1 {
		return fmt.Errorf("Количество шагов должно быть больше 0")
	}
	t.Steps = steps
	t.TrainingType = info[1]
	duration, err := time.ParseDuration(info[2])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования продолжительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("Продолжительность должна быть больше 0")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	aveSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	if t.TrainingType != "Бег" && t.TrainingType != "Ходьба" {
		return "", fmt.Errorf("Неизвестный тип тренировки: %s", t.TrainingType)
	}
	var calories float64
	var err error
	if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	} else {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	}
	if err != nil {
		return "", fmt.Errorf("Ошибка в расчете калорий: %w", err)
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, aveSpeed, calories), nil
}
