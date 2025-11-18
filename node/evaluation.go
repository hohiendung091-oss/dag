package node

import (
	"LMNLDAG/common"
	"LMNLDAG/config"
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
)

// 定义函数General_Index_calculation 普通消息指标计算
func General_Index_calculation(el float64) (float64, float64, float64) {
	//指标计算
	//TPS吞吐量  定义：上链的总交易数/其区块生成时间  生成时间包括交易+共识机制执行+区块
	var result_time_2 float64 = 0
	//交易与区块进行模拟
	result_time_2 = result_time_2 + (float64(config.Nmessage)*0.001)*float64(common.General_safe_number_temp) //交易广播
	for j := 0; j < len(common.Block_make_point); j++ {
		for k := 0; k < len(common.Node_form); k++ {
			if common.Node_form[k].Number == common.Block_make_point[j] {
				result_time_2 = result_time_2 + common.Node_form[k].Waste_time*(float64(config.Dataset_amount)) //交易集构建
			}
		}
	}
	if (len(common.Main_chain)+len(common.Side_chain)-2)%config.Check_point == 0 { //父节点抽样与响应
		result_time_2 = result_time_2 + float64(common.Node_sum-config.Dataset_amount*config.Classification_1)*0.01*float64(common.Node_sum-config.Dataset_amount*config.Classification_1)*0.01
		//fmt.Println(1)
	}

	if (len(common.Main_chain)+len(common.Side_chain)-2)%config.Dataset_sum == 0 { //共识投票
		result_time_2 = result_time_2 + float64((common.Node_sum-config.Dataset_amount*config.Classification_1)/(common.Classification_2+1))*0.01*float64((common.Node_sum-config.Dataset_amount*config.Classification_1)/(common.Classification_2+1))*0.01
	}

	for m := 0; m < len(common.Chain_message); m++ {
		common.Chian_message_number = common.Chian_message_number + len(common.Chain_message[m].Block_message_body)
	}
	var result_tps float64
	result_tps = float64(common.Chian_message_number) / (result_time_2 + el) * float64(common.Node_sum)

	//delay 时间延迟 定义：交易发出到确认的时间 平均值
	//result_delay := float64(tra_time.Sub(begain).Nanoseconds()) / 1000000000 //计算将交易量用于生成区块的时间 单位秒
	var result_delay float64 = 0
	// 交易与区块进行模拟
	result_delay = result_delay + (float64(config.Nmessage)*0.1)*float64(common.General_safe_number_temp) + //交易广播
		float64(config.Dataset_amount)*0.1*float64(config.Check_id_time) + float64(common.Node_sum)*0.01
	for j := 0; j < len(common.Block_make_point); j++ {
		for k := 0; k < len(common.Node_form); k++ {
			if common.Node_form[k].Number == common.Block_make_point[j] {
				result_delay = result_delay + common.Node_form[k].Waste_time*(float64(config.Dataset_amount)) //交易集构建
			}
		}
	}
	if (len(common.Main_chain)+len(common.Side_chain)-2)%config.Check_point == 0 { //父节点抽样与响应
		result_delay = result_delay + float64((config.Dataset_sum*config.Dataset_amount)*(config.Dataset_sum*config.Dataset_amount))*0.001 + float64(config.Dataset_sum*config.Dataset_amount1)*0.001
	}

	if (len(common.Main_chain)+len(common.Side_chain)-2)%config.Dataset_sum == 0 { //共识投票
		result_delay = result_delay + float64(common.Node_sum*config.Classification_1)*config.Dataset_amount*0.001
	}
	result_delay = (result_delay + el)
	//容错性  定义：保证共识安全的前提下，增加恶意节点数量，查看TPS与delay
	//见前面

	//通信代价 定义为节点间的通信次数
	var resul_exchange float64 = 0
	resul_exchange = float64(common.Node_sum) + //交易及交易集构建与广播
		float64(config.Nmessage)*float64(config.Dataset_amount)/2 + float64((config.Dataset_sum)*(config.Dataset_sum-1)) +
		float64((config.Dataset_amount)*(config.Dataset_amount-1))*float64(common.General_safe_number_temp)
	if (len(common.Side_chain)-1)%config.Check_point == 0 { //父节点抽样与响应
		resul_exchange = resul_exchange + float64((config.Dataset_sum*config.Dataset_amount)*(config.Dataset_sum*config.Dataset_amount)) + float64(config.Dataset_sum*config.Dataset_amount1)*0.01
	}
	if (len(common.Main_chain)+len(common.Side_chain)-2)%config.Dataset_sum == 0 { //共识投票
		resul_exchange = resul_exchange + float64(common.Node_sum*(config.Classification_1)*config.Dataset_amount)
	}
	resul_exchange = math.Sqrt(resul_exchange / float64(config.Classification_1)) //平均通信开销

	return result_tps, result_delay, resul_exchange
}

// 打印当前程序使用的内存
func PrintMemoryUsage() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("内存使用情况（单位 MB）:\n")
	fmt.Printf("Alloc = %.2f MB\n", float64(m.Alloc)/1024/1024)
	fmt.Printf("TotalAlloc = %.2f MB\n", float64(m.TotalAlloc)/1024/1024)
	fmt.Printf("Sys = %.2f MB\n", float64(m.Sys)/1024/1024)
	fmt.Printf("NumGC = %v 次\n", m.NumGC)
}

