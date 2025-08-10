package utils

import (
	"os"
	"path/filepath"
)

// PathExists 检查文件或目录是否存在
// path: 文件或目录的路径
// 返回值: bool -是否存在, error -查询时发生的错误 (如果路径不存在，则错误为 nil)
func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		// 路径存在
		return true, nil
	}
	// IsNotExist 用于判断错误是否是“文件或目录不存在”的类型
	if os.IsNotExist(err) {
		// 路径不存在，但这并不是一个程序错误
		return false, nil
	}
	// 其他类型的错误，例如权限问题
	return false, err
}

// CreateDir 创建目录，如果父目录不存在，也会一并创建 (类似 mkdir -p)
// path: 要创建的目录路径
// 返回值: error -创建过程中发生的错误
func CreateDir(path string) error {
	// 使用 os.ModePerm (0755) 权限，确保拥有完全的读写权限
	err := os.MkdirAll(path, 0755)
	if err != nil {
		return err
	}
	return nil
}

// ReadFileBytes 将文件内容读取为字节切片
// path: 文件路径
// 返回值: []byte -文件内容的字节切片, error -读取时发生的错误
func ReadFileBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// ReadFileString 将文件内容读取为字符串
// path: 文件路径
// 返回值: string -文件内容的字符串, error -读取时发生的错误
func ReadFileString(path string) (string, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// WriteStringToFile 将字符串写入文件，如果文件已存在则会覆盖
// path: 文件路径
// data: 要写入的字符串内容
// 返回值: error -写入时发生的错误
func WriteStringToFile(path string, data []byte) error {
	// 0644 是一个标准的文件权限，表示所有者可读写，其他用户只读
	return os.WriteFile(path, data, 0644)
}

// AppendStringToFile 将字符串追加到文件末尾，如果文件不存在则会创建
// path: 文件路径
// data: 要追加的字符串内容
// 返回值: error -追加时发生的错误
func AppendStringToFile(path string, data string) error {
	// os.O_APPEND: 追加模式
	// os.O_CREATE: 如果文件不存在则创建
	// os.O_WRONLY: 只写模式
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(data)
	if err != nil {
		return err
	}
	return nil
}

// RemoveFile 删除文件或空目录
// path: 要删除的文件或空目录的路径
// 返回值: error -删除时发生的错误
func RemoveFile(path string) error {
	return os.Remove(path)
}

// RemoveAll 递归删除目录或文件 (类似 rm -rf)
// path: 要删除的目录或文件的路径
// 返回值: error -删除时发生的错误
func RemoveAll(path string) error {
	return os.RemoveAll(path)
}

// 组合文件路径
func JoinPath(baseDir string, path string) string {
	return filepath.Join(baseDir, path)
}
