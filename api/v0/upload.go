package v0

import (
	"context"       // 标准库：上下文管理
	"encoding/json" // 标准库：JSON编解码
	"fmt"           // 标准库：格式化输出
	"io"            // 标准库：IO操作
	"os"            // 标准库：操作系统接口
	"path"          // 标准库：路径操作
	"strconv"       // 标准库：字符串转换
	"sync"          // 标准库：并发同步
	"time"          // 标准库：时间处理

	"github.com/gin-gonic/gin"                       // 第三方库：Gin Web框架
	"github.com/qinguoyi/osproxy/app/models"         // 项目内部：数据模型
	"github.com/qinguoyi/osproxy/app/pkg/base"       // 项目内部：基础工具（签名验证等）
	"github.com/qinguoyi/osproxy/app/pkg/repo"       // 项目内部：数据访问层
	"github.com/qinguoyi/osproxy/app/pkg/storage"    // 项目内部：存储适配器
	"github.com/qinguoyi/osproxy/app/pkg/thirdparty" // 项目内部：第三方服务代理
	"github.com/qinguoyi/osproxy/app/pkg/utils"      // 项目内部：工具函数
	"github.com/qinguoyi/osproxy/app/pkg/web"        // 项目内部：Web响应工具
	"github.com/qinguoyi/osproxy/bootstrap"          // 项目内部：启动器
	"github.com/qinguoyi/osproxy/bootstrap/plugins"  // 项目内部：插件系统
	"go.uber.org/zap"                                // 第三方库：结构化日志
)

/*
文件上传功能模块
该模块提供三种文件上传方式：
1. 单文件上传：UploadSingleHandler - 适用于小文件的一次性上传
2. 分片上传：UploadMultiPartHandler - 适用于大文件的分片上传
3. 分片合并：UploadMergeHandler - 将多个分片合并为完整文件

设计特点：
- 安全性：使用签名验证防止未授权上传
- 可靠性：支持MD5校验确保文件完整性
- 扩展性：支持多种存储后端（本地、云存储）
- 性能：分片上传提高大文件传输效率
*/

