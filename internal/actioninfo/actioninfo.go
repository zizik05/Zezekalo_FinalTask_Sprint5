package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	//описание структур из пакетов:
	//Parse(datastring string) (err error)
	//ActionInfo() (string, error)

	Parse(dataString string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, dataString := range dataset {
		//записываем в err, потому что Parse() возвращает ошибку
		err := dp.Parse(dataString)
		if err != nil {
			log.Printf("Ошибка парсинга: %v", err)
			continue //нужен, чтобы код перестал работать при ошибке
		}

		result, err := dp.ActionInfo() //не требует параметров
		if err != nil {
			log.Printf("Ошибка данных: %v", err)
			continue //нужен, чтобы код перестал работать при ошибке
		}
		fmt.Println(result)
	}
}
