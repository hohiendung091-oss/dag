package units

import (
	"LMNLDAG/common"
	"math"
)

// 延时函数
func Sigmoid(k int) float64 {
	common.Time_score = 1 / (1 + math.Exp(float64(-k+5)))
	common.Time_score = common.Time_score * common.Time_score * 500
	return common.Time_score
}

// 自定义排序函数
func CustomSort(arr []float64, indexes []int) {
	for i := 0; i < len(arr)-1; i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				indexes[j], indexes[j+1] = indexes[j+1], indexes[j]
			}
		}
	}
}
