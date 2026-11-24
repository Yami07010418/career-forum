package mysql

import (
	"github.com/jmoiron/sqlx"
	"strings"
	"web-app/models"
)

// CreatePost 创建帖子
func CreatePost(p *models.Post) (err error) {
	sqlStr := `insert into post(post_id,title,content,author_id,community_id) values(?,?,?,?,?)`
	_, err = db.Exec(sqlStr, p.ID, p.Title, p.Content, p.AuthorID, p.CommunityID)
	return
}

// GetPostById 根据id查询单个帖子的详情数据
func GetPostById(pid int64) (data *models.Post, err error) {
	data = &models.Post{}
	sqlStr := `select post_id,title,content,author_id,community_id,create_time from post where post_id = ?`
	/*
		而 db.Get() 期望的是一个 *models.Post传入一个指针类型数据
		data在初始化models.post{}之后是一个指针类型的数据，所以只需要传入data即可
		不需要传入&data,代表是指针的指针，
	*/
	err = db.Get(data, sqlStr, pid)
	return

}

// GetPostList 查询帖子列表函数
/*
	普通网站返回帖子的数据应该是按照时间顺序，由新到旧的顺序
	order by代表是按照创建时间的降序来进行排序
*/
func GetPostList(page, size int64) (data []*models.Post, err error) {
	//从数据库中把所有数据拿出来，但是不能全拿出来要有限制的拿，做成一个分页
	//limit的第一问号第二个问号的含义
	/*
		第一个参数（即你这里的 (page-1)*size）叫做 offset（偏移量），意思是跳过前面这么多条记录。
		第二个参数（size）是返回多少条记录（limit）。
		它告诉数据库跳过多少行，从后面开始取。
		比如我要查第二页的数据，page2 size1,那么偏移量就是1，我要跳过一个数据，代表我要从第二个数据开始查
	*/
	sqlStr := `select post_id,title,content,author_id,community_id,create_time from post order by create_time desc limit ?,?`
	//先初始化这个切片0是长度，2是容量GO可以自动扩容没关系
	data = make([]*models.Post, 0, 2)
	err = db.Select(&data, sqlStr, (page-1)*size, size)
	return

}

// GetPostListByIDs 根据给定的id列表查询帖子数据
func GetPostListByIDs(ids []string) (postList []*models.Post, err error) {
	//查询多条数据
	/*
		查询id时根据我传过来id是什么顺序就是什么顺序来返回
		也可以查询过来后，手动的去排序
		也可以用内置的FIND_IN_SET根据指定的顺序来排序

		为什么要有sqlx.In操作？（普通的操作就是直接把sqlstr放入进去）
		sqlx.In 主要用于将多个参数自动展开为 ?, ?, ?, ...，解决普通 SQL 的 IN (?) 不能接收数组的问题。
		ids
		通常是一个 []int64 或 []string 类型，如 [3, 1, 5]。
		sqlx.In 会将这个切片转换为 IN (?, ?, ?) 的形式，并在返回的 args 中包含 [3, 1, 5]。
		strings.Join(ids, ",")
		把 ids 转成一个用逗号分隔的字符串，如 "3,1,5"。
		这是为了让 FIND_IN_SET(post_id, '3,1,5') 生效，按指定顺序排序。
		strings.Join 的前提是 ids 是 []string 类型。

		query就是展开后的SQL语句
		query:
		SELECT post_id, title, content, author_id, community_id, create_time
		FROM post
		WHERE post_id IN (?, ?, ?)
		ORDER BY FIND_IN_SET(post_id, ?)
		args  // 对应参数：[3, 1, 5, "3,1,5"]

		db.Rebind() 会把 ? 替换成当前数据库驱动支持的格式；
		query = db.Rebind(query)传入的是query展开的sql语句这样就可以把更换占位符，如果传入的是之前的sqlstr会报错
		因为之前的sqlstr是没有展开的语句
		不同数据库驱动使用的占位符格式不同：
		MySQL	?
		Oracle :1

		db.Select(&postList, query, args)才是真正的操作把查到数据赋值到postList
	*/
	//开辟一个存储空间
	postList = make([]*models.Post, 0, len(ids))
	sqlStr := `select post_id,title,content,author_id,community_id,create_time 
	from post  
	where post_id in (?) 
	order by FIND_IN_SET(post_id,?)
`
	query, args, err := sqlx.In(sqlStr, ids, strings.Join(ids, ","))
	if err != nil {
		return nil, err
	}
	query = db.Rebind(query)
	//为什么这个地方会传地址？
	/*
		这里传过来的必须是地址
		首先db.Select或者Get操作必须要往里面穿地址，否则更改的知识被拷贝的数据不是原始数据，只有传地址，函数内部的改动才能反映到外部。
		因为postList只是一个切片类型的数据（虽然后面有指针，那个指针代表这个 切片中存的是指针类型的数据而已）
		并不是指针类型的数据，只有指针类型的数据往这里传的时候可以不传地址
		因为指针类型的数据指向的就是该类型的地址，相当于传的是地址
		比如:data就是一个指针类型的数据指向的是一个地址，可以不用写&符号
		data = &models.Post{}
		err = db.Get(data, sqlStr, pid)
	*/
	err = db.Select(&postList, query, args...) //
	return
}
