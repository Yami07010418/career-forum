package mysql

import (
	"web-app/models"
)

// GetCommentsDetail 获取某篇帖子下的所有评论，最新的在前面
func GetCommentsDetail(postID int64) ([]*models.CommentsDetail, error) {
	// LEFT JOIN：即使作者账号不存在，评论也不会消失；COALESCE：作者不存在时用户名是 NULL，转成空字符串，
	// 否则 Go 的 string 接收 NULL 会报错
	sqlStr := `SELECT c.comment_id, c.post_id, c.author_id,
	                  COALESCE(u.username, '') AS author_name,
	                  c.content, c.create_time
	           FROM comment c
	           LEFT JOIN users u ON u.user_id = c.author_id
	           WHERE c.post_id = ? AND c.status = 1
	           ORDER BY c.create_time DESC
	           LIMIT 200`
	// 用 make 初始化：没有评论时返回空数组 []，而不是 null
	list := make([]*models.CommentsDetail, 0)
	// 查多行要用 Select 接收切片；Get 只能查一行，用在这里会出错
	err := db.Select(&list, sqlStr, postID)
	return list, err
}

// CreateComment 插入一条评论
func CreateComment(comment *models.CommentsDetail) error {
	sqlStr := `insert into comment(comment_id, post_id, author_id, content) values(?,?,?,?)`
	_, err := db.Exec(sqlStr, comment.CommentId, comment.PostId, comment.AuthorId, comment.Content)
	return err
}
