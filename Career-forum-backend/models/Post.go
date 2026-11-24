package models

import "time"

// Post 内存对齐:目的让结构体的内存空间占得足够小 String类型的放一起int类型的放一起
type Post struct {
	//后面有binding:"required的数据在前端发来的json数据中一定要有数据，否则会报错
	//db:"post_id要跟数据库里面的字段对应上
	Title   string `json:"title" db:"title" binding:"required,max=128"`     //和数据库字段长度一致
	Content string `json:"content" db:"content" binding:"required,max=8192"`
	//json:"id,string后面又加上一个string代表后端数据往前端传输时候，int类型数据会转化成string 前端数据往后端传输时，string类型转化成int类型
	ID int64 `json:"id,string" db:"post_id"`
	//不需要通过前段请求头的json里面传值，因为是在上下文环境中来获取AuthorID，所以该数据在前端json中不需要强制写入
	AuthorID    int64     `json:"author_id" db:"author_id"`
	CommunityID int64     `json:"community_id" db:"community_id" binding:"required"`
	Status      int       `json:"status" db:"status"`
	CreateTime  time.Time `json:"create_time" db:"create_time"`
}

// ApiPostDetail 帖子详情接口的结构体
type ApiPostDetail struct {
	AuthorName string `json:"author_name" db:"author_name"`
	VoteNum    int64  `json:"vote_num" db:"vote_num"`
	//嵌入帖子结构体
	*Post
	//嵌入社区信息结构体要是CommunityDetail而不是Community因为CommunityDetail里面的信息更全面
	/*
		也就是说，结构体中的 CommunityDetail 字段会变成 JSON 中的 "community_detail" 字段。
		"community_detail": {
				"community_id": 1,
				"community_name": "Go",
				"introduction": "Golang",
				"create_time": "2016-11-01T08:10:10+08:00"
			}
	*/
	*CommunityDetail `json:"community_detail" db:"community_detail"`
}
