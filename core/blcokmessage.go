package core

import (
	"LMNLDAG/Eventbody"
	"LMNLDAG/common"
	"LMNLDAG/config"
	"LMNLDAG/models"
	"LMNLDAG/units"
	"fmt"
	"math"
	"math/rand"
	"time"
)

// 事件交易构建
func NewEvent(n int) []models.Ebody {
	fmt.Printf("事件交易构建...\n")
	//各区域内有事件触发 周围节点产生相应交易
	//var EventData string
	var result string

	//每个区域出现的各种事件及其坐标
	var DataType [26]int       //各区域出现的事件类型
	var EvePosition [26]string //各区域出现事件的坐标
	for i := 1; i < 26; i++ {
		for k := 0; k < len(common.Node_form); k++ {
			if common.Node_form[k].Region == i {
				// 只有第一个匹配的节点才设置坐标
				if EvePosition[i] == "" { // 检查是否已经设置了坐标
					DataType[i] = rand.Intn(4) + 1
					EvePosition[i] = fmt.Sprintf("%d %d", common.Node_form[k].Position[0], common.Node_form[k].Position[1])
				}
			}
		}
	}
	for i := 0; i < config.Nmessage; i++ { //交易产生
		time.Sleep(time.Microsecond) //暂停一微秒 间隔数据上传与交易构建时间
		t := time.Now()              //获取当前时间
		Region := rand.Intn(25) + 1  //随机生成交易所属区域
		common.Event[i].Time_Stamp = t.String()
		common.Event[i].Region = Region
		common.Event[i].T_vote = 0
		//DataTypeOne := rand.Intn(4) + 1
		//a := 0 //控制每个区域内产生的本地数据交易都为同一个发生事件地方的坐标
		for k := 0; k < len(common.Node_form); k++ {
			//if a == 0 {
			//	common.EventData = fmt.Sprintf("%d%d", common.Node_form[k].position[0], common.Node_form[k].position[1])
			//}
			if common.Node_form[k].Region == common.Event[i].Region {
				common.Event[i].SData[0].DT = common.Node_form[k].Number
				common.Event[i].SData[0].Time = common.Event[i].Time_Stamp
				common.Node_form[k].EvePosition = EvePosition[common.Event[i].Region]
				common.Node_form[k].EveNumber = DataType[common.Node_form[k].Region]
				common.Event[i].SData[0].AreaType = rand.Intn(2) + 1 //1-单一区域/2-多区域
				if common.Event[i].SData[0].AreaType == 1 {
					common.Event[i].SData[0].DataType = DataType[common.Event[i].Region]
					common.Event[i].SData[0].EventData = EvePosition[common.Event[i].Region]
					//a += 1
					common.Event[i].SData[0].Area = EvePosition[common.Event[i].Region]
				}
				if common.Event[i].SData[0].AreaType == 2 {
					common.Event[i].SData[0].DataType = 5
					common.Event[i].SData[0].EventData = fmt.Sprintf("%d", DataType[common.Node_form[k].Region]) //四个程度 轻 弱 中 强
					common.Event[i].SData[0].Area = EvePosition[common.Event[i].Region]
				}
				result = fmt.Sprintf("%d %d %s %d %s", common.Event[i].SData[0].DT, common.Event[i].SData[0].AreaType, common.Event[i].SData[0].Time, common.Event[i].SData[0].DataType, common.Event[i].SData[0].EventData)
				common.Event[i].Index = k
				common.Event[i].NodeID = common.Node_form[k].Number
				common.Event[i].Address = common.Node_form[k].Region //数据存储地址，即生成交易节点的地址
				common.Event[i].L_Hash = Eventbody.CalculateHash1(result)
			}
		}
		//fmt.Println(Event[i])
	}

	fmt.Printf("事件交易构建完毕\n")
	return common.Event
}

// 定义函数 make_block_message 实现基于事件触发的主从DAG链设计
func Make_block_message() {
	e := NewEvent(config.Nmessage)
	for i := 0; i < config.Nmessage; i++ { //产生交易循环
		units.Sigmoid(common.T_r) //交易请求间隔
		common.Block_message_body[i].Region = e[i].Region
		common.Block_message_body[i].Condition = e[i].Condition
		common.Block_message_body[i].Time_Stamp = e[i].Time_Stamp
		common.Block_message_body[i].L_Hash = e[i].L_Hash
		common.Block_message_body[i].F_Hash = e[i].F_Hash
		common.Block_message_body[i].Address = e[i].Address

		common.Block_message_body[i].SData = e[i].SData

		common.Block_message_body[i].NodeID = e[i].NodeID
		common.Block_message_body[i].Index = e[i].Index
		common.Block_message_body[i].ECreator = e[i].ECreator
		common.Block_message_body[i].T_vote = e[i].T_vote
		//fmt.Println(block_message_body[i].SData)
		//ECreator string  //创造者的公钥（数字签名）
		//block_message[0+a].block_message_body = append(block_message[0+a].block_message_body, block_message_body[i])
	}
}

