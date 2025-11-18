package units

import (
	"crypto/sha256"
	"encoding/hex"
)

// 定义函数calculateHash 生成Hash值
func CalculateHash(s string) string {
	h := sha256.New()                 //创建一个基于SHA256算法的hash.Hash接口的对象
	h.Write([]byte(s))                //输入数据
	hashed := h.Sum(nil)              //计算哈希值
	return hex.EncodeToString(hashed) //将字符串编码为16进制格式,返回字符串
}
