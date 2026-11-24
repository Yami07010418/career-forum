package redis

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"strconv"
	"time"
	"web-app/models"
)

// 获取start end
func getIDSFormKey(key string, page, size int64) ([]string, error) {
	start := (page - 1) * size
	end := start + size - 1
	//3.zRevRange按照时间戳从大到小的查询指定数量的元素
	//因为（ZRevRange）返回值是[]string error 所以该方法（ GetPostIDsByOrder）的返回值也是一样的
	return rdb.ZRevRange(context.Background(), key, start, end).Result()

}

func GetPostIDsByOrder(p *models.ParamPostList) ([]string, error) {
	//从redis获取post_id
	/*
			但是redis中有两个zest，获取的是哪个zest里面的post_id是根据传过来的p里面的order字段决定
			一个是按照时间存储的zset 一个是按照投票分数存储的zset
		redis.cn来查询redis有关的参数命令
		可以查跟sorted set 有关的命令
		比如ZRANGE 根据指定的index返回sorted set的成员列表
		在终端可以打开redis服务redis-cli
		输入keys bluebell* 可以拿到这个开头的所有key
		zrange bluebell:post:time 0 2 可以查看 这个zset里面的成员列表
		3条数据 只会展示帖子id
		zrange bluebell:post:time 0 2 withscores
		展示帖子id 和 时间戳
		zrange 是正序时间戳从小到大 zrevrange 反序时间戳高在上面
		我们程序应该用zrevrange 把新的帖子排在最上面

		zrange bluebell:post:time 0 2 withscores可以查询存储到redis数据库的数据信息
		里面的zset只存储了post_id 和对应的时间戳的数据
		问题:
		因为我之前在mysql数据库删除了某一个帖子的数据，但是在redis数据库没有删除，导致在查询帖子的时候
		在redis数据查询到了post_id 但是在mysql中查询不到该数据

	*/
	//1.根据用户请求中携带的order参数确定要查询的redis key
	key := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		key = getRedisKey(KeyPostScoreZSet)
	}
	fmt.Println("GetPostIDsByOrder", key)
	//2.确定查询的索引起始点
	//跟分页的偏移量类似的操作
	start := (p.Page - 1) * p.Size
	end := start + p.Size - 1
	//3.zRevRange按照时间戳从大到小的查询指定数量的元素
	//因为（ZRevRange）返回值是[]string error 所以该方法（ GetPostIDsByOrder）的返回值也是一样的
	return rdb.ZRevRange(context.Background(), key, start, end).Result()

}

// GetPostIDsByOrder1 取出所有不分页
/*
	因为我们需要根据vote_num来排序，所以我们需要所有的存在redis数据库里面的数据，来根据所有的数据进行排序
	如果进行分页操作的话，就会出现限制，只对部分数据进行排序
	不分页的写法
	start := int64(0)
	end := int64(-1)
*/
func GetPostIDsByOrder1(p *models.ParamPostList) ([]string, error) {
	//从redis获取post_id
	/*
			但是redis中有两个zest，获取的是哪个zest里面的post_id是根据传过来的p里面的order字段决定
			一个是按照时间存储的zset 一个是按照投票分数存储的zset
		redis.cn来查询redis有关的参数命令
		可以查跟sorted set 有关的命令
		比如ZRANGE 根据指定的index返回sorted set的成员列表
		在终端可以打开redis服务redis-cli
		输入keys bluebell* 可以拿到这个开头的所有key
		zrange bluebell:post:time 0 2 可以查看 这个zset里面的成员列表
		3条数据 只会展示帖子id
		zrange bluebell:post:time 0 2 withscores
		展示帖子id 和 时间戳
		zrange 是正序时间戳从小到大 zrevrange 反序时间戳高在上面
		我们程序应该用zrevrange 把新的帖子排在最上面

		zrange bluebell:post:time 0 2 withscores可以查询存储到redis数据库的数据信息
		里面的zset只存储了post_id 和对应的时间戳的数据
		问题:
		因为我之前在mysql数据库删除了某一个帖子的数据，但是在redis数据库没有删除，导致在查询帖子的时候
		在redis数据查询到了post_id 但是在mysql中查询不到该数据

	*/
	//1.根据用户请求中携带的order参数确定要查询的redis key
	key := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		key = getRedisKey(KeyPostScoreZSet)
	}
	fmt.Println("GetPostIDsByOrder", key)
	//2.确定查询的索引起始点
	//跟分页的偏移量类似的操作
	start := int64(0)
	end := int64(-1)
	//3.zRevRange按照时间戳从大到小的查询指定数量的元素
	//因为（ZRevRange）返回值是[]string error 所以该方法（ GetPostIDsByOrder）的返回值也是一样的
	return rdb.ZRevRange(context.Background(), key, start, end).Result()

}
func GetPostIDsByOrder2(p *models.ParamPostList) ([]string, error) {
	//1.根据用户请求中携带的order参数确定要查询的redis key
	key := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		key = getRedisKey(KeyPostScoreZSet)
	}
	fmt.Println("GetPostIDsByOrder", key)
	//2.确定查询的索引起始点
	//跟分页的偏移量类似的操作
	// 2. 获取总数
	count, err := rdb.ZCard(context.Background(), key).Result()
	if err != nil {
		return nil, err
	}

	// 3. 取前一半的帖子
	half := count / 2
	if half == 0 {
		half = 1 // 至少取一个，防止为空
	}
	start := int64(0)
	end := half - 1
	//3.zRevRange按照时间戳从大到小的查询指定数量的元素
	//因为（ZRevRange）返回值是[]string error 所以该方法（ GetPostIDsByOrder）的返回值也是一样的
	return rdb.ZRevRange(context.Background(), key, start, end).Result()

}

