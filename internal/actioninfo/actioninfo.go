package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(data string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Println("error of Parse")
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("error information")
			continue
		}

		fmt.Println(info)
	}
}
