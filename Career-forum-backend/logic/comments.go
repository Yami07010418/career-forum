package logic

import (
	"web-app/dao/mysql"
	"web-app/models"
)

// GetCommentsDetail 获取某篇帖子的评论
func GetCommentsDetail(postID int64) ([]*models.CommentsDetail, error) {
	return mysql.GetCommentsDetail(postID)
}

// CreateComment 创建评论。先确认帖子存在，否则会产生挂在不存在帖子下的垃圾数据。
// 帖子不存在时 GetPostById 返回 sql.ErrNoRows，原样返回，由 controller 判断
func CreateComment(comment *models.CommentsDetail) error {
	if _, err := GetPostById(comment.PostId); err != nil {
		return err
	}
	return mysql.CreateComment(comment)
}
