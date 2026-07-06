package service

import (
	"context"
	"cz-ip-service/src/constant"
	"cz-ip-service/src/czdb"
	"cz-ip-service/src/utils"
	"cz-ip-service/src/vo"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/caarlos0/env/v11"
)

type SearchService struct {
	Config        *vo.Config
	LatestVersion string
	IPV4Search    *czdb.DbSearcher
	IPV6Search    *czdb.DbSearcher
	RedisCache    *RedisCacheService
	mu            sync.RWMutex
}

func NewSearchService() *SearchService {
	service := &SearchService{
		Config: &vo.Config{},
	}
	err := env.Parse(service.Config)
	if err != nil {
		panic(err)
	}

	if localDir, err := service.findLatestLocalDBDir(); err != nil {
		utils.Log.Warnf("find local czdb failed: %v", err)
	} else if localDir != "" {
		if err = service._LoadDBFile(localDir); err != nil {
			utils.Log.Warnf("load local czdb failed, dir: %s, error: %v", localDir, err)
		} else {
			utils.Log.Infof("local czdb loaded, dir: %s, version: %s", localDir, service.LatestVersion)
		}
	}

	log, err := service.UpdateDBFile()
	if err != nil && !service.hasDBSearchers() {
		panic(err)
	} else if err != nil {
		utils.Log.Warnf("czdb remote update skipped, using local db, error: %v", err)
	} else {
		utils.Log.Infof("czdb init complete, log: %v", log)
	}
	if !service.hasDBSearchers() {
		panic("czdb init failed: no database loaded")
	}

	// 初始化Redis缓存
	service.RedisCache = NewRedisCacheService(service.Config)
	if service.Config.RedisEnabled {
		utils.Log.Infof("Redis cache initialized, address: %v", service.Config.RedisAddr)
	}

	return service
}

func (s *SearchService) CheckIpVersion(ip string) constant.DbType {
	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		// 无效的 IP 地址
		return constant.Invalid
	}
	if parsedIP.To4() != nil {
		return constant.IPV4
	}
	return constant.IPV6
}

func (s *SearchService) _DownloadDBFile() (datePath string, err error) {
	datePath = time.Now().Format("20060102")
	czdbFile := filepath.Join(s.Config.DbPath, datePath, "czdb.zip")
	dbPath := filepath.Join(s.Config.DbPath, datePath)
	// 检查文件夹是否存在
	exist, err := utils.IsDirExist(filepath.Join(s.Config.DbPath, datePath))
	if err != nil {
		return
	}
	// 如果文件夹不存在，则创建文件夹
	if !exist {
		err = utils.CreateDir(dbPath)
		if err != nil {
			return
		}
	} else {
		// 目录已存在，检查数据库文件是否完整
		complete, checkErr := s.isDBDirComplete(datePath)
		if checkErr != nil {
			err = checkErr
			return
		}
		if complete {
			return
		}
		// 文件不完整，继续重新下载
	}
	// 下载文件
	err = utils.DownloadFile(fmt.Sprintf("%s%s", constant.DBFileURL, s.Config.FileKey), czdbFile)
	if err != nil {
		return
	}
	// 解压文件
	err = utils.DecompressZip(czdbFile, dbPath)
	if err != nil {
		return
	}
	return
}

func (s *SearchService) isDBDirComplete(dateDir string) (bool, error) {
	dbPath := filepath.Join(s.Config.DbPath, dateDir)
	v4Exist, err := utils.IsFileExist(filepath.Join(dbPath, s.Config.V4File))
	if err != nil {
		return false, err
	}
	v6Exist, err := utils.IsFileExist(filepath.Join(dbPath, s.Config.V6File))
	if err != nil {
		return false, err
	}
	return v4Exist && v6Exist, nil
}

func (s *SearchService) findLatestLocalDBDir() (string, error) {
	exist, err := utils.IsDirExist(s.Config.DbPath)
	if err != nil || !exist {
		return "", err
	}

	entries, err := os.ReadDir(s.Config.DbPath)
	if err != nil {
		return "", err
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() > entries[j].Name()
	})
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		complete, err := s.isDBDirComplete(entry.Name())
		if err != nil {
			return "", err
		}
		if complete {
			return entry.Name(), nil
		}
	}
	return "", nil
}