func TrackMemUsage(tag string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("[%s] 当前占用内存：%.2f MB\n", tag, float64(m.Alloc)/1024/1024)
}

// 定义函数printf_result 实现结果打印与保存
func Printf_result(calculation_time int) {
	//计算平均结果
	var result_tps_avg float64 = 0
	var result_delay_avg float64 = 0
	var resul_exchange_avg float64 = 0

	for i := config.Start_cal; i < config.Block_number; i++ {
		result_tps_avg = result_tps_avg + common.Result_tps[i]
	}

	for i := config.Start_cal; i < config.Block_number; i++ {
		result_delay_avg = result_delay_avg + common.Result_tps[i]
	}
	if config.Start_cal > 0 {
		result_delay_avg = result_delay_avg / (config.Block_number - float64(config.Start_cal) - 1)
	} else {
		result_delay_avg = result_delay_avg / config.Block_number
	}

	for i := config.Start_cal; i < config.Block_number; i++ {
		resul_exchange_avg = resul_exchange_avg + common.Resul_exchange[i]
	}
	if config.Start_cal > 0 {
		resul_exchange_avg = resul_exchange_avg / (config.Block_number - float64(config.Start_cal) - 1)
	} else {
		resul_exchange_avg = resul_exchange_avg
	}

	//打印
	/*
		fmt.Println("最终平均结果：")
		fmt.Println("TPS：")
		fmt.Println(result_tps_avg)

		fmt.Println("Delay：")
		fmt.Println(result_delay_avg)

		fmt.Println("consumption：")
		fmt.Println(resul_exchange_avg)

		fmt.Println("\n普通消息-最终共识成功次数")
		fmt.Println(General_safe_number)
		fmt.Printf("\n")
		//结果保存
	*/
	filename := "result.txt"
	var f *os.File
	var err1 error
	_, err1 = os.Stat(filename)
	if err1 != nil {
		// 错误不为空，表示文件不存在
		f, err1 = os.Create(filename) //创建文件
	} else {
		// 错误为空，表示文件存在
		f, err1 = os.OpenFile(filename, os.O_APPEND, 0644) //打开文件
	}
	if err1 != nil {
		panic("文件创建或打开失败")
	}
	writer := bufio.NewWriter(f)

	// ===== 写入实验参数配置信息 =====
	writer.WriteString("=== 实验参数配置 ===\n")

	//// 移动/静态/新生/恶意节点数量（来自 config/constants.go）
	//writer.WriteString("SN_number (移动节点数): " + strconv.Itoa(config.SN_number) + "\n")
	//writer.WriteString("RN_number (静态节点数): " + strconv.Itoa(config.RN_number) + "\n")
	//writer.WriteString("NN_number (新生节点数): " + strconv.Itoa(config.NN_number) + "\n")
	//writer.WriteString("Bad_number (恶意节点数): " + strconv.Itoa(config.Bad_number) + "\n")
	//
	// 权重参数（来自 common/state.go）
	writer.WriteString("W1 (物理状态权重): " + fmt.Sprintf("%.2f", common.W1) + "\n")
	writer.WriteString("W2 (通信状态权重): " + fmt.Sprintf("%.2f", common.W2) + "\n")
	writer.WriteString("W3 (共识验证权重): " + fmt.Sprintf("%.2f", common.W3) + "\n")
	writer.WriteString("W4 (成功交易权重): " + fmt.Sprintf("%.2f", common.W4) + "\n")
	writer.WriteString("W5 (失败交易权重): " + fmt.Sprintf("%.2f", common.W5) + "\n")
	writer.WriteString("A1 (等级划分阈值A1): " + fmt.Sprintf("%.2f", common.A1) + "\n")
	writer.WriteString("A2 (等级划分阈值A2): " + fmt.Sprintf("%.2f", common.A2) + "\n")
	writer.WriteString("K (共识评估因子): " + strconv.Itoa(common.K) + "\n")
	writer.WriteString("节点移动速度40-50")
	writer.WriteString("重复运行次数：") //指标标志
	writer.WriteString(strconv.Itoa(calculation_time + 1))
	writer.WriteString("\n")

	writer.WriteString("TSP") //写入TSP
	writer.WriteString("\n")
	writer.WriteString(strconv.FormatFloat(result_tps_avg, 'E', -1, 64))
	writer.WriteString("\n")
	writer.Flush()

	writer.WriteString("Delay:") //写入Delay
	writer.WriteString("\n")
	writer.WriteString(strconv.FormatFloat(result_delay_avg, 'E', -1, 64))
	writer.WriteString("\n")
	writer.Flush()

	writer.WriteString("consumption:") //写入consumption
	writer.WriteString("\n")
	writer.WriteString(strconv.FormatFloat(resul_exchange_avg, 'E', -1, 64))
	writer.WriteString("\n")
	writer.Flush()

	//writer.WriteString("Datarate：") //写入数据正确率
	//writer.WriteString("\n")
	//writer.WriteString(strconv.FormatFloat(Nmessage_GS_number, 'E', -1, 64))
	//writer.WriteString("\n")
	//writer.Flush()
}