// UploadSingleHandler 处理单个文件上传请求
//
// 功能说明：
// 1. 验证上传权限（签名验证）
// 2. 校验文件完整性（MD5验证）
// 3. 将文件保存到指定存储后端
// 4. 更新数据库记录文件信息
//
// 安全机制：
// - 签名验证：防止未授权上传
// - 时间有效性：防止重放攻击
// - MD5校验：确保文件完整性
// - UID唯一性：防止文件冲突
//
// 上传流程：
// 1. 解析并验证请求参数
// 2. 校验上传权限和签名
// 3. 获取上传的文件内容
// 4. 验证文件MD5值
// 5. 保存文件到存储后端
// 6. 更新数据库记录
//
// 错误处理：
// - 参数错误：返回400状态码
// - 权限错误：返回403状态码
// - 文件错误：返回500状态码
//
// @Summary      上传单个文件
// @Description  上传单个文件到指定存储后端，支持MD5校验和签名验证
// @Tags         上传
// @Accept       multipart/form-data
// @Param        file       formData  file    true  "上传的文件"
// @Param        uid        query     string  true  "文件唯一标识符"
// @Param        md5        query     string  true  "文件MD5值，用于完整性校验"
// @Param        date       query     string  true  "链接生成时间戳"
// @Param        expire     query     string  true  "链接过期时间（秒）"
// @Param        signature  query     string  true  "请求签名，用于权限验证"
// @Produce      application/json
// @Success      200  {object}  web.Response "上传成功"
// @Failure      400  {object}  web.Response "参数错误"
// @Failure      403  {object}  web.Response "签名验证失败"
// @Failure      500  {object}  web.Response "服务器内部错误"
// @Router       /api/storage/v0/upload [put]
func UploadSingleHandler(c *gin.Context) {
	// 第一步：解析请求参数
	// 从URL查询参数中获取上传所需的各项参数
	uidStr := c.Query("uid")          // 文件唯一标识符
	md5 := c.Query("md5")             // 文件MD5值，用于完整性验证
	date := c.Query("date")           // 链接生成时间，用于防重放攻击
	expireStr := c.Query("expire")    // 过期时间，控制链接有效期
	signature := c.Query("signature") // 请求签名，用于权限验证

	// 第二步：验证参数有效性
	// 检查UID格式、时间有效性等基础参数
	uid, err, errorInfo := base.CheckValid(uidStr, date, expireStr)
	if err != nil {
		// 参数格式错误或已过期，返回400错误
		web.ParamsError(c, errorInfo)
		return
	}

	// 第三步：验证上传权限
	// 使用签名验证机制确保请求来自授权客户端
	if !base.CheckUploadSignature(date, expireStr, signature) {
		// 签名验证失败，可能是未授权访问或参数被篡改
		web.ParamsError(c, "签名校验失败")
		return
	}

	// 第四步：获取上传的文件
	// 从multipart/form-data请求中解析文件数据
	file, err := c.FormFile("file")
	if err != nil {
		// 文件解析失败，可能是请求格式错误或文件损坏
		web.ParamsError(c, fmt.Sprintf("解析文件参数失败，详情：%s", err))
		return
	}

	// 第五步：验证上传记录存在性
	// 检查数据库中是否存在对应的上传任务记录
	lgDB := new(plugins.LangGoDB).Use("default").NewDB()
	metaData, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
	if err != nil {
		// 记录不存在，说明UID无效或上传任务已被删除
		web.NotFoundResource(c, "当前上传链接无效，uid不存在")
		return
	}

	// 第六步：准备本地存储目录
	// 为文件上传创建临时存储目录（如果使用本地存储）
	dirName := path.Join(utils.LocalStore, uidStr)

	// 第七步：检查文件是否已上传（去重优化）
	// 通过MD5值查询是否已有相同文件上传，避免重复存储
	resumeInfo, err := repo.NewMetaDataInfoRepo().GetResumeByMd5(lgDB, []string{md5})
	if err != nil {
		// 数据库查询失败，记录错误日志
		lgLogger.WithContext(c).Error("查询文件是否已上传失败")
		web.InternalError(c, "")
		return
	}

	// 如果文件已存在，直接复用已上传的文件信息
	if len(resumeInfo) != 0 {
		// 更新当前上传记录，指向已存在的文件
		// 这是一个重要的去重优化，避免存储相同内容的文件
		now := time.Now()
		if err := repo.NewMetaDataInfoRepo().Updates(lgDB, uid, map[string]interface{}{
			"bucket":       resumeInfo[0].Bucket,      // 存储桶名称
			"storage_name": resumeInfo[0].StorageName, // 存储文件名
			"address":      resumeInfo[0].Address,     // 存储地址
			"md5":          md5,                       // 文件MD5值
			"storage_size": resumeInfo[0].StorageSize, // 文件大小
			"multi_part":   false,                     // 非分片上传
			"status":       1,                         // 状态：上传完成
			"updated_at":   &now,                      // 更新时间
			"content_type": resumeInfo[0].ContentType, // 文件MIME类型
		}); err != nil {
			// 数据库更新失败，记录错误日志
			lgLogger.WithContext(c).Error("上传完更新数据失败")
			web.InternalError(c, "上传完更新数据失败")
			return
		}

		// 清理临时目录（如果存在）
		if err := os.RemoveAll(dirName); err != nil {
			// 目录删除失败，记录错误但不影响主流程
			lgLogger.WithContext(c).Error(fmt.Sprintf("删除目录失败，详情%s", err.Error()))
			web.InternalError(c, fmt.Sprintf("删除目录失败，详情%s", err.Error()))
			return
		}

		// 将元数据写入Redis缓存，提高后续访问性能
		lgRedis := new(plugins.LangGoRedis).NewRedis()
		metaCache, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
		if err != nil {
			// 查询最新数据失败，记录错误
			lgLogger.WithContext(c).Error("上传数据，查询数据元信息失败")
			web.InternalError(c, "内部异常")
			return
		}

		// 序列化元数据为JSON格式
		b, err := json.Marshal(metaCache)
		if err != nil {
			// JSON序列化失败，记录警告但不影响主流程
			lgLogger.WithContext(c).Warn("上传数据，写入redis失败")
		}

		// 将元数据存入Redis，设置5分钟过期时间
		lgRedis.SetNX(context.Background(), fmt.Sprintf("%s-meta", uidStr), b, 5*60*time.Second)

		// 返回上传成功响应
		web.Success(c, "")
		return
	}

	// 第八步：检查文件是否在本地服务器上
	// 在分布式环境中，文件可能存储在不同的服务器节点上
	if _, err := os.Stat(dirName); os.IsNotExist(err) {
		// 文件不在本地，需要在集群中查找正确的存储节点并转发请求

		// 8.1 发现集群中的其他服务节点
		serviceList, err := base.NewServiceRegister().Discovery()
		if err != nil || serviceList == nil {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}

		// 8.2 并发查询各个节点，找到存储该文件的节点
		var wg sync.WaitGroup
		var ipList []string
		ipChan := make(chan string, len(serviceList)) // 缓冲通道，避免阻塞

		// 对每个服务节点并发发起查询请求
		for _, service := range serviceList {
			wg.Add(1)
			go func(ip string, port string, ipChan chan string, wg *sync.WaitGroup) {
				defer wg.Done()
				// 向指定节点查询文件位置
				res, err := thirdparty.NewStorageService().Locate(utils.Scheme, ip, port, uidStr)
				if err != nil {
					fmt.Print(err.Error())
					return
				}
				ipChan <- res
			}(service.IP, service.Port, ipChan, &wg)
		}
		wg.Wait()
		close(ipChan)
		for re := range ipChan {
			ipList = append(ipList, re)
		}
		if len(ipList) == 0 {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}
		proxyIP := ipList[0]
		_, _, _, err = thirdparty.NewStorageService().UploadForward(c, utils.Scheme, proxyIP,
			bootstrap.NewConfig("").App.Port, uidStr, true)
		if err != nil {
			lgLogger.WithContext(c).Error("上传单文件，转发失败")
			web.InternalError(c, err.Error())
			return
		}
		web.Success(c, "")
		return
	}
	// 在本地
	fileName := path.Join(utils.LocalStore, uidStr, metaData.StorageName)
	out, err := os.Create(fileName)
	if err != nil {
		lgLogger.WithContext(c).Error("本地创建文件失败")
		web.InternalError(c, "本地创建文件失败")
		return
	}
	src, err := file.Open()
	if err != nil {
		lgLogger.WithContext(c).Error("打开本地文件失败")
		web.InternalError(c, "打开本地文件失败")
		return
	}
	if _, err = io.Copy(out, src); err != nil {
		lgLogger.WithContext(c).Error("请求数据存储到文件失败")
		web.InternalError(c, "请求数据存储到文件失败")
		return
	}
	// 校验md5
	md5Str, err := base.CalculateFileMd5(fileName)
	if err != nil {
		lgLogger.WithContext(c).Error(fmt.Sprintf("生成md5失败，详情%s", err.Error()))
		web.InternalError(c, err.Error())
		return
	}
	if md5Str != md5 {
		web.ParamsError(c, fmt.Sprintf("校验md5失败，计算结果:%s, 参数:%s", md5Str, md5))
		return
	}
	// 上传到minio
	contentType, err := base.DetectContentType(fileName)
	if err != nil {
		lgLogger.WithContext(c).Error("判断文件content-type失败")
		web.InternalError(c, "判断文件content-type失败")
		return
	}
	if err := storage.NewStorage().Storage.PutObject(metaData.Bucket, metaData.StorageName, fileName, contentType); err != nil {
		lgLogger.WithContext(c).Error("上传到minio失败")
		web.InternalError(c, "上传到minio失败")
		return
	}
	// 更新元数据
	now := time.Now()
	fileInfo, _ := os.Stat(fileName)
	if err := repo.NewMetaDataInfoRepo().Updates(lgDB, metaData.UID, map[string]interface{}{
		"md5":          md5Str,
		"storage_size": fileInfo.Size(),
		"multi_part":   false,
		"status":       1,
		"updated_at":   &now,
		"content_type": contentType,
	}); err != nil {
		lgLogger.WithContext(c).Error("上传完更新数据失败")
		web.InternalError(c, "上传完更新数据失败")
		return
	}
	_, _ = out.Close(), src.Close()

	if err := os.RemoveAll(dirName); err != nil {
		lgLogger.WithContext(c).Error(fmt.Sprintf("删除目录失败，详情%s", err.Error()))
		web.InternalError(c, fmt.Sprintf("删除目录失败，详情%s", err.Error()))
		return
	}

	// 首次写入redis 元数据
	lgRedis := new(plugins.LangGoRedis).NewRedis()
	metaCache, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
	if err != nil {
		lgLogger.WithContext(c).Error("上传数据，查询数据元信息失败")
		web.InternalError(c, "内部异常")
		return
	}
	b, err := json.Marshal(metaCache)
	if err != nil {
		lgLogger.WithContext(c).Warn("上传数据，写入redis失败")
	}
	lgRedis.SetNX(context.Background(), fmt.Sprintf("%s-meta", uidStr), b, 5*60*time.Second)

	web.Success(c, "")
	return
}

