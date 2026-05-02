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

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) error {

	training := strings.Split(datastring, ",")
	if len(training) != 3 {
		return errors.New("datastring must be len 3")
	}

	steps, err := strconv.Atoi(training[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid steps")
	}

	trainingType := training[1]
	duration, err := time.ParseDuration(training[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("invalid duration")
	}

	t.Steps = steps
	t.TrainingType = trainingType
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, float64(t.Height))
	averageSpeed := spentenergy.MeanSpeed(t.Steps, float64(t.Height), t.Duration)

	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(
			t.Steps,
			float64(t.Weight),
			float64(t.Height),
			t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(
			t.Steps,
			float64(t.Weight),
			float64(t.Height),
			t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")

	}

	if err != nil {
		return "", err
	}

	trainingFormat := "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n"
	return fmt.Sprintf(trainingFormat, t.TrainingType, t.Duration.Hours(), distance, averageSpeed, calories), nil
}
