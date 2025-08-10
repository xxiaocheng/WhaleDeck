package utils

import (
	"strings"

	"github.com/google/shlex"
)

// ParseCommand 将一行命令字符串解析为参数切片。
// 例：`sh -c "echo hello world"` -> []string{"sh","-c","echo hello world"}
func ParseCommand(s string) ([]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	args, err := shlex.Split(s)
	if err != nil {
		return nil, err
	}
	return args, nil
}
