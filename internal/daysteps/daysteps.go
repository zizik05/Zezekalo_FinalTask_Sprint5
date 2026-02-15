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
	Steps                 int
	Duration              time.Duration
	personaldata.Personal // name,weight,height
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	//Метод парсит строку с данными формата "678,0h50m"
	parts := strings.Split(datastring, ",")
	// далее входные данные будут иметь вид ["3456" "Ходьба" "3h00m"]
	//проверяем длину
	if len(parts) != 2 {
		return fmt.Errorf("Длина слайса должна быть равна 2.")
	}
	// шаг 3
	ds.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("Ошибка преобразования")
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("Неверное количество шагов")
	}

	ds.Duration, err = time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("Неверное время")
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("Продолжительность должна быть положительной")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	//Distance(steps int, height float64) float64
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	//(steps int, weight, height float64, duration time.Duration) (float64, error)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("Неверно указаны данные")
	}
	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", distance)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result, nil

}
