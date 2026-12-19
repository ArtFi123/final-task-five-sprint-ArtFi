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
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("неверное число входящих значений")
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка")
	}
	if steps <= 0 {
		return fmt.Errorf("ошибка")
	}
	training := parts[1]
	if training == "" {
		return fmt.Errorf("ошибка")
	}
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("ошибка")
	}
	if duration <= 0 {
		return fmt.Errorf("ошибка")
	}
	t.Steps = steps
	t.TrainingType = training
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	if distance <= 0 {
		return "", fmt.Errorf("ошибка")
	}
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	if meanSpeed <= 0 {
		return "", fmt.Errorf("ошибка")
	}
	training := strings.ToLower(t.TrainingType)
	if training == "" {
		return "", fmt.Errorf("ошибка")
	}

	var ccal float64
	var err error

	switch training {
	case "бег":
		ccal, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("расчёт калорий (бег): %w", err)
		}
	case "ходьба":
		ccal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("расчёт калорий (ходьба): %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	hours := t.Duration.Hours()
	if hours <= 0 {
		return "", fmt.Errorf("ошибка")
	}
	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, hours, distance, meanSpeed, ccal,
	), nil
}