//
/*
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

// GetPostVoteData 根据ids查询每篇帖子的投赞成票的数据
func GetPostVoteData(ids []string) (data []int64, err error) {
	//之前的写法
	/*
		data = make([]int64, 0, len(ids))
		容量是0一定要写否则，不写的话
		data = make([]int64, len(ids))
		这会创建一个长度为 len(ids) 的切片，初始内容全是 0。

		之前的写法功能没问题但是，如果ids的值非常多的时候，性能会下降
		每一次循环都会去redis数据库发一次请求（把key传给redis数据库）获得里面的投票数量
		我们可以在一起请求中把所有的key发给redis数据库，redis查找完之后再统一的发给我
		可以用事务来减少RTT减少网络连接的错误

		之前的写法
		data = make([]int64, 0, len(ids))
		for _, id := range ids {
			key := getRedisKey(KeyPostVotedZSetPrefix + id)
			//获取每篇帖子投赞成票的数量最小值是1最大值是1就是统计1的数量
			v1 := rdb.ZCount(context.Background(), key, "1", "1").Val()
			//把获得到的每篇帖子的投赞成票的数据存入到一个切片中
			data = append(data, v1)
		}
	*/
	//使用pipeline一次发送多条命令，减少RTT
	pipeline := rdb.Pipeline()
	for _, id := range ids {
		key := getRedisKey(KeyPostVotedZSetPrefix + id)
		pipeline.ZCount(context.Background(), key, "1", "1")
	}
	//cmders是一个切片
	/*
			cmders: [
		  *redis.IntCmd -> 2, // post 101 有两个 1
		  *redis.IntCmd -> 1, // post 102 有一个 1
		  *redis.IntCmd -> 0  // post 103 没有 1
			]
		类型断言:类型断言就是告诉 Go 编译器：“这个接口的值，其实是某个具体类型”，请把它还原出来，让我用这个具体类型的方法和属性。
		var i interface{} = "hello"
		s := i.(string)  // 类型断言：我知道 i 其实是 string 类型
		fmt.Println(s)   // 输出: hello

		cmder的类型是redis.Cmder是一个接口类型而接口本身不知道它底层是 IntCmd、StringCmd、还是其他命令。
		而 .Val() 是 *redis.IntCmd 类型才有的方法，不是接口 Cmder 的方法。
		所以我们需要类型断言一下
		intCmd := cmder.(*redis.IntCmd) // 类型断言
		v := intCmd.Val()               // 调用实际的方法
	*/
	cmders, err := pipeline.Exec(context.Background())
	if err != nil {
		return nil, err
	}
	data = make([]int64, 0, len(cmders))
	for _, cmder := range cmders {
		v := cmder.(*redis.IntCmd).Val()
		data = append(data, v)
	}
	return
}

