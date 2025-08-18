package models

type UserModel struct {
	Id        uint   `json:"id"`
	UserName  string `json:"username"`
	NickName  string `json:"nickname"`
	CreatedAt string `json:"created_at"`
}

func (UserModel) Index() string {
	return "user_index"
}

func (UserModel) Mapping() string {
	return `
{
  "mappings": {
    "properties": {
      "nickname": { 
        "type": "text" // 查询的时候是分词匹配
      },
      "username": { 
        "type": "keyword" // 完整匹配
      },
      "id": {
        "type": "integer"
      },
      "created_at":{
        "type": "date",
        "null_value": "null",
        "format": "[yyyy-MM-dd HH:mm:ss]"
      }
    }
  }
}

`
}
