package controller

import (
	"database/sql"
	"errors"
	"web-app/dao/mysql"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
	"web-app/logic"
	"web-app/models"
)

//跟帖子相关的业务逻辑

const (
	orderTime  = "time"
	orderScore = "score"
)

// CreatePostHandler 创建帖子的处理函数
func CreatePostHandler(c *gin.Context) {
	//1.获取参数及参数的校验
	p := &models.Post{}
	//把请求头中传过来的json数据自动绑定到结构体p中
	/*
		获取参数:ShouldBindJSON
		参数的校验:提交的数据有哪些规则，通过在Post结构体后加一个tag binding来进行参数的校验
		如果加上tag编译器在底层自动进行参数校验
		binding:required代表这一项必须添加
	*/
	err := c.ShouldBindJSON(&p)
	if err != nil {
		//zap.L().Debug("c.ShouldBindJson(p) error", zap.Any("err", err))
		zap.L().Error("create post with invalid param", zap.Error(err))
		//提交的参数有问题
		ResponseError(c, CodeInvalidParam)
		return
	}
	//从上下文环境c中取到当前发请求的用户的userID
	/*
		因为帖子的作者id就是用户的userID
		因为前端传过来的json数据是不包含Author_id的数据，所以我们需要再在当前上下文环境c中
		获取当前发请求的用户的userID
		通过GetCurrentUser方法
	*/
	userID, err := GetCurrentUser(c)
	if err != nil {
		//从token中取不出userid说明没有登录或者token过期，需要重新登录
		ResponseError(c, CodeNeedLogin)
		return
	}
	p.AuthorID = userID
	//2.创建帖子
	err = logic.CreatePost(p)
	if errors.Is(err, mysql.ErrorInvalidID) {
		ResponseErrorWithMsg(c, CodeInvalidParam, "社区不存在")
		return
	}
	if err != nil {
		zap.L().Error("logic.CreatePost failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//3.返回响应
	ResponseSuccess(c, nil)
}

// GetPostDetailHandler 获取帖子详情的处理函数
/*
 点击一个帖子时，会展示帖子的具体信息，并且该帖子的id在路由上，我们就可以从路由中获得帖子的id,
 从数据库中查找出来该帖子,并且我们还希望能获得跟帖子作者相关的信息，user表里面的信息，目前只返回了Post这个
 结构体里面的数据很少，没有跟user有关的数据，所以我们可以自己定义一个专用的结构体，来承载这些数据
 type ApiPostDetail struct {
	AuthorName string `json:"author_name" db:"author_name"`
	//嵌入帖子结构体
	*Post
	//嵌入社区信息
	*Community
   如果模型定义的时候，在models层定义的结构体，满足不了接口返回的数据需求，自己定义一些接口专用的模型
}
*/
func GetPostDetailHandler(c *gin.Context) {
	//1.获取参数(从URL中获取帖子的id)
	/*
		v1.GET("/post/:id", controller.GetPostDetailHandler)
		路由里面写着id c.Param("id")也要写id
		路由里面写什么c.Param里面就写什么
		c.Param取出来的是字符串类型的数据，我们还需要转换成int
	*/
	pidStr := c.Param("id")
	pid, err := strconv.ParseInt(pidStr, 10, 64)
	if err != nil {
		zap.L().Error("get post detail with invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//2.根据id获取帖子的数据(查数据库)
	data, err := logic.GetPostById(pid)
	if errors.Is(err, sql.ErrNoRows) {
		ResponseErrorWithMsg(c, CodeInvalidParam, "帖子不存在")
		return
	}
	if err != nil {
		zap.L().Error("logic.GetPostById failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//3.返回响应
	ResponseSuccess(c, data)
}

// GetPostListHandler 获取帖子列表的处理函数
/*
	获取的是数据库所有的帖子的数据，并且实现分页操作
	难点:
	1.分页操作（偏移量的理解offset）
	2.根据业务需求(不仅要返回post信息，还要返回author_name 和社区相关信息)，所以新建一个结构体ApiPostDetail来包含这些内容

*/
func GetPostListHandler(c *gin.Context) {
	//获取分页参数来进行分页(在request.go定义了一个分页的方法)
	page, size, err := GetPageInfo(c)
	//获取数据
	data, err := logic.GetPostList(page, size)
	if err != nil {
		zap.L().Error("logic.GetPostList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回响应
	ResponseSuccess(c, data)
}

/*
	根据前端传来的参数动态的获取帖子列表
	按照创建时间排序,或者按照分数排序
	1.获取请求的query string 参数
	2.去redis查询id列表
	3.根据id去数据库查询帖子详细信息

	获取PostList时，可以按照时间去排序，也可以按照投票数量做排序
	投票的数量是根据zset里面存储的评分来进行排序（基础值为创建帖子的时间+每投一张票+432分）

	zset是一个有序地集合，可以存储很多的元素,里面的元素包括post:id和对应的分数
	如果是按照发布时间存储的zset,里面的元素
	post:time 对应的创建时间戳
	按照评分存储的zset
	post:score 对应的创建时间戳+投票的分数
*/
/*
	每一个处理请求的函数上（通常在controller层）写注释这样就能在swagger文档显示
	@Tags是分组的名字
	@Accept application/json这个接口接收请求的内容编码类型
	@Produce application/json这个接口返回的响应数据类型
	@Param Authorization header string true "Bearer 用户令牌"
	参数 需要认证才能访问 true代表必须填写"Bearer 用户令牌"是注释
	@Param object query models.ParamPostList false "查询参数"
	get请求中查询的参数，前端传过来的参数 query类型
	@Success 200 {object} _ResponsePostList
	返回响应数据的格式是object
	接口文档可以实时的请求数据在网页上做展示
*/
// GetPostListHandler2 升级版帖子列表接口
// @Summary 升级版帖子列表接口
// @Description 可按社区按时间或分数排序查询帖子列表接口
// @Tags 帖子相关接口
// @Accept application/json
// @Produce application/json
// @Param Authorization header string false "Bearer 用户令牌"
// @Param object query models.ParamPostList false "查询参数"
// @Security ApiKeyAuth
// @Success 200 {object} _ResponsePostList
// @Router /posts2 [get]
func GetPostListHandler2(c *gin.Context) {
	//Get请求参数（query string）:/api/v1/posts2?page=1&size=10&order=time query string  参数
	/*
			?page=1&size=10&order=time是query string参数
			可以用c.Query 来获取 之前的方法:
			//获取分页参数来进行分页(在request.go定义了一个分页的方法)
			page, size, err := GetPageInfo(c)
			现在的方法:
		    gin框架有一个c.ShouldBindQuery可以动态获取请求的参数
			不需要c.Query()手动获取参数
			我们需要往ShouldBindQuery里面传入一个参数,让gin框架帮我们把从请求体中的参数
			传入到该参数中
			请求体是什么参数就用什么来获取参数
			query参数
			就用c.ShouldBindQuery()
			如果请求中携带的是json格式的数据，才能用这个方法获取到这个数据
			c.ShouldBindJSON()
			c.ShouldBind()根据请求的数据类型选择相应的方法去获取数据
	*/
	//获取query参数
	//初始化结构体时，指定初始参数
	p := &models.ParamPostList{
		//可以设置好默认值如果没传值的话默认使用这里面的数值
		//问题:代码中不应该出现硬编码字符串数字，把这个定义成一个常量来代替
		Page: 1,
		Size: 10,
		//统一定义到models层
		Order: models.OrderTime,
	}
	err := c.ShouldBindQuery(p)
	if err != nil {
		zap.L().Error("GetPostListHandler2 with invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//获取数据旧方法，当没有获取某一个社区里面的所有帖子数据时候使用的方法
	//data, err := logic.GetPostList2(p)
	//新方法可以获得所有的帖子数据也可以获得某一个社区里面的所有帖子数据（根据前端传来的社区的id）
	normalizePage(p)
	data, err := logic.GetPostListNew(p)
	if err != nil {
		zap.L().Error("logic.GetPostList2 failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回响应
	ResponseSuccess(c, data)
}

// GetCommunityPostListHandler 根据社区id去查询帖子列表
/*
	查询某一个社区里面的所有帖子
	知识点:
	首先我们需要定义一个跟社区相关的set注意不是zset
	set 是 无序、不重复 的元素集合。
	zset 是 带有分数（score）的有序集合，可以按分数自动排序。
	社区相关的set里面的数据只有post_id没有分数和时间戳
	key是community:2143（2143是社区的id）
	里面的数据是帖子的post_id
	在该社区下面帖子的id是什么
	每一个帖子创建时，会记录到这个帖子是哪一个社区的
	但是无法进行帖子的排序，因为set里面只存储帖子的id所以，我们需要想办法把社区相关的set和之前存储时间戳或者分数的zset进行联系

	如何把zset和set如何联系到一起
	redis中有一个联合存储 利用zinterstore
	把zset和set取交集（id的交集，把id一样的另外开辟一个zset存储进去）然后并且取后面分数的最大值
	set里面分数是零因为没有设置分数，所以自然地就会取后面的带有分数的值
	key:community:2143 (set集合)          key:post:score:(zset集合)
			id:                       id:       score:
	      308569                      546726    16731782371
          313485					  309568    12873919089
          546726                      313485    12376812373

	这样的话新生成的zest就全都是2143这个社区里面的所有帖子并且还能得到该帖子的分数，这样就能进行社区里面所有帖子的排序
	key:post:score:2143(zset集合)
	313485    12376812373
	546726    16731782371

	业务逻辑
	目标:获得某一个社区下面的所有帖子信息,并且可以按照顺序进行排序默认是按照时间顺序排序
	首先我们需要在redis数据库中查找key为bluebell:community:community_id的set中所有帖子ids()可以按照指定的顺序排序然后传入ids列表中
	然后根据id去mysql数据库查询帖子详细信息，并且按照给定的id顺序去返回
	然后提前查询好每篇帖子的投票数据
	然后将帖子的作者及分区信息查询出来并填充到帖子中，最后返回给前端
	我们最后还需要在创建帖子的时候，在redis数据库中创建一个key为bluebell:community:community_id的set
	在这里面存储根据community相关的贴子，相同的id的帖子放到一起.


	补充:可以把GetCommunityPostListHandler和GetPostListHandler2融合
	因为两个方法里面的内容高度一致
	区别就是如果按照社区去查询的话，就需要额外指定社区的结构体来接收数据,可以进行融合
	当请求一个接口时,前端往后端传了社区的id那么就按照查询社区的帖子列表进行查询
	如果没有传，就代表查询所有。
	根据请求的参数不同,执行不同的逻辑
	type ParamCommunityPostList struct {
		ParamPostList
		CommunityID int64 `json:"community_id" form:"community_id"`
	}
	这个可以不用写
	可以把CommunityID添加到ParamPostList中

*/

//旧方法来实现查询某一个社区里面的所有帖子 新方法直接在GetPostListHandler2一起实现
/*
func GetCommunityPostListHandler(c *gin.Context) {
	//获取query参数
	//初始化结构体时，指定初始参数
	p := &models.ParamCommunityPostList{
		//可以设置好默认值如果没传值的话默认使用这里面的数值
		//问题:代码中不应该出现硬编码字符串数字，把这个定义成一个常量来代替
		ParamPostList: models.ParamPostList{
			Page:  1,
			Size:  10,
			Order: models.OrderTime,
		},
	}
	err := c.ShouldBindQuery(p)
	if err != nil {
		zap.L().Error("GetCommunityPostListHandler with invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//获取数据
	data, err := logic.GetCommunityPostList(p)
	if err != nil {
		zap.L().Error("logic.GetCommunityPostList failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回响应
	ResponseSuccess(c, data)
}
*/

func GetHotPostDetailHandler(c *gin.Context) {
	p := &models.ParamPostList{
		//可以设置好默认值如果没传值的话默认使用这里面的数值
		//问题:代码中不应该出现硬编码字符串数字，把这个定义成一个常量来代替
		Page: 1,
		Size: 5,
		//统一定义到models层
		Order: models.OrderTime,
	}
	err := c.ShouldBindQuery(p)
	if err != nil {
		zap.L().Error("GetPostListHandler2 with invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//获取数据旧方法，当没有获取某一个社区里面的所有帖子数据时候使用的方法
	//data, err := logic.GetPostList2(p)
	//新方法可以获得所有的帖子数据也可以获得某一个社区里面的所有帖子数据（根据前端传来的社区的id）
	data, err := logic.GetHotPostListNew(p)
	if err != nil {
		zap.L().Error("logic.GetPostList2 failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回响应
	ResponseSuccess(c, data)
}
func GetRecentlyHotPostDetailHandler(c *gin.Context) {
	p := &models.ParamPostList{
		//可以设置好默认值如果没传值的话默认使用这里面的数值
		//问题:代码中不应该出现硬编码字符串数字，把这个定义成一个常量来代替
		Page: 1,
		Size: 5,
		//统一定义到models层
		Order: models.OrderTime,
	}
	err := c.ShouldBindQuery(p)
	if err != nil {
		zap.L().Error("GetPostListHandler2 with invalid param", zap.Error(err))
		ResponseError(c, CodeInvalidParam)
		return
	}
	//获取数据旧方法，当没有获取某一个社区里面的所有帖子数据时候使用的方法
	//data, err := logic.GetPostList2(p)
	//新方法可以获得所有的帖子数据也可以获得某一个社区里面的所有帖子数据（根据前端传来的社区的id）
	data, err := logic.GetRecentlyHotPostListNew(p)
	if err != nil {
		zap.L().Error("logic.GetPostList2 failed", zap.Error(err))
		ResponseError(c, CodeServerBusy)
		return
	}
	//返回响应
	ResponseSuccess(c, data)
}
