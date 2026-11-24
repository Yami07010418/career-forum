package redis

//存储redis key
/*
	定义的时候最好是Key开头，因为好找，且本身就是跟key有关，
	跟之前定义code常量一样
	redis key注意尽量使用命名空间的方式，方便查询和拆分
	KeyPostTimeZSet  = "bluebell:post:time"
	key的命名方式按照个人习惯 有:分割 有.分割
	为什么用冒号:分割成一个个命名空间呢？
	比如bluebell是项目名，如果公司中合用一个redis集群的话，这样bluebell就可以区分起来不同的项目
	post:time为什么要这么写
	一下就能看出来是跟帖子相关的并且是帖子下面的记录发帖时间

*/
const (
	KeyPrefix        = "bluebell:"
	KeyPostTimeZSet  = "post:time"  //帖子及发帖时间
	KeyPostScoreZSet = "post:score" //帖子及投票的分数
	// KeyPostVotedZSetPrefix 为什么加Prefix
	/*
		因为
		Redis 结构 post:voted:556736 是一个 ZSet（有序集合），用于存储对某个帖子投过票的用户列表
		后面的556736是动态添加的这样的话加上Prefix就告诉用户这是动态添加的
		一看到就知道是不完整的key一拿到就需要后期去添加一些其他的变量变成完整的key
	*/
	KeyPostVotedZSetPrefix = "post:voted:" //记录用户及投票的类型，参数是post id
	KeyCommunitySetPrefix  = "community:"  //保存每个分区下帖子的id
)

// 给Redis key加上前缀
func getRedisKey(key string) string {
	return KeyPrefix + key
}
