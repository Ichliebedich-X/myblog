package model

//入口文件：来配置数据库连接参数
import (
	"fmt"
	"my_blog/utils"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 声明全局堡垒参数
var db *gorm.DB
var err error

func InitDb() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", utils.DbUser, utils.DbPassWord, utils.DbHost, utils.DbPort, utils.DbName)
	//这里和视频中有所区分
	//&gorm.Config{} 作用：配置 GORM 的全局行为（可选参数，不填则使用默认配置）
	//可自定义日志模式、命名策略、连接池等
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true, // 可选：关闭默认事务，提升性能
		NamingStrategy:         nil,  // 配合SingularTable使用
	})
	if err != nil {
		fmt.Println("连接数据库失败：", err)
		return
	}
	//数据迁移
	//用于根据 Go 结构体（模型）的定义，自动在数据库中创建或更新对应的表结构。
	db.AutoMigrate(&User{}, &Article{}, &Category{})

	// 先获取底层sqlDB并检查错误
	//注意：db.DB() 方法的返回值是 (*sql.DB, error)，就是go标准底层数据库连接管理对象
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println("获取连接池失败: %w", err)
		return
	}

	// 配置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(10 * time.Second)
	//sqlDB.Close()
}
