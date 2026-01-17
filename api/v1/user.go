package v1

import (
	"my_blog/model"
	"my_blog/utils/errmsg"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var code int
var validate = validator.New() //定义validator实例

//// 查询用户是否存在
//func UserExist(c *gin.Context) {
//
//}

// 添加用户
//func AddUser(c *gin.Context) {
//	//new
//	var data model.User
//	err := c.ShouldBindJSON(&data)
//	if err != nil {
//		// 绑定失败（参数格式错/字段不匹配），直接返回错误
//		c.JSON(http.StatusBadRequest, gin.H{
//			"status":  errmsg.ERROR,
//			"data":    nil,
//			"message": "参数绑定失败：" + err.Error(), // 提示具体错误原因
//		})
//	}
//
//	//检查用户名是否已经存在
//	code = model.CheckUser(data.Username)
//	if code == errmsg.SUCCSE {
//		model.CreateUser(&data)
//	}
//	if code == errmsg.ERROR_USERNAME_USED {
//		code = errmsg.ERROR_USERNAME_USED
//	}
//	c.JSON(http.StatusOK, gin.H{
//		"status":  code,
//		"message": errmsg.GetErrMsg(code),
//	})
//}

// 添加用户2
func AddUser(c *gin.Context) {
	var data model.User
	var msg string
	_ = c.ShouldBindJSON(&data) //将HTTP请求体中的JSON数据解析并绑定到指定结构体变量data上

	//对结构体数据进行验证
	err := validate.Struct(data)
	if err != nil {
		// 解析校验错误信息
		msg = "参数校验失败：" + err.Error()
		code = errmsg.ERROR // 可用自定义错误码如errmsg.ERROR_VALIDATE
		c.JSON(http.StatusOK, gin.H{
			"status":  code,
			"message": msg,
		})
		return
	}

	code = model.CheckUser(data.Username)
	if code == errmsg.SUCCSE {
		model.CreateUser(&data)
	}
	if code == errmsg.ERROR_USERNAME_USED {
		code = errmsg.ERROR_USERNAME_USED
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  code,
		"data":    data,
		"message": errmsg.GetErrMsg(code),
	})
}

//查询单个用户

// 查询用户列表
func GetUsers(c *gin.Context) {
	pageSize, _ := strconv.Atoi(c.Query("pageSize"))
	pageNum, _ := strconv.Atoi(c.Query("pageNum"))

	//if pageSize == 0 {
	//	pageSize = -1
	//}
	if pageNum == 0 {
		pageNum = 1
	}
	data, total := model.GetUsers(pageSize, pageNum)
	code = errmsg.SUCCSE
	c.JSON(http.StatusOK, gin.H{
		"status":  code,
		"data":    data,
		"total":   total,
		"message": errmsg.GetErrMsg(code),
	})
}

// 修改用户
func EditUser(c *gin.Context) {
	var data model.User
	id, _ := strconv.Atoi(c.Param("id"))
	_ = c.ShouldBindJSON(&data) //将HTTP请求体中的JSON数据解析并绑定到指定结构体变量data上
	code = model.CheckUser(data.Username)
	if code == errmsg.SUCCSE {
		model.EditUser(id, &data)
	}
	if code == errmsg.ERROR_USERNAME_USED {
		c.Abort()
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  code,
		"data":    data,
		"message": errmsg.GetErrMsg(code),
	})
}

// 删除用户(软删除)
func DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	code = model.DeleteUser(id)
	c.JSON(http.StatusOK, gin.H{
		"status":  code,
		"message": errmsg.GetErrMsg(code),
	})
}
