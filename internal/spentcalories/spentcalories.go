package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	stringSlice := strings.Split(data, ",")

	if len(stringSlice) != 3 {
		return 0, "", 0, fmt.Errorf("Длина слайса не равна 3")
	}

	steps, err := strconv.Atoi(stringSlice[0])

	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	activityType := stringSlice[1]

	duration, err := time.ParseDuration(stringSlice[2])

	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("Продолжительность прогулки меньше или равно 0")
	}

	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	lenghtStep := height * stepLengthCoefficient

	distanceM := float64(steps) * lenghtStep

	distanceKm := distanceM / float64(mInKm)

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distanceTraining := distance(steps, height)

	durationInHours := float64(duration) / float64(time.Hour)

	averageSpeed := distanceTraining / durationInHours

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	distanceTraining := distance(steps, height)

	averageSpeed := meanSpeed(steps, height, duration)

	caloriesRunning, err := RunningSpentCalories(steps, weight, height, duration)

	durationInHours := float64(duration) / float64(time.Hour)

	if err != nil {
		log.Println(err)
		return "", err
	}

	caloriesWalking, err := WalkingSpentCalories(steps, weight, height, duration)

	if err != nil {
		log.Println(err)
		return "", err
	}

	InfoRunning := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, durationInHours, distanceTraining, averageSpeed, caloriesRunning)
	InfoWalking := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, durationInHours, distanceTraining, averageSpeed, caloriesWalking)

	switch activityType {
	case "Бег":
		return InfoRunning, nil
	case "Ходьба":
		return InfoWalking, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равно 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равно 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность бега меньше или равно 0")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := float64(duration) / float64(time.Minute)

	calories := (weight * averageSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов меньше или равно 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равно 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равно 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность бега меньше или равно 0")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := float64(duration) / float64(time.Minute)

	calories := (weight * averageSpeed * durationInMinutes) / float64(60)

	caloriesWalking := calories * walkingCaloriesCoefficient

	return caloriesWalking, nil
}
