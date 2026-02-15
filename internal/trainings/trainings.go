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
	Steps                 int
	TrainingType          string
	Duration              time.Duration
	personaldata.Personal // встроенная структура
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	// формат данных "3456,Ходьба,3h00m"
	parts := strings.Split(datastring, ",")
	// далее входные данные будут иметь вид ["3456" "Ходьба" "3h00m"]
	//проверяем длину
	if len(parts) != 3 {
		return fmt.Errorf("Длина слайса должна быть равна 3.")
	}
	// шаг 3
	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования")
	}
	if t.Steps <= 0 {
		return fmt.Errorf("Неверное количество шагов")
	}

	//Сохранить значение типа тренировки в соответствующем поле структуры Training.
	t.TrainingType = parts[1]
	if t.TrainingType == "" {
		return fmt.Errorf("неизвестный тип тренировки")
	}

	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("Неверное время")
	}
	if t.Duration <= 0 {
		return fmt.Errorf("Продолжительность должна быть положительной")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	if t.Steps <= 0 {
		return "", fmt.Errorf("Неверно указано количество шагов")
	}
	if t.Height <= 0 {
		return "", fmt.Errorf("Неверно указан рост")
	}
	if t.Weight <= 0 {
		return "", fmt.Errorf("Неверно указан вес")
	}
	if t.Duration <= 0 {
		return "", fmt.Errorf("Неверно указано время")
	}
	distance := spentenergy.Distance(t.Steps, t.Height) // принимает steps и height

	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error
	hours := t.Duration.Hours()

	switch t.TrainingType {
	case "Бег": //(steps int, weight, height float64, duration time.Duration)
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)

	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("ошибка расчета калорий")
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, hours, distance, averageSpeed, calories)

	return result, nil
}
