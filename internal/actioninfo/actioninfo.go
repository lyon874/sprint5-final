package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	if len(dataset) == 0 {
		fmt.Println("не валидные данные")
		return
	}
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			continue
		}
		resultString, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
		}
		fmt.Println(resultString)
	}
}
