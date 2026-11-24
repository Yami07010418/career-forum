package models

type User struct {
	//tag对应的是数据库里面的db
	UserID   int64  `db:"user_id" json:"user_id,string"`
	Username string `db:"username"  json:"username"`
	//在 Go 中，可以通过结构体字段的 tag（json:"-"）来控制是否输出到 JSON。
	Password string `db:"password" json:"-"`
	Token    string `db:"token" json:"token"`
}
