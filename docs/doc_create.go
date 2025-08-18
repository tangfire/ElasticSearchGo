package docs

import (
	"ElasticSearchGo/global"
	"ElasticSearchGo/models"
	"context"
	"fmt"
	"time"
)

func DocCreate() {
	user := models.UserModel{
		Id:        10,
		UserName:  "tangfire",
		NickName:  "我爱hlx",
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	indexResponse, err := global.ESClient.Index().Index(user.Index()).BodyJson(&user).Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%#v\n", indexResponse)
}
