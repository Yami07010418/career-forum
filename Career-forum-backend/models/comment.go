package models

import "time"

// CommentsDetail 评论详情，查询评论时返回给前端
// 注意：字段名必须首字母大写，database/sql 和 JSON 都是通过反射读写字段的，碰不到小写开头的私有字段
type CommentsDetail struct {
	CommentId  int64     `json:"comment_id,string" db:"comment_id"` // 对外使用的评论 ID（雪花算法）
	PostId     int64     `json:"post_id,string" db:"post_id"`
	AuthorId   int64     `json:"author_id,string" db:"author_id"`
	AuthorName string    `json:"author_name" db:"author_name"` // 来自 users 表，查询时 JOIN 得到
	Content    string    `json:"content" db:"content"`
	CreateTime time.Time `json:"create_time" db:"create_time"`
}

// ParamCreateComment 创建评论时前端传来的参数
// 只允许前端传 content。评论属于哪篇帖子（路径里的 id）、作者是谁（登录信息）、评论 ID，都由后端决定，
// 不能让前端自己传，否则别人可以冒充他人发评论
type ParamCreateComment struct {
	Content string `json:"content" binding:"required,max=2000"` // 和数据库 varchar(2000) 保持一致
}
