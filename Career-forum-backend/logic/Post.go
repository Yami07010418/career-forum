package logic

import (
	"go.uber.org/zap"
	"sort"
	"strconv"
	"web-app/dao/mysql"
	"web-app/dao/redis"
	"web-app/models"
	snowflake "web-app/pkg"
)

func CreatePost(p *models.Post) (err error) {
	//1.生成post_id
	/*
		具体的解释在models create_table.sql中
		主要是为了不让别人在你的网站注册一个用户，拿到用户id就知道你这个网站里面有多少个用户，post_id用雪花算法生成一个随机的id
	*/
	//先确认社区存在，否则这篇帖子会让首页列表查询出错
	if _, err = mysql.GetCommunityDetailByID(p.CommunityID); err != nil {
		return err
	}
	p.ID = snowflake.GenID()
	//2.保存到数据库
	err = mysql.CreatePost(p)
	if err != nil {
		return err
	}
	//创建帖子的同时，在redis数据库中也要创建帖子，因为要在redis数据库中存储帖子的创建时间
	err = redis.CreatePost(p.ID, p.CommunityID)
	//3.返回数据
	return err
}

func GetPostById(pid int64) (data *models.ApiPostDetail, err error) {
	//查询并组合我们接口想用的数据(把查到的Post数据，和作者数据拼接放到一起)
	post := &models.Post{}
	post, err = mysql.GetPostById(pid)
	if err != nil {
		//自己想记录什么就可以记录什么，可以记录pid
		zap.L().Error("mysql.GetPostById failed",
			zap.Int64("pid", pid),
			zap.Error(err))
		return
	}
	//根据作者id查询作者信息
	user := &models.User{}
	user, err = mysql.GetUserById(post.AuthorID)
	if err != nil {
		zap.L().Error("mysql.GetUserById failed", zap.Error(err))
		return
	}
	//根据社区id查询社区详情信息
	community := &models.CommunityDetail{}
	community, err = mysql.GetCommunityDetailByID(post.CommunityID)
	if err != nil {
		zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
		return
	}
	//根据帖子的id来查询帖子的点赞数据
	voteData, err := redis.GetPostVoteData([]string{strconv.FormatInt(pid, 10)})
	if err != nil {
		zap.L().Error("redis.GetPostVoteData failed", zap.Error(err))
		voteData = []int64{0} // 取不到就当作 0，不影响帖子显示
		err = nil
		//return不要写Redis 一出问题，帖子详情就会返回空数据，整个页面变成空白。平时 Redis 正常，测试时是看不出来的。
	}
	//数据的拼接
	data = &models.ApiPostDetail{
		AuthorName: user.Username,
		VoteNum:    voteData[0],
		Post:       post,
		//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
		CommunityDetail: community,
	}

	return
}

