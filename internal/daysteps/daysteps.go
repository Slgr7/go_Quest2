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
	newData := strings.Split(datastring, ",")

	if len(newData) != 2 {
		return fmt.Errorf("elements in slice is not equal 2")
	}
	if newData[0] == "" {
		return fmt.Errorf("steps are empty")
	}

	ds.Steps, err = strconv.Atoi(newData[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("steps must be more 0")
	}

	ds.Duration, err = time.ParseDuration(newData[1])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("time must be more 0")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Error in WalkingSpentCalories")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
