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
	newData := strings.Split(datastring, ",")

	if len(newData) != 3 {
		return fmt.Errorf("elements in slice is not equal 3")
	}
	if newData[0] == "" {
		return fmt.Errorf("steps are empty")
	}
	t.Steps, err = strconv.Atoi(newData[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("steps must be more 0")
	}

	t.TrainingType = newData[1]

	t.Duration, err = time.ParseDuration(newData[2])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("time must be more 0")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var err error
	var calories float64

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	if t.TrainingType != "Бег" && t.TrainingType != "Ходьба" {
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if t.TrainingType == "Ходьба" {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Error in WalkingSpentCalories")
		}
	}

	if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("Error in RunningSpentCalories")
		}
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil
}
