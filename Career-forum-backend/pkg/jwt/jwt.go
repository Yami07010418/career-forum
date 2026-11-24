package jwt

import (
	"errors"
	"github.com/golang-jwt/jwt/v4"
	"time"
)

//jwt模块解释
/*
为什么去使用jwt-token模式
1.HTTP 是⼀一个无状态的协议，⼀次请求结束后，下次在发送服务器就不不知道这个请求是谁发来的了，
就是用户已经登录了，但是如果登录请求发送完后，如果我想在发送一个查询商品的操作，又要重新认证，需要重新输入密码和姓名
所以我们需要token
登录成功后，服务器生成一个 token（通常是加密的 JWT），返回给客户端。
客户端保存这个 token（通常保存在浏览器本地存储或移动端中）。
之后的每个请求都带上这个 token（一般放在请求头里）这样我们就知道用户是是谁，每次请求就会返回该用户所需要的数据

2.jwt-token的原理:
用户登录成功生成一个Token然后返回给用户生成的Token里面可以嵌入一些我们的需要存储的哪些公用id，存储到本地客户端，用户每一次发送请求，请求头就会带上Token来访问
，我们在后端就会对该token进行解析，然后返回需要的信息给前端
只有在登录成功的情况下生成Token并返回jwt的代码要写在用户登录的逻辑层中，并且要把生成的token返回给前端
登录成功会向前端返回一个token字符串，客户端拿到这个token就会存到本地中，下次请求时带上token发给后端，这样就知道用户是谁
postman中模拟时token存在认证的bearer Token中,这样请求时会带着token一起发送到后端

3.
在项目中去使用jwt认证的时候，需要在代码中去设计jwt-token里面需要保存的数据有哪一些
除了官方的自定义的字段外，还可以自己存用户名，用户id
存一个userid就可以，根据id把当前登录请求的用户查询出来，用户id和数据库里的数据是一一对应的

4.刷新的token
之前的token是access token 访问的token,用来访问服务端的资源的Token,还有另外一个刷新的token：Refresh Token，
通常情况下，Refresh Token 的有效期会⽐比较⻓长，⽽而 Access Token 的有效期
比较短（避免token被窃取到），当 Access Token 由于过期⽽而失效时，使⽤用 Refresh Token（有效期30天） 就可以获取到新的 Access Token，
如果 Refresh Token 也失效了了，⽤用户就只能重新登录了了。
工作的流程:
1.客户端登录发送用户名密码给服务端，服务端校验用户名密码是否正确，服务端生成两个token,发给前端，access token里面会存入userid username
2.客户端把token存在本地，每一次前端发送请求时，只需要携带access token即可，服务端会校验access token,是否在有效时间内，如果有效就把需要的信息返回给客户端
3.如果此时access token过期，后端会返回客户端一个特定的错误码401，前端就会访问刷新接口Refresh token进行刷新，生成一个新的access token返回给前端，

access token是往后端传入token,容易被人抓包，所以要设置过期时间要短一点，比如10分钟，过了10分钟，即使token被抓住了，之后也会过期，

*/
//如何解决限制同一账号，同一时间，只能登录在同一电脑上这个需求
/*
	我们要通过学到的知识去解决不一样的业务逻辑，比如token我们就可以解决这个问题
	首先不同设备使用同一账号去登录的时候，登录的时间一定是不一样的所以生成的token也会不一样
	然后我们可以在redis中存储当前设备的userid与token的键值对对应关系，
	下一次一个请求发过来的时候，我们在校验token的时候，不仅要校验token是否有效还要校验，传过来的token和之前登录的时候token是否一样
	因为不同设备生成的token不一样，一个设备只对应一个token,该设备再次发送一个请求时，传过来的token和数据库的比较即可
	此时如果有另一个新的设备来登录时，新的设备又会生成一个新的token,存入带数据库一个新的userid与token的键值对对应关系，
	旧的设备如果此时在登陆状态，并且发送一个新的请求时，旧token发到后端去和数据库新的token比较发现数据不一样,就无法登录。
	如果没有和数据库比较的操作，校验token时只会检验token是否有效，多个设备都可以登录同一个账号
	可以自己去实现一下这个代码
	还可以解决黑名单问题
	每生成一个token的时候，在后端形成一个id和token的对应关系，如果想禁用某个token的是时候，对应的token删掉,
	下回再想访问的时候，在校验 token的时候，和数据库中的token作比较，如果不存在,返回无效的认证

*/

// 签名密钥和有效期不再写死在代码里，启动时由 main 调用 Init 从配置读取
var (
	secret         []byte
	expireDuration = 24 * time.Hour
)

// Init 设置签名密钥和有效期（小时）
func Init(signingSecret string, expireHours int) error {
	if len(signingSecret) < 32 {
		return errors.New("jwt secret 太短，至少需要 32 个字符")
	}
	secret = []byte(signingSecret)
	if expireHours > 0 {
		expireDuration = time.Duration(expireHours) * time.Hour
	}
	return nil
}

// CustomClaims 自定义声明类型 并内嵌jwt.RegisteredClaims
// jwt包自带的jwt.RegisteredClaims只包含了官方字段
// 假设我们这里需要额外记录一个username字段，所以要自定义结构体
// 如果想要保存更多信息，都可以添加到这个结构体中
type CustomClaims struct {
	// 可根据需要自行添加字段]
	UserID               int64  `json:"user_id"`
	Username             string `json:"username"`
	jwt.RegisteredClaims        // 内嵌标准的声明
}

// GenToken 生成JWT用户登录成功生成一个Token然后返回给用户，用户下回请求就会带上Token来访问
func GenToken(userID int64, username string) (string, error) {
	// 创建一个我们自己的声明的数据
	claims := CustomClaims{
		userID,
		username, // 自定义字段
		//标准字段
		jwt.RegisteredClaims{
			//ExpiresAt: jwt.NewNumericDate(time.Now().Add(
			//	time.Duration(viper.GetInt("auth_jwt_expire")) * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireDuration)),
			Issuer:    "my-project", // 签发人
		},
	}
	// 使用指定的签名方法创建签名对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 使用指定的secret签名并获得完整的编码后的字符串token加盐把自己的标识加进去
	if len(secret) == 0 {
		return "", errors.New("jwt 未初始化")
	}
	return token.SignedString(secret)
}

// ParseToken 解析JWT
func ParseToken(tokenString string) (*CustomClaims, error) {
	// 解析token
	// 如果是自定义Claim结构体则需要使用 ParseWithClaims 方法
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (i interface{}, err error) {
		// 直接使用标准的Claim则可以直接使用Parse方法
		//token, err := jwt.Parse(tokenString, func(token *jwt.Token) (i interface{}, err error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()})) // 只接受 HS256，防止算法替换攻击
	if err != nil {
		return nil, err
	}
	// 对token对象中的Claim进行类型断言
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid { // 校验token
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
