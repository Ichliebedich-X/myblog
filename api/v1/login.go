package v1

import (
	"my_blog/middleware"
	"my_blog/model"
	"my_blog/utils/errmsg"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var data model.User
	_ = c.ShouldBind(&data)
	var token string
	var code int

	code = model.CheckLogin(data.Username, data.Password)

	if code == errmsg.SUCCSE {
		token, code = middleware.SetToken(data.Username)
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    errmsg.SUCCSE,
		"message": errmsg.GetErrMsg(code),
		"token":   token,
	})
}