// 交易集创建 Nmessage交易量/例100  dataset_amount交易集中需交易量个数/例20 dataset_sum交易集个数=100/20=5 各个区域的多区域交易打包为交易集
func Trade_set_creation() {
	fmt.Printf("交易集构建...\n")
	units.Sigmoid(common.T_p) //交易共识间隔
	TNumber := 0              //统计各区域中交易数量
	Set_Sum := 0              //统计交易集整体个数
	HaveSet_Sum := 0          //存在多区域交易的区域
	ALL_Set_Sum := 0          //统计总体交易个数
	for i := 1; i < 26; i++ {
		for j := 0; j < config.Nmessage; j++ { //产生交易循环
			if common.Block_message_body[j].Region == i {
				if common.Block_message_body[j].SData[0].AreaType == 2 {
					TNumber += 1
				}
			}
		}
		if TNumber != 0 {
			Set_Sum += 1
			HaveSet_Sum += 1
		}
		if TNumber != 0 && float64(TNumber)/float64(config.Dataset_sum) > 1.0 {
			if math.Mod(float64(TNumber), float64(config.Dataset_sum)) == 0 {
				Set_Sum += TNumber/config.Dataset_sum - 1
			}
			if math.Mod(float64(TNumber), float64(config.Dataset_sum)) != 0 {
				Set_Sum += TNumber / config.Dataset_sum
			}
		}
		ALL_Set_Sum += TNumber
		//fmt.Printf("区域%d中存在多区域交易数量为=%d\n", i, TNumber)
		TNumber = 0
	}
	//fmt.Printf("多区域交易数量为=%d\n", ALL_Set_Sum)
	//fmt.Printf("存在多区域交易的区域数为=%d ", HaveSet_Sum)
	//fmt.Printf("多区域交易集个数为=%d个\n", Set_Sum)
	c := -1 //控制交易集顺序个数
	a := 0  //统计各区域内交易数量
	b := 0  //交易集内交易顺序
	d := 0  //统计所有区域内交易数量
	for k := 1; k < 26; k++ {
		for j := 0; j < config.Nmessage; j++ {
			if (common.Block_message_body[j].Region == k) && (common.Block_message_body[j].SData[0].AreaType == 2) {
				//fmt.Printf("%d %d %d\n", a, b, c)
				//fmt.Println(a, config.Dataset_sum, a-config.Dataset_sum, (a-1)%config.Dataset_sum)
				if a == 0 {
					c += 1 //另起一个交易集
				}
				if a >= config.Dataset_sum { //一个区域内交易集数量超过交易集最高交易数
					//fmt.Println(a, config.Dataset_sum, a-config.Dataset_sum, (a-1)%config.Dataset_sum)
					if (a)%config.Dataset_sum == 0 { //判断是否达到交易集中最高交易个数 一个交易集内交易过多时 进行划分
						c += 1 //另起一个交易集
						b = 0  //交易集内交易另起排序
					}
					common.Block_message[c].NArea = k
					t := time.Now() //获取当前时间
					common.Block_message[c].NTime_Stamp = t.String()
					common.Block_message[c].Number = c
					common.Block_message[c].NCondition = 0
					common.Block_message[c].Block_message_body[b] = common.Block_message_body[j]
					// 赋值交易集所属节点为第一个交易所在节点
					if common.Block_message[c].NAddress == 0 { // 检查是否已经设置了坐标
						common.Block_message[c].NAddress = common.Block_message[c].Block_message_body[b].NodeID - 1
					}
					//block_message[c].NAddress = string(k)
					common.Block_message[c].NL_Hash = Eventbody.CalculateHash1(string(common.Block_message[c].Number) + common.Block_message[c].NTime_Stamp) //对交易集编号和时间戳进行哈希 保证其防篡改
					//common.Block_message[c].EveNumber =common.Block_message[c].common.Block_message_body[b].SData[0].EventData
					//fmt.Println(c, common.Block_message[c].common.Block_message_body)
					//fmt.Println(c, common.Block_message[c].NArea, common.Block_message[c].common.Block_message_body[b].Region, node_form[common.Block_message[c].NAddress].EveNumber, common.Block_message[c].common.Block_message_body[b].SData[0].EventData)
					b++
				} else {
					common.Block_message[c].NArea = k
					t := time.Now() //获取当前时间
					common.Block_message[c].NTime_Stamp = t.String()
					common.Block_message[c].Number = c
					common.Block_message[c].NCondition = 0
					common.Block_message[c].Block_message_body[a] = common.Block_message_body[j]
					// 赋值交易集所属节点为第一个交易所在节点
					if common.Block_message[c].NAddress == 0 { // 检查是否已经设置了坐标
						common.Block_message[c].NAddress = common.Block_message[c].Block_message_body[a].NodeID - 1
					}
					common.Block_message[c].NL_Hash = Eventbody.CalculateHash1(string(common.Block_message[c].Number) + common.Block_message[c].NTime_Stamp) //对交易集编号和时间戳进行哈希 保证其防篡改
					//fmt.Println(c, block_message[c].block_message_body)
					//block_message[c].EveNumber =block_message[c].block_message_body[a].SData[0].EventData
					//fmt.Println(c, block_message[c].NArea, block_message[c].block_message_body[a].Region, node_form[block_message[c].NAddress].EveNumber, block_message[c].block_message_body[a].SData[0].EventData)
				}
				a++ // 增加该区域的交易数量
			}
		}
		d += a // 累加该区域内的所有交易数量
		a = 0  // 重置区域内交易数量，准备下一个区域
	}
	/*
		fmt.Printf("划分交易集之后多区域交易数量为=%d\n", d)
		f := 0
		for j := 0; j < Set_Sum; j++ {
			for k := 0; k < dataset_sum; k++ {
				if block_message[j].block_message_body[k].SData[0].AreaType == 2 {
					f++
				}
			}
		}
		fmt.Printf("查找出交易集中多区域交易数量为=%d\n", f)
	*/
}
