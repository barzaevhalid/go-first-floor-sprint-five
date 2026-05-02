package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"github.com/Yandex-Practicum/tracker/pkg/utils"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {

	trainingParts := strings.Split(datastring, ",")
	if len(trainingParts) != 2 {
		return errors.New("datastring length must be 2")
	}

	steps, err := strconv.Atoi(trainingParts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid steps")
	}

	duration, err := time.ParseDuration(trainingParts[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("invalid duration")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	if err := utils.ValidateRunningParams(ds.Steps, ds.Weight, ds.Height, ds.Duration); err != nil {
		return "", err
	}

	distance := spentenergy.Distance(ds.Steps, ds.Height)
	averageSpeed := spentenergy.MeanSpeed(ds.Steps, ds.Height, ds.Duration)
	spentCalories := ((ds.Weight * averageSpeed * ds.Duration.Minutes()) / 60) * 0.5

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		spentCalories)

	return result, nil
}
