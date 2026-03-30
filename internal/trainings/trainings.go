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
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 3 {
		return fmt.Errorf("invalid data package format, length of datastring == %d", len(datastring))
	}
	t.Steps, err = strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("parsing stepsCount %s: %w", dataSplit[0], err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("missing step count %d", t.Steps)

	}
	t.TrainingType = dataSplit[1]
	t.Duration, err = time.ParseDuration(dataSplit[2])
	if err != nil {
		fmt.Errorf("invalid duration format %s: %w", dataSplit[2], err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	return nil

}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceVal := spentenergy.Distance(t.Steps, t.Height)
	meanSpeadVal := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if meanSpeadVal == 0 {
		return "", fmt.Errorf("meanSpeed: %w", spentenergy.ErrNonPositiveValue)
	}
	var spentCalory float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		spentCalory, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid walking spent calory: %w", err)
		}
	case "Бег":
		spentCalory, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("invalid running spent calory: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	actionInfoVal := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distanceVal, meanSpeadVal, spentCalory)

	return actionInfoVal, nil
}
