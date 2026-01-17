package routes

import (
	v1 "my_blog/api/v1"
	"my_blog/middleware"
	"my_blog/utils"

	"github.com/gin-gonic/gin"
)

func InitRouter() {
	gin.SetMode(utils.AppMode)
	r := gin.Default()

	auth := r.Group("/api/v1")
	auth.Use(middleware.JwtToken())
	{
		//用户模块的路由接口
		auth.PUT("user/:id", v1.EditUser)
		auth.DELETE("user/:id", v1.DeleteUser)
		//分类模块的路由接口
		auth.POST("category/add", v1.AddCategory)
		auth.PUT("category/:id", v1.EditCate)
		auth.DELETE("category/:id", v1.DeleteCate)
		//文章模块的路由接口
		auth.POST("article/add", v1.AddArticle)
		auth.PUT("article/:id", v1.EditArt)
		auth.DELETE("article/:id", v1.DeleteArt)
		//上传文件模块的路由接口
		auth.POST("upload", v1.UpLoad)
	}

	router := r.Group("api/v1")
	{
		//用户模块的路由接口
		router.POST("user/add", v1.AddUser)
		router.GET("users", v1.GetUsers)
		//分类模块的路由接口
		router.GET("category", v1.GetCate)
		//文章模块的路由接口
		router.GET("article", v1.GetArt)               //查询文章列表
		router.GET("article/list/:cid", v1.GetCateArt) //查询某分类下全部文章
		router.GET("article/info/:id", v1.GetArtInfo)  //查询单个文章信息
		//login模块路由接口
		router.POST("login", v1.Login)
	}

	/*	routerV1 := r.Group("api/v1")
		{
			//用户模块的路由接口
			routerV1.POST("user/add", v1.AddUser)
			routerV1.GET("users", v1.GetUsers)
			routerV1.PUT("user/:id", v1.EditUser)
			routerV1.DELETE("user/:id", v1.DeleteUser)

			//分类模块的路由接口
			routerV1.POST("category/add", v1.AddCategory)
			routerV1.GET("category", v1.GetCate)
			routerV1.PUT("category/:id", v1.EditCate)
			routerV1.DELETE("category/:id", v1.DeleteCate)

			//文章模块的路由接口
			routerV1.POST("article/add", v1.AddArticle)
			routerV1.GET("article", v1.GetArt)               //查询文章列表
			routerV1.GET("article/list/:cid", v1.GetCateArt) //查询某分类下全部文章
			routerV1.GET("article/info/:id", v1.GetArtInfo)  //查询单个文章信息
			routerV1.PUT("article/:id", v1.EditArt)
			routerV1.DELETE("article/:id", v1.DeleteArt)
		}
	*/

	_ = r.Run(utils.HttpPort)
}
