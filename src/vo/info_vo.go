package vo

import (
	"strings"

	"github.com/vmihailenco/msgpack/v5"
)

type Reqs struct {
	IPs []string `json:"ips" form:"ips" msgpack:"ips"`
}

type Result[T any] struct {
	Code    int    `json:"code" msgpack:"code"`                 // 状态码
	Data    T      `json:"data" msgpack:"data"`                 // 数据
	Message string `json:"message" msgpack:"message,omitempty"` // 消息
}
type IPInfo struct {
	IP       string `json:"ip" msgpack:"ip"`               // IP地址
	Country  string `json:"country" msgpack:"country"`     // 国家
	Province string `json:"province" msgpack:"province"`   // 省份
	City     string `json:"city" msgpack:"city"`           // 市区
	Isp      string `json:"isp" msgpack:"isp"`             // 运营商
	Time     int64  `json:"time,omitempty" msgpack:"time"` // 耗时
}

func NewInfo(str string, ip string) *IPInfo {
	info := &IPInfo{
		IP: ip,
	}
	// 中国-陕西-西安\t电信
	strArray := strings.Split(str, "\t")
	if len(strArray) == 2 {
		region := strings.ReplaceAll(strArray[0], "–", "-")
		reArray := strings.Split(region, "-")
		if len(reArray) >= 1 {
			info.Country = clearPlaceholder(reArray[0])
		}
		if len(reArray) >= 2 {
			info.Province = clearPlaceholder(reArray[1])
		}
		if len(reArray) >= 3 {
			info.City = clearPlaceholder(reArray[2])
		}
		info.Isp = clearPlaceholder(strArray[1])
	}
	return info
}

// clearPlaceholder 清除占位符 "0"，仅当值为纯 "0" 时清空
func clearPlaceholder(s string) string {
	s = strings.TrimSpace(s)
	if s == "0" {
		return ""
	}
	return s
}

func (info *IPInfo) ToString(seq ...string) string { // 返回字符串
	if len(seq) == 0 {
		seq = []string{"-"}
	}
	var str []string
	if info.Country != "" {
		str = append(str, info.Country)
	}
	if info.Province != "" {
		str = append(str, info.Province)
	}
	if info.City != "" {
		str = append(str, info.City)
	}
	if info.Isp != "" {
		str = append(str, info.Isp)
	}
	return strings.Join(str, seq[0])
}
func (info *IPInfo) LastValidName() string { // 返回最后一个有效的名字
	if info.City != "" {
		return info.City
	}
	if info.Province != "" {
		return info.Province
	}
	if info.Country != "" {
		return info.Country
	}
	return ""

}

func (r *Result[T]) Error(err error) *Result[T] {
	return r.ErrorCode(500, err)
}
func (r *Result[T]) ErrorCode(code int, err error) *Result[T] {
	r.Code = code
	r.Message = err.Error()
	return r
}
func (r *Result[T]) Success(data T) *Result[T] {
	r.Code = 200
	r.Data = data
	return r
}

func (r *Result[T]) ErrorMsgpack(err error) []byte {
	return r.ErrorMsgpackCode(500, err)
}
func (r *Result[T]) ErrorMsgpackCode(code int, err error) []byte {
	r.Code = code
	r.Message = err.Error()
	b, _ := msgpack.Marshal(r)
	return b
}
func (r *Result[T]) SuccessMsgpack(data T) []byte {
	r.Code = 200
	r.Data = data
	b, _ := msgpack.Marshal(r)
	return b
}
