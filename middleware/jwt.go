package middleware

import (
	"my_blog/utils"
	"my_blog/utils/errmsg"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

// 生成token密钥
var JwtKey = []byte(utils.JwtKey)

// 创建结构体接收参数
type MyClaims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}

// 生成token
func SetToken(username string) (string, int) {
	expireTime := time.Now().Add(time.Hour * 10) // 有效期10小时
	SetClaims := MyClaims{
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expireTime.Unix(), //过期时间
			Issuer:    "My_blog",         //签发者
		},
	}

	//用HS256生成token
	reqClaim := jwt.NewWithClaims(jwt.SigningMethodHS256, SetClaims)
	token, err := reqClaim.SignedString(JwtKey)
	if err != nil {
		return "", errmsg.ERROR
	}
	return token, errmsg.SUCCSE
}

// 验证token
func CheckToken(token string) (*MyClaims, int) {
	//解析token并且验证身份
	setToken, err := jwt.ParseWithClaims(token, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return JwtKey, nil
	})
	if err != nil {
		return nil, errmsg.ERROR // 解析失败返回错误
	}
	// 验证token有效性
	if key, ok := setToken.Claims.(*MyClaims); ok && setToken.Valid {
		return key, errmsg.SUCCSE // 验证成功
	}
	return nil, errmsg.ERROR // 验证失败
}

// jwt中间件
func JwtToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 每次请求都重置错误码，避免全局变量污染
		code := 0

		//1.获取请求头中的token
		tokenHeader := c.Request.Header.Get("Authorization")
		if tokenHeader == "" {
			code = errmsg.ERROR_TOKEN_EXIST // 未提供Token
			c.JSON(200, gin.H{
				"code":    code,
				"message": errmsg.GetErrMsg(code),
			})
			c.Abort() //终止请求
			return
		}

		//2.分割Bearer和Token
		checkToken := strings.SplitN(tokenHeader, " ", 2)
		if len(checkToken) != 2 || checkToken[0] != "Bearer" {
			code = errmsg.ERROR_TOKEN_TYPE_WRONG // Token格式错误
			c.JSON(200, gin.H{
				"code":    code,
				"message": errmsg.GetErrMsg(code),
			})
			c.Abort()
			return
		}

		//3.验证Token有效性
		key, tCode := CheckToken(checkToken[1])
		if tCode == errmsg.ERROR { // 这里修正为：如果验证失败
			code = errmsg.ERROR_TOKEN_WRONG
			c.JSON(200, gin.H{
				"code":    code, //返回具体的错误码，如：过期/无效
				"message": errmsg.GetErrMsg(code),
			})
			c.Abort()
			return
		}

		//4.检查Token是否过期（先确认key不为空）
		if key != nil && time.Now().Unix() > key.ExpiresAt {
			code = errmsg.ERROR_TOKEN_RUNTIME // Token已过期
			c.JSON(200, gin.H{
				"code":    code,
				"message": errmsg.GetErrMsg(code),
			})
			c.Abort()
			return
		}

		//5. 验证通过：将用户名存入上下文，供后续接口使用
		c.Set("username", key.Username)
		c.Next() //继续执行后续接口逻辑
	}
}