// GetPostList 获取帖子列表
func GetPostList(page, size int64) (data []*models.ApiPostDetail, err error) {
	//把从数据库查到的多条数据传入posts
	//为什么可以不使用posts := []*models.Post{}
	/*

			首先因为我们这个函数的返回值已经定义err error所以 不能posts, err := mysql.GetPostList()像这样直接声明posts和err
			这样的话就重新声明了一个err会覆盖掉上面的返回值的err
			所以我们需要先去定义声明一下post，才能在后面直接使用post
		    var posts []*models.Post
			posts := []*models.Post{}
			有两种方法来进行post声明
			方法1var posts []*models.Post只是单纯地声明
			方法2posts := []*models.Post{}，声明的同时进行初始化
			只有在数据操作时比如data = &models.Post{}
			err = db.Get(data, sqlStr, pid)需要进行初始化操作
			只有当你把 data（一个结构体指针）作为“传入参数”传给像 db.Get(data, ...)
			这样的函数，并希望函数写入/填充它的内容时，才需要提前初始化。
			其他情况下可以只声明即可,比如在logic层不需要在posts中写入填充内容，posts只是用来得到从数据层
			传来的已经填充完数据的post类型的切片
			注意：
			posts := &[]*models.Post{}
			注意不能这么写，GetPostList()传过来的是切片，这么写代表posts是一个切片指针类型
			你尝试将一个 []*models.Post 类型的值，赋给一个 *[]*models.Post（切片指针类型）变量，这是不允许的。
	*/
	//为什么这个post不需要初始化呢
	/*
		因为 mysql.GetPostList(page, size) 函数内部会返回一个已经初始化好的 []*models.Post 切片，
		所以你不需要提前初始化 posts，直接用它接收即可。
		mysql.GetPostList() 返回的就是一个 已经构造好的 []*models.Post 切片；
		所以，之前的 posts 是空的没关系，你后面立刻就覆盖了它的值。
	*/
	var posts []*models.Post
	//posts := []*models.Post{}
	posts, err = mysql.GetPostList(page, size)
	if err != nil {
		zap.L().Error("mysql.GetPostList failed")
	}
	//对data要初始化
	/*
		因为要把每一个帖子对应的所有数据()，要追加到data这个切片中去，要先初始化（分配一个呢存空间）切片才能使用，
		切片的容量是根据数据库有多少个帖子数量决定
		data是一个切片，放着多条帖子的详细数据（包括用户id 和帖子所有信息和社区信息）
		如果后续要对这个切片进行，数据的填充操作时一定要先初始化，否则无法填充数据，只是声明的话切片没有分配内存空间无法写数据
		因为这个data []*models.ApiPostDetail只是声明一直没有开辟一个内存空间。
	*/
	data = make([]*models.ApiPostDetail, 0, len(posts))

	//要对每一个帖子查找作者信息，社区信息，查多个帖子要for循环
	for _, post := range posts {
		//根据作者id查询作者信息
		//user := &models.User{}前面讲为什么可以不这么写
		var user *models.User
		user, err = mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById failed", zap.Error(err))
			return
		}
		//根据社区id查询社区详情信息
		var community *models.CommunityDetail
		//community := &models.CommunityDetail{}
		community, err = mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
			return
		}
		postDetails := &models.ApiPostDetail{
			AuthorName: user.Username,
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		data = append(data, postDetails)
	}

	return
}

// GetPostList2 业务逻辑
/*
	业务逻辑之获得赞成的票数
	在点击投票时，不能重复投票，原来投赞成票，再点击赞成票就变成取消
	我们需要统计一下投赞成票的有多少个，每一个帖子，在请求帖子列表数据时，
	计算一下当前帖子有多少个赞成反对票
	可以把当前帖子的票数这个选项添加到帖子信息中一块传给前端
	如何得到帖子的票数
	我们可以利用redis中存储的zset数据集，该数据集里面记录着这些信息
	该数据集里面的key是post:voted:post_id
	里面存储的数据是哪些用户投了什么票
	user_id 1
	user_id -1
	数一下这个有序集合里面，赞成票为1的用户有多少个
	首先我们需要查找到帖子的票数
	1.我们可以在for-range循环中每一次拿到一个帖子id就去查找帖子的票数
	2.我们还可以先去得到帖字的票数（放到一个切片中按照ids的顺序），然后再把帖子的票数添加到帖子信息中
	redis可以看到每一个帖子的投票状态
	zrange bluebell:post:voted:666306532232663040 0 2 withscores
	结果
	1) "662658626371981312" userid
	2) "1"
	注意有的zset的key是这样的: bluebellpost:voted666294577413492736因为刚开始写错了忘记在后面加上:所以创建了一个错误的key
	bluebellpost:voted666294577413492736
	bluebellpost:voted:666294577413492736
	他们俩个是不一样的zset 形式不一样，所以里面存的值也不一样

*/
func GetPostList2(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	//2.去redis查询id列表,根据传的参数不同，查询不同的key比如按照时间的zset
	ids, err := redis.GetPostIDsByOrder(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsByOrder", zap.Error(err))
		return
	}
	//可能没有查询到id列表
	if len(ids) == 0 {
		zap.L().Warn("GetPostList2: ids is empty")
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("ids", ids))
	//3.根据id去mysql数据库查询帖子详细信息，并且按照给定的id顺序去返回
	posts, err := mysql.GetPostListByIDs(ids)
	if err != nil {
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("posts", posts))

	//提前查询好每篇帖子的投票数据
	/*

		我们可以根据索引来把得到的投票数据发送到每一篇帖子上面
		这样
		idx因为posts就是根据ids的顺序循环，并且voteData也是按照ids的顺序所以顺序一致
		所以就可以根据索引来把投票数据发送到每一篇帖子上
		VoteNum:    voteData[idx],
	*/
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	//将帖子的作者及分区信息查询出来并填充到帖子中
	//要对每一个帖子查找作者信息，社区信息，查多个帖子要for循环
	for idx, post := range posts {
		//根据作者id查询作者信息
		//user := &models.User{}前面讲为什么可以不这么写
		var user *models.User
		user, err = mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById failed", zap.Error(err))
			return
		}
		//根据社区id查询社区详情信息
		var community *models.CommunityDetail
		//community := &models.CommunityDetail{}
		community, err = mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
			return
		}
		postDetails := &models.ApiPostDetail{
			AuthorName: user.Username,
			VoteNum:    voteData[idx],
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		data = append(data, postDetails)
	}

	return
}

