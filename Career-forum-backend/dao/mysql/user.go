package mysql

import (
	"database/sql"
	"errors"
	"go.uber.org/zap"
	"web-app/models"
	"web-app/pkg/password"
)

var (
	ErrorUserNotExist = errors.New("用户不存在")
	ErrorPassword     = errors.New("用户密码错误")
)

//把每一步数据库封装成函数，等待logic层根据业务需求调用

// CheckUserExist  判断指定用户名的用户是否存在
func CheckUserExist(username string) (bool, error) {
	//统计所有符合条件的user_id数量
	sqlStr := "select count(user_id) from users where username=?"
	var count int
	err := db.Get(&count, sqlStr, username)
	if err != nil {
		return false, err
	}
	//count>0就是存在
	return count > 0, nil
}

func Login(user *models.User) (err error) {
	//oPassword是登录密码，不是数据库存储的哈希密码
	oPassword := user.Password
	sqlStr := "select user_id, username, password from users where username=?"
	//把数据直接存储到user这个对象中
	/*
		Get	是 sqlx 提供的一个简化查询方法，用来执行 SQL，并自动把结果填充进结构体
		user.Username是传给 SQL 语句的查询参数，会替换 ? 的部分
		Get里面的步骤是先替换？部分，执行sql语句，然后将查找到的结果赋值给user
		注意user一定是一个结构体指针类型，这样才能真正的修改值
		Get的第一个参数一定要是指针类型的数据，(一定要传入的是地址)否则无法把数据库的值写进去
	*/
	err = db.Get(user, sqlStr, user.Username)
	if err == sql.ErrNoRows {
		//根据用户名查询时，没有这个用户，ErrNoRows没有这个数据
		//最好不要在代码中出现errors.New("用户不存在")定义成一个常量储存
		//return errors.New("用户不存在")
		return ErrorUserNotExist
	}
	if err != nil {
		//查询数据库失败
		return err
	}
	//查询成功没有报错，判断密码是否正确（新密码用 bcrypt，老密码兼容旧格式）
	ok, needUpgrade := password.Verify(user.Password, oPassword)
	if !ok {
		return ErrorPassword
	}
	//老格式的密码在登录成功后自动升级成 bcrypt，失败也不影响这次登录
	if needUpgrade {
		if err := UpdatePassword(user.UserID, oPassword); err != nil {
			zap.L().Error("upgrade legacy password failed", zap.Int64("user_id", user.UserID), zap.Error(err))
		}
	}
	return nil
}

// UpdatePassword 用 bcrypt 重新加密并保存用户密码
func UpdatePassword(userID int64, plain string) error {
	hashed, err := password.Hash(plain)
	if err != nil {
		return err
	}
	_, err = db.Exec("update users set password=? where user_id=?", hashed, userID)
	return err
}

// InsertUser 数据库中插入一条新的用户记录
func InsertUser(user *models.User) error {
	//数据库不能存储明文密码，用 bcrypt 加密（带随机盐，无法反推原密码）
	hashed, err := password.Hash(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashed
	//执行SQL语句入库
	/*
		注意数据表的名字要和数据库里面的对应上，比如users
		数据库的名字是在配置里面定义的
		db.Exec:通常是 INSERT / UPDATE / DELETE，不返回查询结果）
		执行上面定义的 SQL 插入语句，把结构体 user 中的三个字段作为参数传入。
		返回两个参数一个是sql.result和error
		sql.Result 来获取两类信息
		LastInsertId()：返回最近插入的记录的主键 ID（前提是数据库支持自动生成 ID，比如自增主键）。
		RowsAffected()
		返回受影响的行数（比如更新了多少条数据，删除了几条）。
	*/
	sqlStr := "insert into users(user_id,username,password) values(?,?,?)"
	_, err = db.Exec(sqlStr, user.UserID, user.Username, user.Password)
	return err
}

// GetUserById 根据id获取用户信息
func GetUserById(uid int64) (user *models.User, err error) {
	user = &models.User{}
	sqlStr := "select user_id, username from users where user_id=?"
	err = db.Get(user, sqlStr, uid)
	return user, err
}
