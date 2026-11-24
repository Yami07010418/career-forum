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
		//把模式切换成发布模式后，终端就不会输出其他东西，不会输出debug相关信息
		gin.SetMode(gin.ReleaseMode)
	}
	//gin.SetMode(gin.ReleaseMode)

	//r := gin.Default()是默认的中间件，现在不想使用默认的中间件，使用zap日志库自己定义的中间件
	r := gin.New()
	r.Use(logger.GinLogger())
	r.Use(logger.GinRecovery(true))
	//接口文档只在开发模式下开放，上线（release）后不对外暴露
	if mode != gin.ReleaseMode {
		r.GET("/swagger/*any", gs.WrapHandler(swaggerFiles.Handler))
	}
	//路由分组
	/*
				把所有以 /api/v1 开头的路由分到同一个“路由组”中，这样可以统一管理。
				v1.POST("/sign", controller.SignUpHandler)路径其实是/api/v1/sign
				为什么要统一管理：
				1.模块清晰，便于协作开发
				/api/v1/user/* 管用户
				/api/v1/post管帖子
			    2.统一中间件管理
			    你可以给这个组加中间件，比如：
				v1 := r.Group("/api/v1", middleware.Auth())
				这样所有 v1 路由都自动启用这个中间件，而不需要在每个路由里重复写。
				3.版本控制（Versioning）
				你可能会以后发布 API 的新版本，比如：
				/api/v1/login
				/api/v2/login（功能一样但逻辑优化或格式不同）
				如果你不使用 Group("/api/v1")，你就得每次都手动写：
				r.POST("/api/v1/login", ...)
				r.POST("/api/v1/signup", ...)
		        这样路径重复、又不直观，一旦你改版本（比如从 v1 改到 v2），就要改很多地方。
	*/
	//中间件的解释
	/*
		什么是中间件:
		// 中间件
		// Gin框架允许开发者在处理请求的过程中，加入用户自己的钩子（Hook）函数。这个钩子函数就叫中间件
		// 框架的设计者不知道以后的使用者需要用到哪些函数，预留一些机制让我们很方便的去添加一些我们想要请求执行的一些函数
		// 中间件适合处理一些公共的业务逻辑，比如登录认证、权限校验、数据分页、记录日志、耗时统计等。
		// 比如所有访问我网站的请求都要做什么事情的时候，比如都需要登录
		// 例子：一个网站有不同的业务逻辑/home/shop/index/video这么多逻辑，有一天我们需要告诉用户必须要登录才能
		// 访问这些业务逻辑,不登录不让你访问，这时候我们需要再每个业务逻辑里面要写登录的代码，
		// 这个场景下我们就非常适合中间件，中间件的意思就是在浏览器和这些业务逻辑的中间加上一些函数
		// 比如先执行登录函数只有登录之后才能访问该逻辑，然后再执行认证函数只有会员才能访问特殊的功能，可以加很多的中间件

		具体为什么使用jwt中间件:
		解释在pkg包下面的jwt.go中

		如果有一个业务的需求是，只有登录的用户才能访问后面的方法，所以需要一个认证中间件，来判断是否登录
		登录才能访问的业务逻辑在编写时，需要在前面加上一个认证中间件,
		把认证的操作全部封装到这个中间件中,
		中间件的作用是，1.先判断请求头中是否带Authorization这个认证的Token，如果没有就跳出函数不执行
		2.判断该token的格式是否有问题
		3.认证的解析
		4.如果能执行完到这个中间件的最后一行代码c.next()就证明这个Token是合法的,
		并且还能执行中间件后面的函数，说明，这是一个登录的用户，因为有前端传过来的Token
		所以在这个地方加一个中间件，代表只有登录以后的用户才能进行后续的访问
	*/
	v1 := r.Group("/api/v1")
	//注册功能
	v1.POST("/sign", controller.SignUpHandler)
	//登录功能
	v1.POST("/login", controller.LoginHandler)
	//写在这个代表注册和登录功能不需要token的只有后面的业务逻辑需要token
	v1.Use(middlewares.JWTAuthMiddleware())
	//公共社区相关接口
	{

		v1.GET("/community", controller.CommunityHandler)
		//路径参数，根据id来查找
		v1.GET("/community/:id", controller.CommunityDetailHandler)
		v1.POST("post", controller.CreatePostHandler)
		v1.GET("/post/:id", controller.GetPostDetailHandler)
		v1.GET("/posts/", controller.GetPostListHandler)
		//根据时间或者分数获取帖子列表
		v1.GET("/posts2", controller.GetPostListHandler2)
		v1.POST("/vote", controller.PostVoteController)
		//v1.GET("/communitys", controller.GetCommunityPostListHandler)
		v1.GET("/hotposts", controller.GetHotPostDetailHandler)
		v1.GET("/recentlyhotposts", controller.GetRecentlyHotPostDetailHandler)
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
