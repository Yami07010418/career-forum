package models

// ParamSignup 定义请求的参数结构体,专门用来接收登录的用户数据
/*
RePassword string `json:"rePassword"  binding:"required" eqfield:"password"`
校验的时候 password 一定要等于Repassword
*/

const (
	OrderTime  = "time"
	OrderScore = "score"
)

// ParamSignup 注册参数
type ParamSignup struct {
	Username   string `json:"username" binding:"required,min=2,max=32"`
	Password   string `json:"password"  binding:"required,min=6,max=64,printascii"`
	RePassword string `json:"rePassword"  binding:"required,eqfield=Password"`
}

// ParamLogin 登录请求参数
type ParamLogin struct {
	Username string `json:"username" binding:"required,max=64"`
	Password string `json:"password"  binding:"required,max=72"`
}

// ParamVoteData 投票请求参数
type ParamVoteData struct {
	//UserId int `json:"user_id"`
	//谁发送请求，可以在请求中获取userid
	PostId string `json:"post_id"  binding:"required,numeric,max=20"`
	//赞成票向上，反对票向下
	Direction int8 `json:"direction,string"  binding:"oneof=1 -1 0"`
	//赞成票（1）还是反对票（-1）取消投票点两次赞成就是取消（0）
	//我们需要限制Direction的值只能是1-1 0
	//binding后面绑定的是请求参数的校验规则
	//binding:"required"binding后面有两个校验规则时候这么写
	//binding:"required,oneof=0 1 -1"
	//这两个检验不能写在一起 0值或者布尔值required字段会认为你没有填写数据，填0会显示这是direction是必填字段
}

// ParamPostList 获取帖子列表query string 参数
type ParamPostList struct {
	//后面不用谢json,因为?page=1&size=10&order=time url里面的参数不是json格式数据
	//form是用来处理客户端请求时可能需要从 URL 查询参数或表单中提取数据：
	Page  int64  `json:"page" form:"page"`                    //页码
	Size  int64  `json:"size"  form:"size"`                   //每页数据量
	Order string `json:"order"  form:"order" example:"score"` //排序依据
	//如果不传社区的id就是按照所有的顺序去排序，如果传id就按照社区去查询帖子列表
	CommunityID int64 `json:"community_id" form:"community_id"` //可以为空
}

// ParamCommunityPostList 按照社区获取帖子列表query string 参数
type ParamCommunityPostList struct {
	ParamPostList
	CommunityID int64 `json:"community_id" form:"community_id"`
}
