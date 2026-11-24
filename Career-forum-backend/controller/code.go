package controller

// ResCode 给状态码定义一个类型
/*
	好处是如果哪一天Rescode的类型想改成int String类型，直接改这一行代码即可
	如果不这么写的话，要改多行代码，封装的重要性
*/
type ResCode int64

// 定义一些程序中可能会用到的错误码
const (
	CodeSuccess ResCode = 1000 + iota
	CodeInvalidParam
	CodeUserExist
	CodeUserNotExist
	CodeInvalidPassword
	CodeServerBusy

	CodeInvalidToken
	CodeNeedLogin
)

var CodeMsgMap = map[ResCode]string{
	CodeSuccess:         "success",
	CodeInvalidParam:    "请求参数错误",
	CodeUserExist:       "用户已存在",
	CodeUserNotExist:    "用户不存在",
	CodeInvalidPassword: "用户名或密码错误",
	CodeServerBusy:      "服务繁忙", //比如数据库连接错误,不需要真正的把错误返回给前端，通过自己的日志记录详细的信息
	CodeInvalidToken:    "无效的token",
	CodeNeedLogin:       "需要登录",
}

// Msg 类型Rescode方法
/*
	这个方法类似于结构体方法，结构体方法绑定在结构体中
	ResCode这个方法绑定在类型Rescode中
	Go 语言的 方法（method）定义 语法决定的。前面这个 (c ResCode) 部分叫做方法接收者（receiver），
	它指定了这个函数是哪个类型的方法。
	什么是方法接收者？
	c 是方法内部对调用者（调用该方法的变量）的引用，类似于其他语言中的 this 或 self。
	为什么要写这个？
	Go 里普通函数是没有接收者的
	func Msg(code ResCode) string { ... }
	但如果你想让这个函数变成 ResCode 类型的方法，方便用法和组织代码，就要写接收者：
	func (c ResCode) Msg() string { ... }
	有了方法接收者有什么好处？
	方便调用：可以用 code.Msg() 代替 Msg(code)，更符合面向对象风格。
	它告诉 Go 语言，这个函数是属于 ResCode 类型的，可以用 变量.方法() 形式调用。

	写这个该类型的方法好处是:
	调用简单：外面只用调用方法，不关心具体细节。
	比如不需要这个底层通过CodeMsgMap来查找直接封装起来，直接调用code.Msg()即可
*/
func (c ResCode) Msg() string {
	msg, ok := CodeMsgMap[c]
	if !ok {
		msg = CodeMsgMap[CodeServerBusy]
	}
	return msg
}