// UploadMultiPartHandler    上传分片文件
//
//	@Summary      上传分片文件
//	@Description  上传分片文件
//	@Tags         上传
//	@Accept       multipart/form-data
//	@Param        file       formData  file    true  "上传的文件"
//	@Param        uid        query     string  true  "文件uid"
//	@Param        md5        query     string  true  "md5"
//	@Param        chunkNum   query     string  true  "当前分片id"
//	@Param        date       query     string  true  "链接生成时间"
//	@Param        expire     query     string  true  "过期时间"
//	@Param        signature  query     string  true  "签名"
//	@Produce      application/json
//	@Success      200  {object}  web.Response
//	@Router       /api/storage/v0/upload/multi [put]
func UploadMultiPartHandler(c *gin.Context) {
	uidStr := c.Query("uid")
	md5 := c.Query("md5")
	chunkNumStr := c.Query("chunkNum")
	date := c.Query("date")
	expireStr := c.Query("expire")
	signature := c.Query("signature")

	uid, err, errorInfo := base.CheckValid(uidStr, date, expireStr)
	if err != nil {
		web.ParamsError(c, errorInfo)
		return
	}

	chunkNum, err := strconv.ParseInt(chunkNumStr, 10, 64)
	if err != nil {
		web.ParamsError(c, errorInfo)
		return
	}

	if !base.CheckUploadSignature(date, expireStr, signature) {
		web.ParamsError(c, "签名校验失败")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		web.ParamsError(c, fmt.Sprintf("解析文件参数失败，详情：%s", err))
		return
	}

	// 判断记录是否存在
	lgDB := new(plugins.LangGoDB).Use("default").NewDB()
	metaData, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
	if err != nil {
		web.NotFoundResource(c, "当前上传链接无效，uid不存在")
		return
	}
	// 判断当前分片是否已上传
	var lgRedis = new(plugins.LangGoRedis).NewRedis()
	ctx := context.Background()
	createLock := base.NewRedisLock(&ctx, lgRedis, fmt.Sprintf("multi-part-%d-%d-%s", uid, chunkNum, md5))
	if flag, err := createLock.Acquire(); err != nil || !flag {
		lgLogger.WithContext(c).Error("上传多文件抢锁失败")
		web.InternalError(c, "上传多文件抢锁失败")
		return
	}
	partInfo, err := repo.NewMultiPartInfoRepo().GetPartInfo(lgDB, uid, chunkNum, md5)
	if err != nil {
		lgLogger.WithContext(c).Error("多文件上传，查询分片信息失败")
		web.InternalError(c, "内部异常")
		return
	}
	if len(partInfo) != 0 {
		web.Success(c, "")
		return
	}
	_, _ = createLock.Release()

	// 判断是否在本地
	dirName := path.Join(utils.LocalStore, uidStr)
	if _, err := os.Stat(dirName); os.IsNotExist(err) {
		// 不在本地，询问集群内其他服务并转发
		serviceList, err := base.NewServiceRegister().Discovery()
		if err != nil || serviceList == nil {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}
		var wg sync.WaitGroup
		var ipList []string
		ipChan := make(chan string, len(serviceList))
		for _, service := range serviceList {
			wg.Add(1)
			go func(ip string, port string, ipChan chan string, wg *sync.WaitGroup) {
				defer wg.Done()
				res, err := thirdparty.NewStorageService().Locate(utils.Scheme, ip, port, uidStr)
				if err != nil {
					fmt.Print(err.Error())
					return
				}
				ipChan <- res
			}(service.IP, service.Port, ipChan, &wg)
		}
		wg.Wait()
		close(ipChan)
		for re := range ipChan {
			ipList = append(ipList, re)
		}
		if len(ipList) == 0 {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}
		proxyIP := ipList[0]
		_, _, _, err = thirdparty.NewStorageService().UploadForward(c, utils.Scheme, proxyIP,
			bootstrap.NewConfig("").App.Port, uidStr, false)
		if err != nil {
			lgLogger.WithContext(c).Error("多文件上传，转发失败")
			web.InternalError(c, err.Error())
			return
		}
		web.Success(c, "")
		return
	}

	// 在本地
	fileName := path.Join(utils.LocalStore, uidStr, fmt.Sprintf("%d_%d", uid, chunkNum))
	out, err := os.Create(fileName)
	if err != nil {
		lgLogger.WithContext(c).Error("本地创建文件失败")
		web.InternalError(c, "本地创建文件失败")
		return
	}
	defer func(out *os.File) {
		_ = out.Close()
	}(out)
	src, err := file.Open()
	if err != nil {
		lgLogger.WithContext(c).Error("打开本地文件失败")
		web.InternalError(c, "打开本地文件失败")
		return
	}
	if _, err = io.Copy(out, src); err != nil {
		lgLogger.WithContext(c).Error("请求数据存储到文件失败")
		web.InternalError(c, "请求数据存储到文件失败")
		return
	}
	// 校验md5
	md5Str, err := base.CalculateFileMd5(fileName)
	if err != nil {
		lgLogger.WithContext(c).Error(fmt.Sprintf("生成md5失败，详情%s", err.Error()))
		web.InternalError(c, err.Error())
		return
	}
	if md5Str != md5 {
		lgLogger.WithContext(c).Error(fmt.Sprintf("校验md5失败，计算结果:%s, 参数:%s", md5Str, md5))
		web.ParamsError(c, fmt.Sprintf("校验md5失败，计算结果:%s, 参数:%s", md5Str, md5))
		return
	}
	// 上传到minio
	contentType := "application/octet-stream"
	if err := storage.NewStorage().Storage.PutObject(metaData.Bucket, fmt.Sprintf("%d_%d", uid, chunkNum),
		fileName, contentType); err != nil {
		lgLogger.WithContext(c).Error("上传到minio失败")
		web.InternalError(c, "上传到minio失败")
		return
	}

	// 创建元数据
	now := time.Now()
	fileInfo, _ := os.Stat(fileName)
	if err := repo.NewMultiPartInfoRepo().Create(lgDB, &models.MultiPartInfo{
		StorageUid:   uid,
		ChunkNum:     int(chunkNum),
		Bucket:       metaData.Bucket,
		StorageName:  fmt.Sprintf("%d_%d", uid, chunkNum),
		StorageSize:  fileInfo.Size(),
		PartFileName: fmt.Sprintf("%d_%d", uid, chunkNum),
		PartMd5:      md5Str,
		Status:       1,
		CreatedAt:    &now,
		UpdatedAt:    &now,
	}); err != nil {
		lgLogger.WithContext(c).Error("上传完更新数据失败")
		web.InternalError(c, "上传完更新数据失败")
		return
	}
	web.Success(c, "")
	return
}

