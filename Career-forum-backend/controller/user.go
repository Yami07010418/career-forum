package controller

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"web-app/dao/mysql"
	"web-app/logic"
	"web-app/models"
)

//注意事项
/*
	一定要在controller这层把具体的err错误在终端或者日志库里打印出来，因为后面逻辑层的err最终都会传到controller层，
	这样我们就会知道具体的error错误是什么,controller层里每一个函数里面只要有err就打印日志，
*/

func SignUpHandler(c *gin.Context) {
	//1.获取参数参数校验
	/*
				c.Query():，用于获取 URL 中 query string（查询字符串）参数
				http://localhost:8080/search?keyword=golang&page=2
				获取keyword
				我们现在用的是前后端分离的项目，获取的是JSON格式数据(先用Postman来模拟获得数据)
				ShouldBindJSON把我们想要的json数据得到并且自动绑定到一个结构体中
				shouldbindjson只适用于请求头中传过来的json数据自动绑定到结构体中
				所以我们还需要有一个结构体变量来接收数据,该结构体可以定义到models包中
			postman中http://127.0.0.1:8080/sign post请求
			{
					"username":"Yami",
					"password":"123",
					"rePassword":"123"
			}注意postman中json的数据格式最后一行没有逗号。

		结构体p的定义也可以这么写
		p:=&models.ParamSignup{}
		这样p就是一个指针变量，指向一个地址
		往这里传入的就可以是一个指针变量的p即可，不需要传入地址p
		c.ShouldBindJSON(p)
	*/
	var p models.ParamSignup
	//值类型 把地址传入才能更改里面的值
	err := c.ShouldBindJSON(&p)
	if err != nil {
		//记录日志
		/*
			记录日志的格式 msg是这条日志的信息后面是错误信息
		*/
		zap.L().Error("SignUp with invalid param", zap.Error(err))
		//判断err是不是validator.ValidationErrors 类型因为只有这类型的错误能够翻译
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			//没有封装响应方法时，如何写的
			/*
				c.JSON(http.StatusBadRequest, gin.H{
					"message": err.Error(),
					})
			*/
			//参数错误
			ResponseError(c, CodeInvalidParam)
			return
		}
		//没有封装响应方法时，如何写的
		/*
			c.JSON(http.StatusOK, gin.H{
				//请求参数有误，直接返回响应
				"status":  http.StatusBadRequest,
				"message": errs.Translate(trans),
			})
		*/
		//错误响应自己传入一个msg信息,显示出来
		ResponseErrorWithMsg(c, CodeInvalidParam, errs.Translate(trans))
		//有错误直接退出函数，不要继续往下执行
		return
	}
	//手动对请求参数进行详细的业务规则校验
	/*
		ShouldBindJSON(&p)只能判断字段类型是否正确，请求数据格式是否是json数据格式的
		不能判断所有的字段都是否填写上去，这些要写到业务规则校验中去
		还有password 和 repassword 是否相等

		这些校验可以通过第三方的库来导入
		validator库:web开发时请求参数进行校验的库，里面封装了很多个方法来实现password 和 repassword 是否相等
		gin框架中对结构体参数做校验的时候，需要在结构体后面加上tag：binding 后面加上参数
		比如 required 代表需要的意思，就是前端传过来的时候一定要有值
	*/

	//老办法实现规则校验
	/*
		if len(p.Username) == 0 || len(p.Password) == 0 || len(p.RePassword) == 0 || p.Password != p.RePassword {
		//	zap.L().Error("SignUp with invalid param", zap.Error(err))
		//	c.JSON(http.StatusOK, gin.H{
		//		"status":  http.StatusBadRequest,
		//		"message": "请求参数错误",
		//	})
		//	return
		//}*/

	//2.业务处理
	err = logic.SignUp(&p)
	if err != nil {
		//有err的地方一定要把err的错误打印出来否则不知道哪里出错
		zap.L().Error("错误", zap.Error(err))
		//没有封装响应方法时，如何写的
		/*
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "注册失败",
			})
		*/
		//可以根据具体的错误类型，返回不同的信息
		if errors.Is(err, logic.ErrorUserExist) {
			ResponseError(c, CodeUserExist)
			return
		}
		//插入数据失败等
		ResponseError(c, CodeServerBusy)
		return
	}
	//3.返回响应
	ResponseSuccess(c, nil)
	/*
		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "success",
		})
	*/
}

