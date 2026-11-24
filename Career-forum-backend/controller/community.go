package controller

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"web-app/logic"
)

//跟社区相关的代码
/*
	用户在访问社区的时候，首先要得到不同社区的分类，用户会根据不同的社区分类，
	进行帖子的发表，所以我们需要先获得所有的社区
	根据社区id来查找到对应的社区的详情
*/

func CommunityHandler(c *gin.Context) {
	//查询到所有的社区的(community_id,community_name)以切片的形式返回
	data, err := logic.GetCommunityList()
	if err != nil {
		//取不出来数据说明数据出错，code就表示为服务器繁忙，具体的数据库是什么错误记录在zap日志里面
		//数据库连接失败，服务器插件出错时候，不希望对外暴露，所以我们只需要说服务器繁忙即可
		zap.L().Error("logic.GetCommunityList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回成功并把数据返回
	ResponseSuccess(c, data)
}

// CommunityDetailHandler 社区分类详情
func CommunityDetailHandler(c *gin.Context) {
	//1.获取社区的id
	//为什么communityID是string类型
	/*
		因为 c.Param("id") 是从 HTTP 路由路径参数中获取的，而所有的 URL 路径参数在 HTTP 请求中本质上都是字符串，
		所以返回值是 string 类型。
	*/
	communityID := c.Param("id") //获取URL参数
	//参数的校验因为得到的是String类型要转化成int类型
	id, err := strconv.ParseInt(communityID, 10, 64)
	if err != nil {
		zap.L().Error("strconv.ParseInt failed", zap.Error(err))
		ResponseError(c, CodeInvalidParam) //请求参数错误，比如传哈哈并不是传数字
		return
	}

	//2.根据id获取社区详情
	data, err := logic.GetCommunityDetail(id)
	if err != nil {
		//取不出来数据说明数据出错，code就表示为服务器繁忙，具体的数据库是什么错误记录在zap日志里面
		//数据库连接失败，服务器插件出错时候，不希望对外暴露，所以我们只需要说服务器繁忙即可
		zap.L().Error("logic.GetCommunityList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回成功并把数据返回
	ResponseSuccess(c, data)
}
