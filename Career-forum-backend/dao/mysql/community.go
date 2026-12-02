package mysql

import (
	"database/sql"
	"errors"
	"go.uber.org/zap"
	"web-app/models"
)

// ErrorInvalidID GetCommunityList 因为要返回从数据库查找的社区数据，所以需要封装到一个结构体中
//为什么要出传入communityList地址
/*
	communityList []*models.Community
	是一个切片变量，将用于保存多个从数据库中查询出来的 Community 对象的指针。
	communityList本身就是一个切片，只不过里面存入的数据是指针而已，所以如果想要往communityList里面存入数据的时候，
	我们需要传入它的地址
	为什么不用communityList []models.Community？
	1.避免结构体拷贝，提高效率
	结构体如果比较大，每次赋值都会发生 值拷贝，代价比较高：
	[]models.Community：每个元素是结构体的完整副本（复制一次）。
	[]*models.Community：每个元素只是一个地址指针（4或8字节）
	2.指针的话要是传入别的函数的时候，可以直接根据指针的地址直接修改数据。
	3.推荐用法：
	var users []*User
	db.Select(&users, "SELECT * FROM users")
*/
// ErrorInvalidID 查询的社区不存在
var ErrorInvalidID = errors.New("无效的id")

func GetCommunityList() (communityList []*models.Community, err error) {
	sqlStr := "select community_id,community_name from community"
	//把从数据库查到的值赋值给结构体
	err = db.Select(&communityList, sqlStr)
	if err != nil {
		//如果就是数据库没有数据，查询出来的是空值，不能说明是查询不到，返回一个空的数据列表即可
		//如果不这么写的话，不会返回一个空的社区列表，而是直接报错，说查询不到(此代码逻辑有问题)
		if errors.Is(err, sql.ErrNoRows) {
			zap.L().Warn("there is no community in db")
			err = nil
		}
	}
	return
}

// GetCommunityDetailByID 根据id查询社区详情
/*
	业务需求是:
	根据id来获得该社区的所有信息，所以返回值是一个社区类型的结构体，
	返回值定义一个社区结构体类型的的指针变量，必须要是一个指针变量，值拷贝会消耗内存，
	而且这是在返回值新定义的变量，我们需要先初始化这个变量，需要先在内存开辟一个空间，否则db.Get无法往里面写入数据
	community = &models.Community{}开辟一个新的内存空间，community是一个指针类型
	就不用在下面传入地址了
	注意区分:
	func Login(user *models.User)
	这个user是之前从逻辑层传过来的user已经开辟新的内存空间，不需要在开辟一个新的内存空间
	总结:
	当一个函数的返回值是一个新定义的指针类型变量是，我们需要先给他开辟一个新的内存空间，
	才能往数据库里面放，否则数据库无法往里面写入数据
*/
func GetCommunityDetailByID(id int64) (community *models.CommunityDetail, err error) {
	sqlStr := "select community_id,community_name,introduction,create_time from community where community_id=?"
	community = &models.CommunityDetail{}
	err = db.Get(community, sqlStr, id)
	/*
		返回值可以是community models.CommunityDetail值类型，但是下面db.Get 里面需要传递的是地址，并且不需要community = &models.CommunityDetail{}
		原理跟GetCommunityList()里面是一样的
		err = db.Get(&community, sqlStr, id)
	*/

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			//为什么要加入这段话
			/*
				自己定义一个错误类型无效的id
				因为查询数据库错误会包括，查询出来是空值，或者因为数据库连接等数据库本身的错误。
				查到的数据是空值得话，并不是数据库本身错误，不能直接返回错误，而是要返回是因为id的错误，返回的是空值
			*/
			err = ErrorInvalidID
		}
	}
	return community, err
}
