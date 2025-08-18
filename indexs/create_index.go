package indexs

import (
	"ElasticSearchGo/global"
	"ElasticSearchGo/models"
	"context"
	"fmt"
)

func CreateIndex() {
	index := "user_index"
	if ExistsIndex(index) {
		// 索引存在，先删除，再创建
		DeleteIndex(index)

	}

	createIndex, err := global.ESClient.CreateIndex("user_index").BodyString(models.UserModel{}.Mapping()).Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(createIndex.Index, "索引创建成功")
}
