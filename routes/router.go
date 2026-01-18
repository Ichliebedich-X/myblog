package routes

import (
	v1 "my_blog/api/v1"
	"my_blog/middleware"
	"my_blog/utils"

	"github.com/gin-gonic/gin"
)

func InitRouter() {
	//是在 Gin 框架中设置运行模式的常见写法，通常用于根据配置动态切换开发环境（debug）和生产环境（release）
	gin.SetMode(utils.AppMode)

	//r := gin.Default() //默认路由引擎，自带两个中间件
	r := gin.New() //初始化一个不包含任何中间件的纯净路由引擎，返回一个路由引擎实例
	r.Use(middleware.Logger())
	//gin.Recovery()中间件的作用是捕获请求处理链中的panic，恢复程序执行，返回统一的错误响应
	r.Use(gin.Recovery())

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
		router.GET("users/info/:id", v1.GetUserInfo)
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
