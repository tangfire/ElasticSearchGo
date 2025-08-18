package indexs

import (
	"ElasticSearchGo/global"
	"context"
)

func ExistsIndex(index string) bool {
	exists, _ := global.ESClient.IndexExists(index).Do(context.Background())
	return exists
}
