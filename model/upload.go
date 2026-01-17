//package model
//
//import (
//	"context"
//	"fmt"
//	"io"
//	"mime/multipart"
//	"my_blog/utils"
//	"my_blog/utils/errmsg"
//	"os"
//	"strings"
//
//	"github.com/qiniu/go-sdk/v7/auth/qbox"
//	"github.com/qiniu/go-sdk/v7/storage"
//)
//
//var AccessKey = utils.AccessKey
//var SecretKey = utils.SecretKey
//var Bucket = utils.Bucket
//var ImgUrl = utils.QiniuSever
//
//func UploadFile(file multipart.File, fileSize int64) (string, int) {
//	// 重置文件指针到开头
//	if _, err := file.Seek(0, io.SeekStart); err != nil {
//		return "", errmsg.ERROR
//	}
//
//	// 创建临时文件保存multipart.File内容
//	tempFile, err := os.CreateTemp("", "upload-*.tmp")
//	if err != nil {
//		fmt.Printf("创建临时文件失败: %v\n", err)
//		return "", errmsg.ERROR
//	}
//	defer os.Remove(tempFile.Name()) // 确保临时文件会被删除
//
//	// 将multipart.File内容复制到临时文件
//	if _, err := io.Copy(tempFile, file); err != nil {
//		fmt.Printf("复制文件内容失败: %v\n", err)
//		return "", errmsg.ERROR
//	}
//	tempFile.Close()
//
//	putPolicy := storage.PutPolicy{
//		Scope:   Bucket,
//		Expires: 3600,
//	}
//	mac := qbox.NewMac(AccessKey, SecretKey)
//	upToken := putPolicy.UploadToken(mac)
//
//	cfg := storage.Config{
//		UseCdnDomains: false,
//		UseHTTPS:      false,
//	}
//	region, err := storage.GetRegion(AccessKey, Bucket)
//	if err != nil {
//		fmt.Printf("自动获取区域失败，使用默认华北区域: %v\n", err)
//		cfg.Zone = &storage.ZoneHuabei
//	} else {
//		cfg.Zone = region
//	}
//
//	putExtra := storage.PutExtra{}
//	formUploader := storage.NewFormUploader(&cfg)
//	ret := storage.PutRet{}
//
//	// 使用临时文件路径作为参数，匹配SDK要求
//	err = formUploader.PutFileWithoutKey(context.Background(), &ret, upToken, tempFile.Name(), &putExtra)
//	if err != nil {
//		fmt.Printf("上传错误详情: %v\n", err)
//		return "", errmsg.ERROR
//	}
//
//	url := strings.TrimSuffix(ImgUrl, "/") + "/" + ret.Key
//	return url, errmsg.SUCCSE
//}

package model

import (
	"context"
	"io"
	"mime/multipart"
	"my_blog/utils"
	"my_blog/utils/errmsg"

	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
)

// 从配置文件读取七牛云配置
var (
	AccessKey = utils.AccessKey
	SecretKey = utils.SecretKey
	Bucket    = utils.Bucket
	ImgUrl    = utils.QiniuSever
)

// UploadFile 七牛云文件上传
func UploadFile(file multipart.File, fileSize int64) (string, int) {
	// 1. 基础校验：配置不能为空
	if AccessKey == "" || SecretKey == "" || Bucket == "" || ImgUrl == "" {
		return "", errmsg.ERROR
	}

	// 2. 重置文件指针到开头，保证读取完整文件
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", errmsg.ERROR
	}
	defer file.Close() // 关闭文件流，避免句柄泄漏

	// 3. 生成上传凭证
	putPolicy := storage.PutPolicy{
		Scope: Bucket,
	}
	mac := qbox.NewMac(AccessKey, SecretKey)
	upToken := putPolicy.UploadToken(mac)

	// 4. 配置存储区域
	cfg := storage.Config{
		UseCdnDomains: false,
		UseHTTPS:      false,
	}
	region, err := storage.GetRegion(AccessKey, Bucket)
	if err != nil {
		cfg.Zone = &storage.ZoneHuabei // 华北区域
	} else {
		cfg.Zone = region // 注意：传指针
	}

	// 5. 初始化上传器
	formUploader := storage.NewFormUploader(&cfg)
	putExtra := storage.PutExtra{}
	ret := storage.PutRet{}

	// 6. 执行上传（key为空，自动生成文件名）
	key := ""
	err = formUploader.Put(
		context.Background(),
		&ret,
		upToken,
		key,
		file,
		fileSize,
		&putExtra,
	)
	if err != nil {
		return "", errmsg.ERROR
	}

	// 7. 拼接访问URL
	url := ImgUrl + "/" + ret.Key
	return url, errmsg.SUCCSE
}