func GetCommunityPostList(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {

	//2.去redis查询id列表,根据传的参数不同，查询不同的key比如按照时间的zset
	ids, err := redis.GetCommunityPostIDsInOrder(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsByOrder", zap.Error(err))
		return
	}
	//可能没有查询到id列表
	if len(ids) == 0 {
		zap.L().Warn("GetPostList2: ids is empty")
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("ids", ids))
	//3.根据id去mysql数据库查询帖子详细信息，并且按照给定的id顺序去返回
	posts, err := mysql.GetPostListByIDs(ids)
	if err != nil {
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("posts", posts))

	//提前查询好每篇帖子的投票数据
	/*

		我们可以根据索引来把得到的投票数据发送到每一篇帖子上面
		这样
		idx因为posts就是根据ids的顺序循环，并且voteData也是按照ids的顺序所以顺序一致
		所以就可以根据索引来把投票数据发送到每一篇帖子上
		VoteNum:    voteData[idx],
	*/
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	//将帖子的作者及分区信息查询出来并填充到帖子中
	//要对每一个帖子查找作者信息，社区信息，查多个帖子要for循环
	for idx, post := range posts {
		//根据作者id查询作者信息
		//user := &models.User{}前面讲为什么可以不这么写
		var user *models.User
		user, err = mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById failed", zap.Error(err))
			return
		}
		//根据社区id查询社区详情信息
		var community *models.CommunityDetail
		//community := &models.CommunityDetail{}
		community, err = mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
			return
		}
		postDetails := &models.ApiPostDetail{
			AuthorName: user.Username,
			VoteNum:    voteData[idx],
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		data = append(data, postDetails)
	}
	return
}

func GetPostListNew(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	//这个逻辑可以写在controller层，但是这个这是逻辑代码，最好还是写在逻辑层
	//根据请求的参数的不同，执行不同的逻辑，前提是这两个接口都是查询帖子列表的接口才能融合到一起
	if p.CommunityID == 0 {
		data, err = GetPostList2(p)
	} else {
		data, err = GetCommunityPostList(p)
	}
	if err != nil {
		zap.L().Error("logic.GetPostListNew failed", zap.Error(err))
		return
	}
	return
}