// GetCommunityPostIDsInOrder 按社区查询ids
/*
	我们可以定义一个跟社区相关的zset
	key是community:2143
	里面的数据是帖子的post_id
	在该社区下面帖子的id是什么
	每一个帖子创建时，会记录到这个帖子是哪一个社区的

	代码解释
	当第一次想要算某一个社区按照帖子的时间顺序排序的时候，orderkey传的是post:time
	然后拼接一下社区的key
	社区的key要和orderkey他们两个的set要进行一下zinterstore取交集
	获得一个新的zset
	我们要首先判断一下新生成的key（post:time:community_id）是否存在
	存在的话就直接根据新生成的key查询该zset里面的帖子的是按照什么顺序排序，取出ids,这样的话帖子就能按照ids顺序进行排序
	如果不存在就生成一个新的key,但是只存在60秒，60秒之内，要多次执行这个逻辑的话，就不用每次都去调用zinterscore
	过了60秒这个key就会消失，要重新生成key因为，这个key是取交集的结果，依赖orderkey和社区key里面的数据，如果orderkey里面的数据改变，这个
	新的key也要动态改变。
//利用缓存key减少zinterstore执行的次数 上面的解释就是原因
*/
func GetCommunityPostIDsInOrder(p *models.ParamPostList) ([]string, error) {
	//orderkey默认是按照时间排序
	orderKey := getRedisKey(KeyPostTimeZSet)
	if p.Order == models.OrderScore {
		orderKey = getRedisKey(KeyPostScoreZSet)
	}

	//使用zinterstore 把社区的帖子set和帖子分数的zset结合 生成一个新的set
	//针对新的zset 按之前的逻辑取数据

	//社区的key
	cKey := getRedisKey(KeyCommunitySetPrefix + strconv.Itoa(int(p.CommunityID)))
	//利用缓存key减少zinterstore执行的次数
	key := orderKey + strconv.Itoa(int(p.CommunityID))
	//先判断key是否存在
	if rdb.Exists(context.Background(), key).Val() < 1 {
		//不存在，需要计算出一个新的zset
		/*
			ZInterStore 的第二个参数是目标 key（交集结果要存储到哪个 key）。
			第三个参数是 *redis.ZStore 类型，需要提供交集的源 zset 列表（Keys 字段），
			Aggregate: 聚合方法（SUM, MIN, MAX）
			取两个集合score的最大值
			orderKey ：按照什么查就传什么key 时间或者分数
		*/
		//为什么需要Expire
		/*
				ZInterStore 是一个开销较大的操作（尤其是集合很大时）。
				加上 Expire，可以缓存交集结果一段时间（如 60 秒），短时间内的重复请求就不用再次计算，直接读取现成的结果。
				你有个帖子社区需要按热度或时间排序展示帖子列表，每次都去做 ZInterStore 交集计算很耗费性能。
				通过缓存这个中间结果，只在过期后再更新，性能大大提升。
				如果你不设置过期时间，这个交集结果 key 会永远存在 Redis 中，时间久了会产生大量无用 key，浪费内存。

			为什么交集结果的 key（缓存）不能永远存在 Redis 中
				Redis 是一个高性能缓存，但缓存的数据不是永远正确的。
				比如你做的是 community:zset 和 score:zset 的交集：
				某个帖子被删除、增加、点赞数变化、时间变化后，原来的交集结果就不对了。
				如果结果 key 永远不失效，那你展示的数据就会是过时的、错误的排行榜。
		*/
		//这个地方需要事务操作，创建这个zset和消除这个zset要一起操作
		pipeline := rdb.Pipeline()
		pipeline.ZInterStore(context.Background(), key, &redis.ZStore{
			Keys:      []string{cKey, orderKey},
			Aggregate: "MAX",
		})
		//
		pipeline.Expire(context.Background(), key, 60*time.Second)
		//正式执行这个操作把上面和这个两个操作一起执行了
		_, err := pipeline.Exec(context.Background())
		if err != nil {
			return nil, err
		}
	}
	//存在的话就直接根据key查询ids
	return getIDSFormKey(key, p.Page, p.Size)

}