func (s *SearchService) _DeleteHistoryFile(dateDir string) error {
	// 检查文件夹是否存在
	exist, err := utils.IsDirExist(s.Config.DbPath)
	if err != nil {
		return err
	}
	// 删除除newPath外的所有文件
	if exist {
		var files []os.DirEntry
		files, err = utils.ListDir(s.Config.DbPath)
		if err != nil {
			return err
		}
		for _, file := range files {
			var info fs.FileInfo
			info, err = file.Info()
			if err != nil {
				return err
			}
			if info.Name() == dateDir {
				continue
			}
			if !info.IsDir() {
				continue
			}
			err = utils.DeleteDir(filepath.Join(s.Config.DbPath, file.Name()))
			if err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *SearchService) _LoadDBFile(newDir string) error {
	v4Searcher, v6Searcher, version, err := s.newDBSearchers(newDir)
	if err != nil {
		return err
	}

	oldV4Searcher, oldV6Searcher := s.swapDBSearchers(v4Searcher, v6Searcher, version)
	closeDBSearchers(oldV4Searcher, oldV6Searcher)
	return nil
}

func (s *SearchService) newDBSearchers(newDir string) (*czdb.DbSearcher, *czdb.DbSearcher, string, error) {
	complete, err := s.isDBDirComplete(newDir)
	if err != nil {
		return nil, nil, "", err
	}
	if !complete {
		return nil, nil, "", fmt.Errorf("czdb directory %s is incomplete, both %s and %s are required", newDir, s.Config.V4File, s.Config.V6File)
	}

	v4Searcher, err := czdb.NewDbSearcher(filepath.Join(s.Config.DbPath, newDir, s.Config.V4File), constant.MEMORY, s.Config.SecretKey)
	if err != nil {
		return nil, nil, "", err
	}
	v6Searcher, err := czdb.NewDbSearcher(filepath.Join(s.Config.DbPath, newDir, s.Config.V6File), constant.MEMORY, s.Config.SecretKey)
	if err != nil {
		v4Searcher.Close()
		return nil, nil, "", err
	}

	return v4Searcher, v6Searcher, fmt.Sprintf("%d", v4Searcher.Version), nil
}

func (s *SearchService) swapDBSearchers(v4Searcher, v6Searcher *czdb.DbSearcher, version string) (*czdb.DbSearcher, *czdb.DbSearcher) {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldV4Searcher := s.IPV4Search
	oldV6Searcher := s.IPV6Search
	s.IPV4Search = v4Searcher
	s.IPV6Search = v6Searcher
	if version != "" {
		s.LatestVersion = version
	}
	return oldV4Searcher, oldV6Searcher
}

func closeDBSearchers(searchers ...*czdb.DbSearcher) {
	for _, searcher := range searchers {
		if searcher != nil {
			searcher.Close()
		}
	}
}

func (s *SearchService) _UnLoadDBFile() error {
	s.mu.Lock()
	oldV4Searcher := s.IPV4Search
	oldV6Searcher := s.IPV6Search
	s.IPV4Search = nil
	s.IPV6Search = nil
	s.mu.Unlock()
	closeDBSearchers(oldV4Searcher, oldV6Searcher)
	return nil
}

func (s *SearchService) hasDBSearchers() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.IPV4Search != nil && s.IPV6Search != nil
}

func (s *SearchService) Search(ctx context.Context, ip string) (*vo.IPInfo, error) {
	start := time.Now()
	if ctx == nil {
		ctx = context.Background()
	}
	ip = strings.TrimSpace(ip)

	// 检查Redis缓存
	if s.Config.RedisEnabled && s.RedisCache != nil {
		if cachedInfo, found := s.RedisCache.Get(ctx, ip); found {
			// 更新访问时间
			cachedInfo.Time = time.Since(start).Microseconds()
			return cachedInfo, nil
		}
	}

	// 检查IP类型
	ipType := s.CheckIpVersion(ip)
	if ipType == constant.Invalid {
		return nil, nil
	}

	// 加读锁保护 searcher 访问，防止更新时并发 panic
	s.mu.RLock()
	var searcher *czdb.DbSearcher
	if ipType == constant.IPV4 {
		searcher = s.IPV4Search
	} else {
		searcher = s.IPV6Search
	}
	if searcher == nil {
		s.mu.RUnlock()
		return nil, fmt.Errorf("ip search engine not initialized for this ip type")
	}
	ipInfoStr, err := searcher.Search(ip)
	s.mu.RUnlock()
	if err != nil {
		return nil, err
	}

	ipInfoVO := vo.NewInfo(ipInfoStr, ip)
	ipInfoVO.Time = time.Since(start).Microseconds()

	// 写入Redis缓存
	if s.Config.RedisEnabled && s.RedisCache != nil {
		_ = s.RedisCache.Set(ctx, ip, ipInfoVO)
	}

	return ipInfoVO, nil
}

func (s *SearchService) UpdateDBFile() (string, error) {
	// 检查是否需要更新数据库
	cv, err := s.CheckUpdate()
	if err != nil {
		return fmt.Sprintf("检查更新数据库错误：%v", err.Error()), err
	}
	if !cv.IsUpdate { // 不需要更新
		return cv.Msg, nil
	}

	startTime := time.Now()
	// 下载最新的数据库
	datePath, err := s._DownloadDBFile()
	if err != nil {
		return fmt.Sprintf("下载数据库文件错误：%v", err.Error()), err
	}
	// 加载数据库
	err = s._LoadDBFile(datePath)
	if err != nil {
		return fmt.Sprintf("加载数据库错误：%v", err.Error()), err
	}
	// 删除历史文件
	err = s._DeleteHistoryFile(datePath)
	if err != nil {
		return fmt.Sprintf("删除历史文件错误：%v", err.Error()), err
	}
	// 计算耗时
	costTime := time.Since(startTime)
	// 更新版本号
	s.LatestVersion = cv.NewVersion
	// 输出耗时
	return fmt.Sprintf("更新数据库成功，耗时：%v", costTime), nil
}

// CheckUpdate 检查更新 string 不为空
func (s *SearchService) CheckUpdate() (*vo.CheckVersion, error) { //
	// 获取最新版本号
	cv := &vo.CheckVersion{
		IsUpdate:   false,
		Msg:        "",
		OldVersion: s.LatestVersion,
		NewVersion: "",
	}
	latestVersion, err := s.GetCZLatestVersion()
	if err != nil {
		return cv, err
	}
	// 比较版本号
	if latestVersion != s.LatestVersion {
		// 版本号不同，返回更新信息
		cv.IsUpdate = true
		cv.NewVersion = latestVersion
		cv.Msg = fmt.Sprintf("最新版本号：%v，当前版本号：%v，需要更新", latestVersion, s.LatestVersion)
		return cv, nil
	}
	cv.Msg = fmt.Sprintf("最新版本号：%v，当前版本号：%v，不需要更新", latestVersion, s.LatestVersion)
	return cv, nil
}
func (s *SearchService) GetCZLatestVersion() (string, error) {
	// https://cz88.net/api/communityIpVersions/getLatestVersion
	latestVersionURL, err := url.Parse("https://cz88.net/api/communityIpVersions/getLatestVersion")
	if err != nil {
		return "", err
	}
	query := latestVersionURL.Query()
	query.Set("key", s.Config.FileKey)
	latestVersionURL.RawQuery = query.Encode()
	body, err := utils.GetForBody(latestVersionURL.String())
	if err != nil {
		return "", err
	}
	version := vo.Version{}
	err = json.Unmarshal(body, &version)
	if err != nil {
		return "", err
	}
	if err = version.CheckError(); err != nil {
		return "", err
	}
	return version.Data, nil
}

// Close 关闭所有连接
func (s *SearchService) Close() {
	// 关闭数据库连接
	_ = s._UnLoadDBFile()

	// 关闭Redis连接
	if s.RedisCache != nil {
		s.RedisCache.Close()
	}
}
