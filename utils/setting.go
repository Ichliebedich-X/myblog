package utils

import (
	"fmt"

	"gopkg.in/ini.v1"
)

// 数据处理
// 引入变量
var (
	AppMode  string
	HttpPort string
	JwtKey   string

	Db         string
	DbHost     string
	DbPort     string
	DbUser     string
	DbPassWord string
	DbName     string

	AccessKey  string
	SecretKey  string
	Bucket     string
	QiniuSever string
)

// 初始化
func init() {
	file, err := ini.Load("config/config.ini") //load方法返回file指针和nil类型(结构体)
	if err != nil {
		fmt.Println("配置文件读取错误，请检查文件路径：", err)
	}
	LoadServer(file)
	LoadData(file)
	loadQiNiu(file)
}

// 创建结构体
func LoadServer(file *ini.File) {
	AppMode = file.Section("server").Key("AppMode").MustString("debug")
	HttpPort = file.Section("server").Key("HttpPort").MustString(":3000")
	JwtKey = file.Section("server").Key("JwtKey").MustString("12sdi2vh274h")
}

func LoadData(file *ini.File) {
	Db = file.Section("database").Key("Db").MustString("debug")
	DbHost = file.Section("database").Key("DbHost").MustString("localhost")
	DbPort = file.Section("database").Key("DbPort").MustString("8088")
	DbUser = file.Section("database").Key("DbUser").MustString("MyBlog")
	DbPassWord = file.Section("database").Key("DbPassWord").MustString("123456")
	DbName = file.Section("database").Key("DbName").MustString("MyBlog")
}

func loadQiNiu(file *ini.File) {
	AccessKey = file.Section("qiNiu").Key("AccessKey").String()
	SecretKey = file.Section("qiNiu").Key("SecretKey").String()
	Bucket = file.Section("qiNiu").Key("Bucket").String()
	QiniuSever = file.Section("qiNiu").Key("QiniuSever").String()
}
