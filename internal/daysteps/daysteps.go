package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	stringSlice := strings.Split(data, ",")

	if len(stringSlice) != 2 {
		return 0, 0, fmt.Errorf("Длина слайса не равна 2")
	}

	steps, err := strconv.Atoi(stringSlice[0])

	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	duration, err := time.ParseDuration(stringSlice[1])

	if err != nil {
		return 0, 0, err
	}

	if duration <= 0 {
		return 0, 0, fmt.Errorf("Продолжительность прогулки меньше или равно 0")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)

	if err != nil {
		fmt.Println("Произошла ошибка:", err)
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distanceM := float64(steps) * stepLength

	distanceKm := distanceM / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	if err != nil {
		fmt.Println("Произошла ошибка:", err)
		log.Println(err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calories)

	return result
}
