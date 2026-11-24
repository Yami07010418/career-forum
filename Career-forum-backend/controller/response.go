package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

/*
定义错误码，并封装响应方法
把以后所有的响应都封装成下面这种形式，会非常美观，如果像之前在函数里面写相应的话
不统一，有的有code 没有data，不好看 比如:
	c.JSON(http.StatusBadRequest, gin.H{
				"message": "注册失败",
			})
	c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "success",
		})

问题:控制层中有大量的代码用来返回响应，将响应包装成一个函数，来简化代码
可以把响应对象制作成一个固定的格式
好处是前端可以清晰地知道，结构体里面的响应数据是什么
比如错误码是10000，代表数据正确，那么前端就把下面的数据data拿出来

	{
		"code":10001,//程序中的错误码
		"msg":XX     // 提示信息
		"data":{}    //数据
	}
*/

type ResponseData struct {
	Code ResCode `json:"code"`
	//Msg字段可能会返回err所以定义一个空接口
	Msg interface{} `json:"msg"`
	//omitempty当你这个字段值为空时，json序列化的时候就不会展示出来，就不会展示null
	Data interface{} `json:"data,omitempty"`
}

func ResponseError(c *gin.Context, code ResCode) {
	responseData := &ResponseData{
		//错误的种类有很多，所以要看传入的code来判断具体的code类型
		Code: code,
		//根据错误码来写错误信息
		Msg:  code.Msg(),
		Data: nil,
	}
	c.JSON(http.StatusOK, responseData)
}

// ResponseErrorWithMsg 自定义一个错误方法
func ResponseErrorWithMsg(c *gin.Context, code ResCode, msg interface{}) {
	responseData := &ResponseData{
		//错误的种类有很多，所以要看传入的code来判断具体的code类型
		Code: code,
		//根据错误码来写错误信息
		Msg:  msg,
		Data: nil,
	}
	c.JSON(http.StatusOK, responseData)
}
func ResponseSuccess(c *gin.Context, data interface{}) {
	responseData := &ResponseData{
		//返回成功的code就一个所以写一个CodeSuccess常量即可
		Code: CodeSuccess,
		//根据错误码来写错误信息
		Msg:  CodeSuccess.Msg(),
		Data: data,
	}
	c.JSON(http.StatusOK, responseData)
}
