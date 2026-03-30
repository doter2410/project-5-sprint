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
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	dataSplit := strings.Split(datastring, ",")
	if len(dataSplit) != 2 {
		return fmt.Errorf("missing step count or duration")
	}
	ds.Steps, err = strconv.Atoi(dataSplit[0])
	if err != nil {
		return fmt.Errorf("parsing count steps %s: %w", dataSplit[0], err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("missing step count %d", ds.Steps)
	}
	ds.Duration, err = time.ParseDuration(dataSplit[1])
	if err != nil {
		return fmt.Errorf("invalid duration format")
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distanceVal := spentenergy.Distance(ds.Steps, ds.Height)
	spentCalory, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("day step calory: %w", err)
	}
	actionDayInfo := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distanceVal, spentCalory)
	return actionDayInfo, nil
}