func LoginHandler(c *gin.Context) {
	//1.获取请求参数，参数校验
	var p models.ParamLogin
	//值类型 把地址传入才能更改里面的值
	err := c.ShouldBindJSON(&p)
	if err != nil {
		//记录日志
		/*
			记录日志的格式 msg是这条日志的信息后面是错误信息
		*/
		zap.L().Error("SignUp with invalid param", zap.Error(err))
		//判断err是不是validator.ValidationErrors 类型因为只有这类型的错误能够翻译
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			//参数错误
			ResponseError(c, CodeInvalidParam)
			return
		}
		//具体哪些字段错误，要把具体字段的错误传入进去
		ResponseErrorWithMsg(c, CodeInvalidParam, errs.Translate(trans))
		//有错误直接退出函数，不要继续往下执行
		return
	}
	//2.业务逻辑层判断是否相等
	user, err := logic.Login(&p)
	if err != nil {
		zap.L().Error("logic.login failed", zap.Error(err))
		//用户不存在和密码错误返回同一个提示，避免别人试探出哪些用户名已经注册
		if errors.Is(err, mysql.ErrorUserNotExist) || errors.Is(err, mysql.ErrorPassword) {
			ResponseError(c, CodeInvalidPassword)
			return
		}
		//数据库等其他错误
		ResponseError(c, CodeServerBusy)
		return
	}

	//3.返回响应登录成功
	//这个函数第二个参数返回一个token
	/*
		只有在登录成功的情况下生成Token并返回jwt的代码要写在用户登录的逻辑层中，
		并且要把生成的token返回给前端(具体解释看pkg下面的jwt)
		还需要返回用户id用户名字和token
	*/
	//data := &models.User{
	//	UserID:   user.UserID,
	//	Username: user.Username,
	//	Token:    user.Token,
	//}
	//ResponseSuccess(c, data)

	ResponseSuccess(c, gin.H{
		"user_id":   fmt.Sprintf("%d", user.UserID), //前端最大能识别的id值是2的53次方-1后端最大可以传2的63次方-1
		"user_name": user.Username,
		"token":     user.Token,
	})
	//有关json数据相关问题
	/*
		ResponseSuccess(c,data)
		如果我的data的数据这么写
		 gin.H{
			"user_id":   user.UserID, //前端最大能识别的id值是2的53次方-1后端最大可以传2的63次方-1
			"user_name": user.Username,
			"token":     user.Token,
		}
		 Gin 框架中定义的 gin.H，它是用来返回 JSON 数据给前端的。
		这里面怎么写，往前端传输数据就怎么传入

		post业务逻辑下面的ResponseSuccess(c, data)中的data形式是
		data = &models.ApiPostDetail{
			AuthorName: user.Username,
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		这么写的话，我们就需要在结构体后面tag加上json这个标签，这样的话，这个data数据转化成json数据时候，
		里面字段会根据标签的内容来转化成json数据，
		假入AuthorName json标签是author_name,那么json数据就用的是author_name

		这么写的好处是:
		如果我们遇到id失真的时候，我们直接就在id的后面加上string这个json标签
		ID   int64  `json:"id,string"`
		这样的话，在把后端的数据序列化成json的数据时，可以把int64类型的数据转化成string类型
		相反在反序列化时候，把string类型转化成int64类型

		 gin.H{
			"user_id":   user.UserID, //前端最大能识别的id值是2的53次方-1后端最大可以传2的63次方-1
			"user_name": user.Username,
			"token":     user.Token,
		}
		这么写的话需要手动把int64转化成string类型fmt.Sprintf("%d",user.UserID)
		推荐这么写data := &models.User{
			UserID:   user.UserID,
			Username: user.Username,
			Token:    user.Token,
		}
		ResponseSuccess(c, data)
	*/

}
