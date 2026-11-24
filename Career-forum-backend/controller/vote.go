package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
	"web-app/logic"
	"web-app/models"
)

//投票

func PostVoteController(c *gin.Context) {
	//参数校验
	p := &models.ParamVoteData{}
	if err := c.ShouldBindJSON(p); err != nil {
		//类型断言
		/*
					因为传过来的值，没有触发到ValidationErrors，就报错了
					因为出现的错误有很多，可能会出现数据库连接失败的错误,所以先判断是不是ValidationErrors
					如果是其他错误，就先ValidationErrors把其他错误的值返回，如果是ValidationErrors就可以先翻译成中文再返回
					因为ValidationErrors在我的程序里可以做到把错误信息翻译成中文返回，所以要区分不同类型的错误
					postman调试
							{
						    "post_id":"665218971502383104",
						    "direction":"3"
						}
				结果：发现是ValidationErrors错误就可以把错误翻译成中文
					{
						"code": 1001,
						"msg": {
							"ParamVoteData.direction": "direction必须是[0 1 -1]中的一个"
						},
						"data": null
					}
			如果此时data为null,不想展示data这个字段可以在结构体中的data字段添加tag:omitempty
		*/
		errs, ok := err.(validator.ValidationErrors)
		if !ok {
			//代表不是ValidationErrors而是其他的错误
			ResponseError(c, CodeInvalidParam)
			return
		}
		errData := errs.Translate(trans)
		ResponseErrorWithMsg(c, CodeInvalidParam, errData)
		return
	}
	//还需要当前的userid,我们需要知道谁投票
	userID, err := GetCurrentUser(c)
	if err != nil {
		ResponseError(c, CodeNeedLogin)
		return
	}
	//具体投票的业务逻辑
	if err = logic.VoteForPost(userID, p); err != nil {
		zap.L().Error("logic.VoteForPost failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	ResponseSuccess(c, nil)
}
