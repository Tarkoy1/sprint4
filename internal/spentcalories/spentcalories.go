package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

func parseTraining(data string) (int, string, time.Duration, error) {
	training := strings.Split(data, ",")

	if len(training) != 3 {
		return 0, "", 0, fmt.Errorf("неверный формат данных")
	}

	stepsStr := strings.TrimSpace(training[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка количества шагов: %v", err)
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	activity := strings.TrimSpace(training[1])

	durationStr := strings.TrimSpace(training[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка продолжительности: %v", err)
	}

	if duration <= 0 {
		return 0, "", 0, fmt.Errorf("продолжительность должна быть положительной")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / float64(mInKm)

	return distanceKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	hours := duration.Hours()

	if hours == 0 {
		return 0
	}

	speed := dist / hours
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	var calories float64
	var caloriesErr error

	switch activity {
	case "Бег":
		calories, caloriesErr = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, caloriesErr = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if caloriesErr != nil {
		log.Println(caloriesErr)
		return "", caloriesErr
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", activity)
	result += fmt.Sprintf("Длительность: %.2f ч.\n", duration.Hours())
	result += fmt.Sprintf("Дистанция: %.2f км.\n", dist)
	result += fmt.Sprintf("Скорость: %.2f км/ч\n", speed)
	result += fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	speed := meanSpeed(steps, height, duration)

	if speed <= 0 {
		return 0, fmt.Errorf("не удалось вычислить среднюю скорость")
	}

	durationInMinutes := duration.Minutes()
	calories := weight * speed * durationInMinutes
	calories = calories / float64(minInH)

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("вес должен быть больше нуля")
	}

	if height <= 0 {
		return 0, fmt.Errorf("рост должен быть больше нуля")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	speed := meanSpeed(steps, height, duration)

	if speed <= 0 {
		return 0, fmt.Errorf("не удалось вычислить среднюю скорость")
	}

	durationInMinutes := duration.Minutes()
	calories := weight * speed * durationInMinutes
	calories = calories / float64(minInH)
	calories = calories * walkingCaloriesCoefficient

	return calories, nil
}
