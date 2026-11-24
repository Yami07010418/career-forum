package controller

import (
	"web-app/models"
	"errors"
	"github.com/gin-gonic/gin"
	"strconv"
)

//该层的作用是获取，jwt中间件中设置到上下文环境中的用户id

// CtxUserIDKey 把代码中的定义的字符串，因为要在多个模块使用，定义一个常量，这样别的模块就能找到该id，该id跟middlewares层有联系
const CtxUserIDKey = "userID"

var ErrorUserNotLogin = errors.New("用户没有登录")

// GetCurrentUser 获取当前登录的用户ID
/*
	因为在auth.go中处理了中间件，该中间件，把已经登录的用户id存入到上下文c上
	这样我们可以在这个函数中，现获得用户的id,然后再通过用户的id获得用户的信息
	这样的话在其他的处理请求函数中通过该方法获得当前登录的用户id
*/
func GetCurrentUser(c *gin.Context) (userID int64, err error) {
	uid, ok := c.Get(CtxUserIDKey)
	if !ok {
		err = ErrorUserNotLogin
		return
	}
	userID, ok = uid.(int64)
	if !ok {
		err = ErrorUserNotLogin
		return
	}
	return
}

func GetPageInfo(c *gin.Context) (int64, int64, error) {
	//获取分页参数来进行分页
	//现接收一下string类型的page和size
	//size表示每次只显示一条数据
	pageStr := c.Query("page")
	sizeStr := c.Query("size")
	var (
		page int64
		size int64
		err  error
	)
	//因为从Query取到的是string类型的数据，所以我们需要把string类型数据转化成int类型
	page, err = strconv.ParseInt(pageStr, 10, 64)
	if err != nil {
		//如果没有取到page显示第1页
		page = 1
	}
	size, err = strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		//默认size十条
		size = 10
	}
	return page, size, err
}

// normalizePage 处理分页参数的边界：页码至少为 1，每页 1 到 50 条，防止负数或超大的请求
func normalizePage(p *models.ParamPostList) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = 10
	}
	if p.Size > 50 {
		p.Size = 50
	}
}
