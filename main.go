package main

import (
	"LMNLDAG/config"
	"LMNLDAG/core"
	"LMNLDAG/node"
	_ "net/http/pprof"
)

func main() {
	//节点初始化 包含权衡状态与信用因素的节点等级划分
	node.TrackMemUsage("ModuleMain-Start")
	// 调用调试函数
	node.TestNodeInit()

	//创世区块添加
	core.Make_genesisBlock()
	for j := 0; j < config.Repeat_times; j++ {
		core.Single_calculation(j) //执行单次计算
	}
	node.TrackMemUsage("ModuleMain-End")
	node.PrintMemoryUsage()

}
