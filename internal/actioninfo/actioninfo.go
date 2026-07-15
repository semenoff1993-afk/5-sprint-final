package actioninfo

import (
	"fmt"
	"log"
)

// DataParser интерфейс, который описывают структуры,
// умеющие парсить данные и возвращать информацию о своей активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info принимает слайс строк с данными и структуру, реализующую DataParser.
// Функция перебирает данные, парсит их и выводит результат.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		// Парсинг данных
		err := dp.Parse(data)
		if err != nil {
			log.Printf("ошибка парсинга строки '%s': %v", data, err)
			continue
		}

		// Формирование и вывод информации
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации: %v", err)
			continue
		}

		fmt.Println(info)
	}
}
