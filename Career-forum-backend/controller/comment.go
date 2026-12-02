package controller

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"web-app/logic"
	"web-app/models"
	snowflake "web-app/pkg"
)

// GetCommentsDetailHandler 获取某篇帖子的评论列表
// GET /api/v1/comments/:id    这里的 :id 是帖子 id
func GetCommentsDetailHandler(c *gin.Context) {
	//1.获取帖子的 id
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		zap.L().Error("strconv.ParseInt failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}

	//2.查询评论
	data, err := logic.GetCommentsDetail(postID)
	if err != nil {
		zap.L().Error("logic.GetCommentsDetail failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}

	//3.返回数据（没有评论时是空数组 []）
	ResponseSuccess(c, data)
}

// CreateCommentHandler 发表评论（需要登录）
// POST /api/v1/post/:id/comment    请求体 {"content": "..."}
func CreateCommentHandler(c *gin.Context) {
	//1.获取参数和参数校验：请求体里只允许有 content
	p := &models.ParamCreateComment{}
	if err := c.ShouldBindJSON(p); err != nil {
		zap.L().Error("ShouldBindJSON failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	content := strings.TrimSpace(p.Content)
	if content == "" { // 全是空格的评论也不允许
		ResponseError(c, CodeInvalidParam)
		return
	}

	// 评论属于哪篇帖子：来自路径
	postID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		zap.L().Error("strconv.ParseInt failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}

	// 作者是谁：来自登录信息，不能由前端传
	userID, err := GetCurrentUser(c)
	if err != nil {
		zap.L().Error("GetCurrentUser failed", zap.Error(err))
		ResponseError(c, CodeNeedLogin)
		return
	}

	//2.写入数据库
	comment := &models.CommentsDetail{
		CommentId: snowflake.GenID(),
		PostId:    postID,
		AuthorId:  userID,
		Content:   content,
	}
	if err = logic.CreateComment(comment); err != nil {
		if errors.Is(err, sql.ErrNoRows) { // 帖子不存在
			ResponseErrorWithMsg(c, CodeInvalidParam, "帖子不存在")
			return
		}
		zap.L().Error("logic.CreateComment failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}

	//3.返回
	ResponseSuccess(c, nil)
}
