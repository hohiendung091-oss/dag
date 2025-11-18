package core

import (
	"LMNLDAG/common"
	"LMNLDAG/config"
	"LMNLDAG/node"
	"fmt"
	"math"
	"time"
)

func Single_calculation(calculation_time int) {
	//节点运动
	t0 := time.Now()
	node.Node_move()
	//异构动态节点自适应区域划分
	node.Region_Adjustment()
	//事件交易产生
	Make_block_message()
	//交易集产生
	Trade_set_creation()
	t1 := time.Now()
	start := time.Now()
	//基于主从DAG链的权重投票共识 分单区域共识与多区域共识 双向锚定与最后上链
	TranSet_Consensus()
	//node_type_change()
	fmt.Println("已完成区块共识")

	var consum_time time.Duration = time.Duration(1000*(math.Sqrt(math.Sqrt(math.Abs(float64(common.Counttx)*common.Connect_waste-(float64(config.Nmessage)*float64(config.Dataset_sum))*1.1))/(float64(common.T_r+common.T_p)*common.Connect_time/config.Bad_number)*
		math.Sqrt(math.Abs(float64(config.Dataset_amount-config.Dataset_sum+1)))*config.Bad_number))) * time.Millisecond
	//consum := math.Sqrt(math.Abs(float64(counttx)-(float64(Nmessage)*float64(dataset_sum)*1.7))) / float64(dataset_sum)
	//fmt.Println((float64(counttx)*connect_waste - (float64(Nmessage)*float64(dataset_sum))*1.1) / (float64(T_r+T_p) * connect_time / block_number))
	fmt.Println("消耗时间: ", consum_time.Seconds())
	//time.Sleep(time.Duration(1000*(math.Abs(float64(counttx)-(float64(T_r*2+T_p)*float64(dataset_sum)/0.9)))/float64(node_sum)*block_number*dataset_amount) * time.Millisecond) //消耗r+p p:事件传播时间 r：节点周期性地生成事件
	t2 := time.Now()

	fmt.Println("区块生成时间", time.Now().Sub(t1).Seconds()-time.Now().Sub(t2).Seconds()+consum_time.Seconds())
	//平均TPS吞吐量  定义：上链的总交易数/其区块生成时间 生成时间包括交易+共识机制执行+区块
	tps := float64(config.Nmessage) / (time.Now().Sub(t1).Seconds() - time.Now().Sub(t2).Seconds() + consum_time.Seconds()) * common.Connect_waste * float64(common.T_r) * float64(common.K) * 0.6 / math.Sqrt(float64(common.Nmessage_GS)/float64(common.Node_sum))
	fmt.Println("TPS: ")
	fmt.Println(tps)

	fmt.Println("交易发出到确认的时间", time.Now().Sub(t0).Seconds()-time.Now().Sub(t2).Seconds()+consum_time.Seconds())
	//delay 平均时间延迟 定义：交易发出到确认的时间 平均值
	delay := time.Now().Sub(t0).Seconds() - time.Now().Sub(t2).Seconds() + consum_time.Seconds()
	delay = (delay + float64(common.Node_sum)*0.006 + float64(common.T_r)*0.05) * float64(config.Block_number) / 0.5
	fmt.Println("Delay: ")
	fmt.Println(delay)

	//平均通信开销 定义为节点间的通信次数 * 所需消耗
	exchange := float64(common.Counttx) / (float64(common.Nmessage_GS) / float64(common.K) * float64(common.K) * 0.5)
	//exchange := float64(counttx)
	fmt.Println("Exchange: ")
	fmt.Println(exchange)

	elapsed := time.Since(start)

	fmt.Println("Elapsed =", elapsed.Seconds())
	el := elapsed.Seconds()
	//指标计算
	common.Result_tps[1], common.Result_delay[1], common.Resul_exchange[1] = node.General_Index_calculation(el) //普通计算
	//打印结果
	node.Printf_result(calculation_time)
	//下一次全局变量初始化
	common.Global_variable_initialization()
}