// UploadMergeHandler     合并分片文件
//
//	@Summary      合并分片文件
//	@Description  合并分片文件
//	@Tags         上传
//	@Accept       multipart/form-data
//	@Param        uid        query  string  true  "文件uid"
//	@Param        md5        query  string  true  "md5"
//	@Param        num        query  string  true  "总分片数量"
//	@Param        size       query  string  true  "文件总大小"
//	@Param        date       query  string  true  "链接生成时间"
//	@Param        expire     query  string  true  "过期时间"
//	@Param        signature  query  string  true  "签名"
//	@Produce      application/json
//	@Success      200  {object}  web.Response
//	@Router       /api/storage/v0/upload/merge [put]
func UploadMergeHandler(c *gin.Context) {
	uidStr := c.Query("uid")
	md5 := c.Query("md5")
	numStr := c.Query("num")
	size := c.Query("size")
	date := c.Query("date")
	expireStr := c.Query("expire")
	signature := c.Query("signature")

	uid, err, errorInfo := base.CheckValid(uidStr, date, expireStr)
	if err != nil {
		web.ParamsError(c, errorInfo)
		return
	}

	num, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		web.ParamsError(c, errorInfo)
		return
	}

	if !base.CheckUploadSignature(date, expireStr, signature) {
		web.ParamsError(c, "签名校验失败")
		return
	}

	// 判断记录是否存在
	lgDB := new(plugins.LangGoDB).Use("default").NewDB()
	metaData, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
	if err != nil {
		web.NotFoundResource(c, "当前合并链接无效，uid不存在")
		return
	}

	// 判断分片数量是否一致
	var multiPartInfoList []models.MultiPartInfo
	if err := lgDB.Model(&models.MultiPartInfo{}).Where(
		"storage_uid = ? and status = ?", uid, 1).Order("chunk_num ASC").Find(&multiPartInfoList).Error; err != nil {
		lgLogger.WithContext(c).Error("查询分片数据失败")
		web.InternalError(c, "查询分片数据失败")
		return
	}

	if num != int64(len(multiPartInfoList)) {
		// 创建脏数据删除任务
		msg := models.MergeInfo{
			StorageUid: uid,
			ChunkSum:   num,
		}
		b, err := json.Marshal(msg)
		if err != nil {
			lgLogger.WithContext(c).Error("消息struct转成json字符串失败", zap.Any("err", err.Error()))
			web.InternalError(c, "分片数量和整体数量不一致，创建删除任务失败")
			return
		}
		newModelTask := models.TaskInfo{
			Status:    utils.TaskStatusUndo,
			TaskType:  utils.TaskPartDelete,
			ExtraData: string(b),
		}
		if err := repo.NewTaskRepo().Create(lgDB, &newModelTask); err != nil {
			lgLogger.WithContext(c).Error("分片数量和整体数量不一致，创建删除任务失败", zap.Any("err", err.Error()))
			web.InternalError(c, "分片数量和整体数量不一致，创建删除任务失败")
			return
		}
		web.ParamsError(c, "分片数量和整体数量不一致")
		return
	}

	// 判断是否在本地
	dirName := path.Join(utils.LocalStore, uidStr)
	if _, err := os.Stat(dirName); os.IsNotExist(err) {
		// 不在本地，询问集群内其他服务并转发
		serviceList, err := base.NewServiceRegister().Discovery()
		if err != nil || serviceList == nil {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}
		var wg sync.WaitGroup
		var ipList []string
		ipChan := make(chan string, len(serviceList))
		for _, service := range serviceList {
			wg.Add(1)
			go func(ip string, port string, ipChan chan string, wg *sync.WaitGroup) {
				defer wg.Done()
				res, err := thirdparty.NewStorageService().Locate(utils.Scheme, ip, port, uidStr)
				if err != nil {
					return
				}
				ipChan <- res
			}(service.IP, service.Port, ipChan, &wg)
		}
		wg.Wait()
		close(ipChan)
		for re := range ipChan {
			ipList = append(ipList, re)
		}
		if len(ipList) == 0 {
			lgLogger.WithContext(c).Error("发现其他服务失败")
			web.InternalError(c, "发现其他服务失败")
			return
		}
		proxyIP := ipList[0]
		_, _, _, err = thirdparty.NewStorageService().MergeForward(c, utils.Scheme, proxyIP,
			bootstrap.NewConfig("").App.Port, uidStr)
		if err != nil {
			lgLogger.WithContext(c).Error("合并文件，转发失败")
			web.InternalError(c, err.Error())
			return
		}
		web.Success(c, "")
		return
	}
	// 获取文件的content-type
	firstPart := multiPartInfoList[0]
	partName := path.Join(utils.LocalStore, fmt.Sprintf("%d", uid), firstPart.PartFileName)
	contentType, err := base.DetectContentType(partName)
	if err != nil {
		lgLogger.WithContext(c).Error("判断文件content-type失败")
		web.InternalError(c, "判断文件content-type失败")
		return
	}

	// 更新metadata的数据
	now := time.Now()
	if err := repo.NewMetaDataInfoRepo().Updates(lgDB, metaData.UID, map[string]interface{}{
		"part_num":     int(num),
		"md5":          md5,
		"storage_size": size,
		"multi_part":   true,
		"status":       1,
		"updated_at":   &now,
		"content_type": contentType,
	}); err != nil {
		lgLogger.WithContext(c).Error("上传完更新数据失败")
		web.InternalError(c, "上传完更新数据失败")
		return
	}
	// 创建合并任务
	msg := models.MergeInfo{
		StorageUid: uid,
		ChunkSum:   num,
	}
	b, err := json.Marshal(msg)
	if err != nil {
		lgLogger.WithContext(c).Error("消息struct转成json字符串失败", zap.Any("err", err.Error()))
		web.InternalError(c, "创建合并任务失败")
		return
	}
	newModelTask := models.TaskInfo{
		Status:    utils.TaskStatusUndo,
		TaskType:  utils.TaskPartMerge,
		ExtraData: string(b),
	}
	if err := repo.NewTaskRepo().Create(lgDB, &newModelTask); err != nil {
		lgLogger.WithContext(c).Error("创建合并任务失败", zap.Any("err", err.Error()))
		web.InternalError(c, "创建合并任务失败")
		return
	}

	// 首次写入redis 元数据和分片信息
	lgRedis := new(plugins.LangGoRedis).NewRedis()
	metaCache, err := repo.NewMetaDataInfoRepo().GetByUid(lgDB, uid)
	if err != nil {
		lgLogger.WithContext(c).Error("上传数据，查询数据元信息失败")
		web.InternalError(c, "内部异常")
		return
	}
	b, err = json.Marshal(metaCache)
	if err != nil {
		lgLogger.WithContext(c).Warn("上传数据，写入redis失败")
	}
	lgRedis.SetNX(context.Background(), fmt.Sprintf("%s-meta", uidStr), b, 5*60*time.Second)

	var multiPartInfoListCache []models.MultiPartInfo
	if err := lgDB.Model(&models.MultiPartInfo{}).Where(
		"storage_uid = ? and status = ?", uid, 1).Order("chunk_num ASC").Find(&multiPartInfoListCache).Error; err != nil {
		lgLogger.WithContext(c).Error("上传数据，查询分片数据失败")
		web.InternalError(c, "查询分片数据失败")
		return
	}
	// 写入redis
	b, err = json.Marshal(multiPartInfoListCache)
	if err != nil {
		lgLogger.WithContext(c).Warn("上传数据，写入redis失败")
	}
	lgRedis.SetNX(context.Background(), fmt.Sprintf("%s-multiPart", uidStr), b, 5*60*time.Second)

	web.Success(c, "")
	return
}
