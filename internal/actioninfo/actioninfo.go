package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, dataString := range dataset {
		err := dp.Parse(dataString)
		if err != nil {
			log.Printf("Ошибка парсинга данных '%s': %v", dataString, err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка получения информации для данных '%s': %v", dataString, err)
			continue
		}
		fmt.Println(info)
	}

}