func GetHotPostListNew(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	//2.去redis查询id列表,根据传的参数不同，查询不同的key比如按照时间的zset
	ids, err := redis.GetPostIDsByOrder1(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsByOrder", zap.Error(err))
		return
	}
	//可能没有查询到id列表
	if len(ids) == 0 {
		zap.L().Warn("GetPostList2: ids is empty")
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("ids", ids))
	//3.根据id去mysql数据库查询帖子详细信息，并且按照给定的id顺序去返回
	posts, err := mysql.GetPostListByIDs(ids)
	if err != nil {
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("posts", posts))

	//提前查询好每篇帖子的投票数据
	/*

		我们可以根据索引来把得到的投票数据发送到每一篇帖子上面
		这样
		idx因为posts就是根据ids的顺序循环，并且voteData也是按照ids的顺序所以顺序一致
		所以就可以根据索引来把投票数据发送到每一篇帖子上
		VoteNum:    voteData[idx],
	*/
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	//将帖子的作者及分区信息查询出来并填充到帖子中
	//要对每一个帖子查找作者信息，社区信息，查多个帖子要for循环
	for idx, post := range posts {
		//根据作者id查询作者信息
		//user := &models.User{}前面讲为什么可以不这么写
		var user *models.User
		user, err = mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById failed", zap.Error(err))
			return
		}
		//根据社区id查询社区详情信息
		var community *models.CommunityDetail
		//community := &models.CommunityDetail{}
		community, err = mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
			return
		}
		postDetails := &models.ApiPostDetail{
			AuthorName: user.Username,
			VoteNum:    voteData[idx],
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		data = append(data, postDetails)
	}
	sort.Slice(data, func(i, j int) bool {
		return data[i].VoteNum > data[j].VoteNum
	})
	return
}
func GetRecentlyHotPostListNew(p *models.ParamPostList) (data []*models.ApiPostDetail, err error) {
	//2.去redis查询id列表,根据传的参数不同，查询不同的key比如按照时间的zset
	ids, err := redis.GetPostIDsByOrder2(p)
	if err != nil {
		zap.L().Error("redis.GetPostIDsByOrder", zap.Error(err))
		return
	}
	//可能没有查询到id列表
	if len(ids) == 0 {
		zap.L().Warn("GetPostList2: ids is empty")
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("ids", ids))
	//3.根据id去mysql数据库查询帖子详细信息，并且按照给定的id顺序去返回
	posts, err := mysql.GetPostListByIDs(ids)
	if err != nil {
		return
	}
	zap.L().Debug("GetPostList2", zap.Any("posts", posts))

	//提前查询好每篇帖子的投票数据
	/*

		我们可以根据索引来把得到的投票数据发送到每一篇帖子上面
		这样
		idx因为posts就是根据ids的顺序循环，并且voteData也是按照ids的顺序所以顺序一致
		所以就可以根据索引来把投票数据发送到每一篇帖子上
		VoteNum:    voteData[idx],
	*/
	voteData, err := redis.GetPostVoteData(ids)
	if err != nil {
		return
	}

	//将帖子的作者及分区信息查询出来并填充到帖子中
	//要对每一个帖子查找作者信息，社区信息，查多个帖子要for循环
	for idx, post := range posts {
		//根据作者id查询作者信息
		//user := &models.User{}前面讲为什么可以不这么写
		var user *models.User
		user, err = mysql.GetUserById(post.AuthorID)
		if err != nil {
			zap.L().Error("mysql.GetUserById failed", zap.Error(err))
			return
		}
		//根据社区id查询社区详情信息
		var community *models.CommunityDetail
		//community := &models.CommunityDetail{}
		community, err = mysql.GetCommunityDetailByID(post.CommunityID)
		if err != nil {
			zap.L().Error("mysql.GetCommunityDetailByID failed", zap.Error(err))
			return
		}
		postDetails := &models.ApiPostDetail{
			AuthorName: user.Username,
			VoteNum:    voteData[idx],
			Post:       post,
			//因为获得的Community数据是详情数据只能用CommunityDetail这个结构体，不能用Community结构体
			CommunityDetail: community,
		}
		data = append(data, postDetails)
	}
	sort.Slice(data, func(i, j int) bool {
		return data[i].VoteNum > data[j].VoteNum
	})
	return
}
