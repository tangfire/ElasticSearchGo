package core

import (
	"ElasticSearchGo/global"
	"fmt"
	"github.com/olivere/elastic/v7"
)

func EsConnect() {
	client, err := elastic.NewClient(elastic.SetURL("http://localhost:9200"),
		elastic.SetSniff(false),
		elastic.SetBasicAuth("", ""),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	global.ESClient = client
}
