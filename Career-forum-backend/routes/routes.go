package routes

import (
	// 千万不要忘了导入把你上一步生成的docs
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	gs "github.com/swaggo/gin-swagger"
	"web-app/controller"
	_ "web-app/docs"
	"web-app/logger"
	"web-app/middlewares"
)

func SetupRouter(mode string) *gin.Engine {

	if mode == gin.ReleaseMode {
		//把模式切换成发布模式后，终端就不会输出其他东西，不会输出debug相关信息,mode在config.yaml文件中
		gin.SetMode(gin.ReleaseMode)
	}

	//r := gin.Default()是默认的中间件，现在不想使用默认的中间件，使用zap日志库自己定义的中间件
	r := gin.New()
	r.Use(logger.GinLogger())
	r.Use(logger.GinRecovery(true))
	//接口文档只在开发模式下开放，上线（release）后不对外暴露
	if mode != gin.ReleaseMode {
		r.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))
	}

	//路由分组
	v1 := r.Group("/api/v1")
	//注册功能
	v1.POST("/sign", controller.SignUpHandler)
	//登录功能
	v1.POST("/login", controller.LoginHandler)
	//JWT token认证功能 写在这个代表注册和登录功能不需要token的只有后面的业务逻辑需要token
	v1.Use(middlewares.JWTAuthMiddleware())
	//公共社区相关接口
	{
		//社区相关
		v1.GET("/community", controller.CommunityHandler)
		//路径参数，根据id来查找
		v1.GET("/community/:id", controller.CommunityDetailHandler)

		//帖子相关
		v1.POST("post", controller.CreatePostHandler)
		v1.GET("/post/:id", controller.GetPostDetailHandler)
		v1.GET("/posts/", controller.GetPostListHandler)
		//根据时间或者分数获取帖子列表
		v1.GET("/posts2", controller.GetPostListHandler2)
		v1.POST("/vote", controller.PostVoteController)
		//v1.GET("/communitys", controller.GetCommunityPostListHandler)
		v1.GET("/hotposts", controller.GetHotPostDetailHandler)
		v1.GET("/recentlyhotposts", controller.GetRecentlyHotPostDetailHandler)
		//删除帖子功能

		//评论相关
		v1.POST("/post/:id/comment", controller.CreateCommentHandler)
		// 从数据库获取评论数据
		v1.GET("/comments/:id", controller.GetCommentsDetailHandler)
		//删除评论功能

		//搜索功能

		//管理员功能 删除帖子之类

	}

	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "success",
		})
	})
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"message": "not found",
		})
	})
	return r
}
