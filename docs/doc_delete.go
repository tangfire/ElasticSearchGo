package docs

import (
	"ElasticSearchGo/global"
	"ElasticSearchGo/models"
	"context"
	"fmt"
)

func DocDelete() {
	deleteResponse, err := global.ESClient.Delete().Index(models.UserModel{}.Index()).Id("VNuMvZgByQJFHpmIAYr_").Refresh("true").Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(deleteResponse)
}
