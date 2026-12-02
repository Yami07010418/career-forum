package redis

import (
	"context"
	"errors"
	"github.com/redis/go-redis/v9"
	"math"
	"strconv"
	"time"
)

//投票算法如何实现
/*

	投票的几种情况:
				direction=1时，有两种情况:
				1.之前没有投过票，现在投赞成票   -->更新分数和投票记录  差值绝对值：1 更新分数+432
				2.之前投反对票，现在改投赞成票   -->更新分数和投票记录  差值绝对值:2 +432*2（更新分数之前投反对票-432，现在改投赞成票+432，相当于加上两倍的432）
				（根据系统要求，因为有的系统不允许取消）-->更新分数和投票记录
				direction=0,有两种情况:
				1.之前投过反对票，现在要取消投票-->更新分数和投票记录  差值绝对值：1 +432
				2.之前投过赞成票，现在要取消投票-->更新分数和投票记录  差值绝对值：1 -432
			    direction=-1,有两种情况:
				1.之前没有投过票，现在投反对票-->更新分数和投票记录   差值绝对值：1 -432
				2.之前投过赞成票，现在投反对票-->更新分数和投票记录   差值绝对值：2 -432*2

				因为direction不同时，情况也不同，所以我们需要区分不同情况，通过diff差值
				之前没有投过票direction=0现在赞成票direction=1 差值为1且 math.Abs取得是绝对值
				规律是
				1.用户当前给帖子投票的值（direction）绝对值大于之前用户给帖子投票的值（ov）(最上面的三个操作)
				发现更新分数是都是需要+...数
				但是反之更新分数是都是需要-...数
				所以可以分情况
				direction > ov 是一种情况
				direction < ov 是一种情况
				规律
				2.当差值绝对值是2的时候，更新的数值为 +-432*2


			为什么direction 设置成float64
			是因为ov是float64这样便于计算
			(ov - direction)

			因为投票的设定是一个星期之后就不能对某一个帖子投票，那么该帖子key就失效了
			可以写一个定时任务，去扫redis里面即将失效的key,在失效之前记录到mysql中

*/

const (
	oneWeekInSeconds = 365 * 24 * 60 * 60
	scorePerVote     = 432 //每一票值多少分
)

var (
	ErrVoteTimeExpired = errors.New("投票时间已过")
	ErrVoteRepeated    = errors.New("不允许重复投票")
)

func CreatePost(postID, communityID int64) error {
	//这两个逻辑需要同时成功所以我们需要绑定一个事务
	pipeline := rdb.TxPipeline()
	//创建帖子的时候需要给帖子添加当前的时间戳
	pipeline.ZAdd(context.Background(), getRedisKey(KeyPostTimeZSet), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: postID,
	})
	//创建帖子的时候帖子分数也是按照当前时间戳进行创建，
	pipeline.ZAdd(context.Background(), getRedisKey(KeyPostScoreZSet), redis.Z{
		Score:  float64(time.Now().Unix()),
		Member: postID,
	})
	//更新补充:把帖子id加到社区的set里面
	cKey := getRedisKey(KeyCommunitySetPrefix + strconv.Itoa(int(communityID)))
	pipeline.SAdd(context.Background(), cKey, postID)
	_, err := pipeline.Exec(context.Background())
	return err
}
func VoteForPost(userID string, postID string, direction float64) (err error) {
	//1.判断投票的限制，超过24小时不让投票
	//去redis取帖子发布时间
	/*
		Redis里面值这么存储的
		ZADD post:time 1720900123 12345
		我们需要post_id才能找到post:time
		rdb.ZScore(...) 返回的是一个 *redis.FloatCmd
		.Val() 是这个命令的快捷方式，用来取出结果（也就是 Redis ZSet 中该成员的 score）
		且取出来的是float类型的数据
	*/
	ctx := context.Background()
	postTime := rdb.ZScore(ctx, getRedisKey(KeyPostTimeZSet), postID).Val()
	if float64(time.Now().Unix())-postTime > oneWeekInSeconds {
		return ErrVoteTimeExpired
	}
	//2.更新帖子的分数
	//先去查询当前用户给当前帖子的投票记录，没有投过票取出的是0
	ov := rdb.ZScore(ctx, getRedisKey(KeyPostVotedZSetPrefix+postID), userID).Val()
	//如果这一次投票的值和之前保存的值一致，就提示不允许重复投票
	if direction == ov {
		return ErrVoteRepeated
	}
	var dir float64
	if direction > ov {
		dir = 1
	} else {
		dir = -1
	}
	diff := math.Abs(ov - direction) //计算两次投票的差值

	//更新分数和记录用户为该帖子投票的数据也是一个事务操作
	pipeline := rdb.TxPipeline()
	//更新分数
	pipeline.ZIncrBy(ctx, getRedisKey(KeyPostScoreZSet), dir*diff*scorePerVote, postID)
	//3.记录用户为该帖子投票的数据
	//	更改该用户在该帖子里面的数据,Score是1还是0 -1
	if direction == 0 {
		//取消投票 移除投票项删除该用户在该帖子投票 )(把postID改成userID)
		pipeline.ZRem(ctx, getRedisKey(KeyPostVotedZSetPrefix+postID), userID)
	} else {
		pipeline.ZAdd(
			ctx,
			getRedisKey(KeyPostVotedZSetPrefix+postID), redis.Z{
				Score:  direction, //当前用户投的是赞成还是反对
				Member: userID,
			})

	}
	//pipeline.Exec是真正执行的时候，这时候再进行错误的接收
	_, err = pipeline.Exec(ctx)
	//之前的写法
	/*
		//更新分数
		//.Result()会返回两个数据原始数据和错误
		_, err = rdb.ZIncrBy(ctx, getRedisKey(KeyPostScoreZSet), dir*diff*scorePerVote, postID).Result()
		if err != nil {
			return err
		}
		//3.记录用户为该帖子投票的数据
		//更改该用户在该帖子里面的数据,Score是1还是0 -1
		if direction == 0 {
			//取消投票 移除投票项删除该用户在该帖子投票
			_, err = rdb.ZRem(ctx, getRedisKey(KeyPostVotedZSetPrefix+postID), postID).Result()
		} else {
			rdb.ZAdd(
				ctx,
				getRedisKey(KeyPostVotedZSetPrefix+postID), redis.Z{
					Score:  direction, //当前用户投的是赞成还是反对
					Member: userID,
				}).Result()
		}
	*/
	return err
}
