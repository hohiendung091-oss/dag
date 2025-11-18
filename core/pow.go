package core

import "strings"

// 定义函数isHashValid 验证Hash的前导0个数是否与困难度系数一致
func IsHashValid(hash string, difficulty int) bool {
	// 返回difficulty个0串联的字符串prefix
	prefix := strings.Repeat("0", difficulty)
	//若hash是以prefix开头，则返回true，否则返回false
	return strings.HasPrefix(hash, prefix)
}
