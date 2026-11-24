package logic

import (
	"errors"
	"web-app/dao/mysql"
	"web-app/models"
	snowflake "web-app/pkg"
	"web-app/pkg/jwt"
)

var (
	ErrorUserExist = errors.New("用户已存在")
)

//存放业务逻辑的代码

func SignUp(p *models.ParamSignup) (err error) {
	//判断用户存不存在
	var exist bool
	exist, err = mysql.CheckUserExist(p.Username)
	if err != nil {
		//数据库查询出错误
		return err
	}
	if exist {
		//用户已存在的错误
		//return errors.New("用户已经存在")
		return ErrorUserExist
	}
	//生产UID
	userID := snowflake.GenID()
	//密码加密
	//构造一个User实例
	user := &models.User{
		UserID:   userID,
		Username: p.Username,
		Password: p.Password,
	}

	//保存进数据库
	return mysql.InsertUser(user)

}

func Login(p *models.ParamLogin) (user *models.User, err error) {
	//构造一个user实例传入数据库
	/*
		因为我们要把用户的名字和密码和数据库的用户密码作比较
		传一个结构体写起来更方便，如果传入一个字段比如用户就不需要传入结构体
	*/
	user = &models.User{
		Username: p.Username,
		Password: p.Password,
	}

	//可以直接return mysql.Login(user)
	/*
		因为mysql.Login(user)的login方法返回的也是一个err数据
		如果没有错误的话err 的值是nil,可以通过是不是nil来判断，是否查询成功
	*/
	//return mysql.Login(user)
	if err = mysql.Login(user); err != nil {
		return nil, err
	}
	//只有在登录成功的情况下生成Token并返回
	//生成JWT的Token
	token, err := jwt.GenToken(user.UserID, user.Username)
	if err != nil {
		return nil, err
	}
	user.Token = token
	return user, nil
}
