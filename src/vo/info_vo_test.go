package vo

import (
	"errors"
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

func TestNewInfoSupportsHyphenSeparators(t *testing.T) {
	tests := []string{
		"中国-陕西-西安\t电信",
		"中国–陕西–西安\t电信",
	}

	for _, input := range tests {
		info := NewInfo(input, "1.1.1.1")
		if info.Country != "中国" || info.Province != "陕西" || info.City != "西安" || info.Isp != "电信" {
			t.Fatalf("NewInfo(%q) = %#v", input, info)
		}
	}
}

func TestResultErrorCode(t *testing.T) {
	res := (&Result[string]{}).ErrorCode(400, errors.New("bad request"))
	if res.Code != 400 || res.Message != "bad request" {
		t.Fatalf("ErrorCode result = %#v", res)
	}
}

func TestResultErrorMsgpackCode(t *testing.T) {
	data := (&Result[string]{}).ErrorMsgpackCode(400, errors.New("bad request"))
	var res Result[string]
	if err := msgpack.Unmarshal(data, &res); err != nil {
		t.Fatalf("msgpack unmarshal failed: %v", err)
	}
	if res.Code != 400 || res.Message != "bad request" {
		t.Fatalf("ErrorMsgpackCode result = %#v", res)
	}
}
