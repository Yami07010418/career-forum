package middlewares

import (
	"github.com/gin-gonic/gin"
	"strings"
	"web-app/controller"
	"web-app/pkg/jwt"
)

//该层的作用是定义jwt中间件,校验前端传过来的token是否存在，如果正确，把该token对应的id存到上下文环境

// CtxUserIDKey 把代码中的定义的字符串，因为要在多个模块使用，定义一个常量，这样别的模块就能找到该id
//const CtxUserIDKey = "userID"不要在这定义下面是解释
/*
	但是不要在这个模块定义该变量，会造成循环引用的问题，A引用B模块，B引用A模块
	比如controller层需要引用middlewares层 userID变量，
	middlewares需要引用controller层封装的Response方法，造成循环引用
	解决方法，选一个一层不去引用另一个层，我们选择userID（因为修改简单）
	主需要把userID常量定义的controller层中，不在我们这个层定义，这样的话
	这个层只需要引用controller层，controller层不需要引用我们
*/

// JWTAuthMiddleware auth关于认证的中间件
// JWTAuthMiddleware 基于JWT的认证中间件
func JWTAuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 客户端携带Token有三种方式 1.放在请求头 2.放在请求体 3.放在URI
		// 这里假设Token放在Header的Authorization中，并使用Bearer开头(第一种方式)
		//Authorization:Bearer XXXXXXX.XXXX.XXX
		// 这里的具体实现方式要依据你的实际业务情况决定
		//判断请求头中是否存在Authorization
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			//请求头里面没有token所以需要先登录
			controller.ResponseError(c, controller.CodeNeedLogin)

			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2003,
			//	"msg":  "请求头中auth为空",
			//})

			c.Abort()
			return
		}
		// 按空格分割(格式的判断)
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			//说明格式有误，无效的token
			controller.ResponseError(c, controller.CodeInvalidToken)

			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2004,
			//	"msg":  "请求头中auth格式有误",
			//})

			c.Abort()
			return
		}
		//认证的解析
		// parts[1]是获取到的tokenString，我们使用之前定义好的解析JWT的函数来解析它
		mc, err := jwt.ParseToken(parts[1])
		if err != nil {
			//说明格式有误，无效的token
			controller.ResponseError(c, controller.CodeInvalidToken)

			//c.JSON(http.StatusOK, gin.H{
			//	"code": 2005,
			//	"msg":  "无效的Token",
			//})

			c.Abort()
			return
		}
		// 将当前请求的username,userid信息保存到请求的上下文c上
		//c.Set("username", mc.Username)
		//c.Set("userID", mc.UserID)
		//key-value存储,我们可以在定义一个函数来获取当前登录用户的id
		c.Set(controller.CtxUserIDKey, mc.UserID)
		c.Next() // 后续的处理函数可以用过c.Get("userID")来获取当前请求的用户信息
	}
}
