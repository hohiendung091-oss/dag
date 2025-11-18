package core

import (
	"LMNLDAG/Eventbody"
	"LMNLDAG/common"
	"LMNLDAG/config"
	"LMNLDAG/node"
	"LMNLDAG/units"
	"crypto/sha256"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// 基于主从DAG链的权重投票共识 分单区域共识与多区域共识
func TranSet_Consensus() {
	//单区域权重投票共识
	//单区域共识节点和全节点选择
	node.TrackMemUsage("ModuleConsensus-start")
	Tlocal := 0                          //本地交易个数
	TSuccess := 0                        //成功通过共识的本地交易个数
	Many_T := 0                          //多区域交易个数
	SetTSuccess := 0                     //成功通过共识的多区域交易个数
	block_message_body_False_Number := 0 //本地交易中失败交易数量
	Set_message_body_False_Number := 0   //交易集中失败交易数量
	for j := 0; j < config.Nmessage; j++ {
		Node_OneArea := 0
		var First_Nodes []int //每个交易所在区域的各节点
		if common.Block_message_body[j].SData[0].AreaType == 1 {
			Tlocal++
			for k := 0; k < len(common.Node_form); k++ {
				common.Counttx++
				if common.Block_message_body[j].Region == common.Node_form[k].Region {
					Node_OneArea += 1
					First_Nodes = append(First_Nodes, common.Node_form[k].Number-1)
				}
			}
			//fmt.Printf("第%d的交易所在区域为%d 所在节点的编号为%d 所在区域为%d 在区域内节点量为=%d\n", j, block_message_body[j].Region, block_message_body[j].NodeID, block_message_body[j].Region, Node_OneArea)
			//fmt.Println(j, block_message_body[j].NodeID-1, First_Nodes)
			if len(First_Nodes) > 1 {
				//计算其他节点到交易生成节点的通信距离 此时数组内包含交易生成节点本身
				NodeX := common.Node_form[common.Block_message_body[j].NodeID-1].Position[0]
				NodeY := common.Node_form[common.Block_message_body[j].NodeID-1].Position[1]
				newArray := make([]float64, Node_OneArea)
				for i := 0; i < len(First_Nodes); i++ {
					newArray[i] = math.Sqrt(math.Pow(float64(common.Node_form[First_Nodes[i]].Position[0]-NodeX), 2) + math.Pow(float64(common.Node_form[First_Nodes[i]].Position[1]-NodeY), 2))
				}
				// 生成新的数组根据新数组的排序变化
				indexes := make([]int, Node_OneArea)
				for i := range indexes {
					indexes[i] = i
				}
				// 使用自定义排序将新数组按升序排列
				units.CustomSort(newArray, indexes)
				// 根据新数组的排序变化生成另一个新数组
				sortedArray := make([]int, Node_OneArea)
				for i, index := range indexes {
					sortedArray[i] = First_Nodes[index]
				}
				sortedArray = sortedArray[1:] //去除距离为0 即交易生成节点本身
				//fmt.Println("交易生成节点周围节点距离排序数组：", sortedArray)
				//周围节点因距离顺序得分
				for i := 0; i < len(sortedArray); i++ {
					common.Node_form[sortedArray[i]].Score = float64(len(sortedArray) - i)
				}

				//计算其他节点到交易生成节点的方向速度相似性度量 此时数组内包含交易生成节点本身
				NodeD := common.Node_form[common.Block_message_body[j].NodeID-1].Direction
				NodeS := common.Node_form[common.Block_message_body[j].NodeID-1].Speed[0]
				X1 := make([]float64, Node_OneArea)
				X2 := make([]float64, Node_OneArea)
				Z1 := make([]float64, Node_OneArea)
				Z2 := make([]float64, Node_OneArea)
				newArray1 := make([]float64, Node_OneArea)
				for i := 0; i < len(First_Nodes); i++ {
					X1[i] = float64(NodeS) * math.Cos(float64(NodeD))
					Z1[i] = float64(NodeS) * math.Sin(float64(NodeD))
					X2[i] = math.Sin(float64(common.Node_form[First_Nodes[i]].Speed[0])) * math.Cos(float64(common.Node_form[First_Nodes[i]].Direction))
					Z2[i] = math.Sin(float64(common.Node_form[First_Nodes[i]].Speed[0])) * math.Sin(float64(common.Node_form[First_Nodes[i]].Direction))
					newArray1[i] = (X1[i]*X2[i] + Z1[i]*Z2[i]) / (math.Sqrt(X1[i]*X1[i]+Z1[i]*Z1[i]) * math.Sqrt(X2[i]*X2[i]+Z2[i]*Z2[i]))
				}
				// 生成新的数组根据新数组的排序变化
				indexes1 := make([]int, Node_OneArea)
				for i := range indexes1 {
					indexes1[i] = i
				}
				// 使用自定义排序将新数组按升序排列
				units.CustomSort(newArray1, indexes1)
				// 根据新数组的排序变化生成另一个新数组
				sortedArray1 := make([]int, Node_OneArea)
				for i, index := range indexes1 {
					sortedArray1[i] = First_Nodes[index]
				}
				//倒序处理
				for i := 0; i < len(sortedArray1)/2; i++ {
					// 交换 sortedArray1[i] 和 sortedArray1[len(sortedArray1)-1-i] 的值
					sortedArray1[i], sortedArray1[len(sortedArray1)-1-i] = sortedArray1[len(sortedArray1)-1-i], sortedArray1[i]
				}
				sortedArray1 = sortedArray1[1:] //去除相似度为1 即交易生成节点本身
				//fmt.Println("交易生成节点周围节点方向速度相似性度量排序：", sortedArray1)
				//周围节点因相似度量顺序得分
				for i := 0; i < len(sortedArray1); i++ {
					common.Node_form[sortedArray1[i]].Score = float64(len(sortedArray1) - i)
				}

				//排序其他节点到交易生成节点的状态信用评估值
				newArray3 := make([]float64, Node_OneArea)
				for i := 0; i < len(sortedArray); i++ {
					newArray3[i] = common.Node_form[sortedArray[i]].StatCr //用第一步中已经剔除过本身节点的数组进行赋值
				}
				// 生成新的数组根据新数组的排序变化
				indexes2 := make([]int, Node_OneArea)
				for i := range indexes2 {
					indexes2[i] = i
				}
				// 使用自定义排序将新数组按升序排列
				units.CustomSort(newArray3, indexes2)
				// 根据新数组的排序变化生成另一个新数组
				sortedArray2 := make([]int, Node_OneArea)
				for i, index := range indexes2 {
					sortedArray2[i] = First_Nodes[index]
				}
				//倒序处理
				for i := 0; i < len(sortedArray2)/2; i++ {
					// 交换 sortedArray1[i] 和 sortedArray1[len(sortedArray1)-1-i] 的值
					sortedArray2[i], sortedArray2[len(sortedArray2)-1-i] = sortedArray2[len(sortedArray2)-1-i], sortedArray2[i]
				}
				//周围节点因状态信用顺序得分
				for i := 0; i < len(sortedArray2); i++ {
					common.Node_form[sortedArray2[i]].Score = float64(len(sortedArray2) - i)
				}

				//for i := 0; i < len(sortedArray1); i++ {
				//	fmt.Printf("第%d交易 所在周围节点%d 的得分%d\n", j, node_form[sortedArray1[i]].number-1, node_form[sortedArray1[i]].Score)
				//}
				//处理综合得分 确定共识节点
				newArray4 := make([]float64, Node_OneArea)
				for i := 0; i < len(sortedArray1); i++ {
					newArray4[i] = common.Node_form[sortedArray1[i]].Score
				}
				// 生成新的数组根据新数组的排序变化
				indexes3 := make([]int, Node_OneArea)
				for i := range indexes3 {
					indexes3[i] = i
				}
				// 使用自定义排序将新数组按升序排列
				units.CustomSort(newArray4, indexes3)
				// 根据新数组的排序变化生成另一个新数组
				sortedArray3 := make([]int, Node_OneArea)
				for i, index := range indexes3 {
					sortedArray3[i] = First_Nodes[index]
				}
				//倒序处理
				for i := 0; i < len(sortedArray3)/2; i++ {
					// 交换 sortedArray1[i] 和 sortedArray1[len(sortedArray1)-1-i] 的值
					sortedArray3[i], sortedArray3[len(sortedArray3)-1-i] = sortedArray3[len(sortedArray3)-1-i], sortedArray3[i]
				}
				if len(sortedArray3) > Connum_Max {
					sortedArray3 = sortedArray3[:Connum_Max] //选出综合得分前5的节点作为共识节点
				}
				//fmt.Printf("第%d交易 选择出的共识节点%d\n", j, sortedArray3)
				ALLNode_Number := rand.Intn(len(sortedArray3)) //从共识节点中随机选一个作为该区域主节点O 进行投票收集与计算 1-Full
				common.Node_form[ALLNode_Number].Full = 1      //作为单区域主节点

				//单区域内权重投票 EventData = fmt.Sprintf("%d%d", node_form[k].Position[0], node_form[k].position[1])
				//EventDataJudge := fmt.Sprintf("%d%d", node_form[common.Block_message_body[j].NodeID-1].position[0], node_form[common.Block_message_body[j].NodeID-1].position[1])
				//fmt.Printf("第%d交易的单区域事件坐标%s 周围节点状态信用%0.2f %0.2f\n", j, common.Block_message_body[j].SData[0].EventData, node_form[sortedArray3[1]].StatCr, node_form[sortedArray3[2]].StatCr)

				//for i := 0; i < len(sortedArray3); i++ {
				//	fmt.Printf("第%d交易的单区域事件坐标%s 周围节点%d 的事件坐标%s 其状态信用权重为%0.2f \n", j, common.Block_message_body[j].SData[0].EventData, sortedArray3[i], node_form[sortedArray3[i]].EvePosition, node_form[sortedArray3[i]].StatCr)
				//}
				common.Block_message_body[j].T_vote = 0
				for i := 0; i < len(sortedArray3); i++ { //&& node_form[sortedArray3[i]].Grade == 2
					common.Counttx++
					if common.Block_message_body[j].SData[0].EventData == common.Node_form[sortedArray3[i]].EvePosition && common.Node_form[sortedArray3[i]].Rank == 0 { //判断投赞成且不是恶意节点
						common.Block_message_body[j].T_vote += 1 * common.Node_form[sortedArray3[i]].StatCr
					}
					if common.Block_message_body[j].SData[0].EventData != common.Node_form[sortedArray3[i]].EvePosition && common.Node_form[sortedArray3[i]].Rank == 0 { //判断投反对且不是恶意节点
						common.Block_message_body[j].T_vote -= 1 * common.Node_form[sortedArray3[i]].StatCr
						//fmt.Println("!!!")
					}
					if common.Node_form[sortedArray3[i]].Rank == 1 { //是恶意节点 随便判断
						common.Block_message_body[j].T_vote += 2.0 * (float64(rand.Intn(2)) - 0.5) * common.Node_form[sortedArray3[i]].StatCr //随机加减
					}
				}
				//fmt.Printf("第%d交易 得到的投票值%0.2f\n", j, common.Block_message_body[j].T_vote)
				Ep1 := (1.0 / 3.0) * float64(len(sortedArray3))
				//本地交易共识判断
				if common.Block_message_body[j].T_vote > Ep1 {
					common.Block_message_body[j].Condition = 1
					TSuccess++
				}
				//整理共识失败的交易 放到下一轮中继续参与共识或剔除
				if common.Block_message_body[j].Condition == 0 {
					block_message_body_False_Number++
					common.Block_message_body_False = append(common.Block_message_body_False, common.Block_message_body[j])
				}
			}
		}
	}
	a := 0 //将通过共识的本地交易按区域合并为各个交易集
	b := 0 //交易集中各交易顺序
	c := 0 //统计交易个数 判断是否都放入交易集中
	for i := 1; i < 26; i++ {
		for j := 0; j < config.Nmessage; j++ {
			common.Counttx++
			t := time.Now() //获取当前时间
			common.Block_message_local[a].NTime_Stamp = t.String()
			common.Block_message_local[a].Number = a
			if common.Block_message_body[j].Region == i && common.Block_message_body[j].Condition == 1 {
				common.Block_message_local[a].NArea = i
				common.Block_message_local[a].NCondition = 1
				common.Block_message_local[a].Block_message_bodylocal[b] = common.Block_message_body[j]
				//fmt.Printf("第%d个本地交易集中 第%d个本地共识交易 其地址为%d\n", a, b, common.Block_message_local[a].block_message_bodylocal[b].Region)
				b += 1 // 当前区域内的交易顺序递增
			}
			common.Block_message_local[a].NL_Hash = Eventbody.CalculateHash1(string(common.Block_message_local[a].Number) + common.Block_message_local[a].NTime_Stamp) //对交易集编号和时间戳进行哈希 保证其防篡改
		}
		// 处理完一个区域后，切换到下一个区域，重置交易顺序b
		if b > 0 { // 如果有符合条件的交易，就增加区域编号a
			a += 1
			c += b
		}
		b = 0
	}
	fmt.Printf("划分本地交易集%d个 交易量为%d个 \n", a, c)
	fmt.Printf("通过共识的本地交易有%d个 未通过共识的本地交易有%d个\n", TSuccess, Tlocal-TSuccess)
	Set_number := 0
	for j := 0; j < len(common.Block_message); j++ {
		if common.Block_message[j].NArea != 0 {
			//fmt.Println(j, block_message[j].block_message_body)
			Set_number++
		}
	}
	fmt.Printf("多区域交易集个数有%d个\n", Set_number)
	for j := 0; j < Set_number; j++ {
		Node_AllArea := 0
		var All_Nodes []int //所有区域的诚实节点
		for k := 0; k < len(common.Node_form); k++ {
			if common.Node_form[k].Grade == 2 {
				Node_AllArea++
				All_Nodes = append(All_Nodes, common.Node_form[k].Number-1)
			}
		}
		if common.Block_message[j].Block_message_body[0].SData[0].Area != "" {
			parts := strings.Split(common.Block_message[j].Block_message_body[0].SData[0].Area, " ")
			//fmt.Println(block_message[j].block_message_body[0].SData[0].Area, parts)
			NodeNX, err := strconv.Atoi(parts[0])
			NodeNY, err1 := strconv.Atoi(parts[1])
			newArray := make([]float64, Node_AllArea)
			if err != nil && err1 != nil {
				fmt.Println("转换失败:", err)
			}
			for i := 0; i < len(All_Nodes); i++ {
				newArray[i] = math.Sqrt(math.Pow(float64(common.Node_form[All_Nodes[i]].Position[0]-NodeNX), 2) + math.Pow(float64(common.Node_form[All_Nodes[i]].Position[1]-NodeNY), 2))
			}
			// 生成新的数组根据新数组的排序变化
			indexes := make([]int, Node_AllArea)
			for i := range indexes {
				indexes[i] = i
			}
			// 使用自定义排序将新数组按升序排列
			units.CustomSort(newArray, indexes)
			// 根据新数组的排序变化生成另一个新数组
			sortedArray := make([]int, Node_AllArea)
			for i, index := range indexes {
				sortedArray[i] = All_Nodes[index]
			}
			sortedArray = sortedArray[1:] //去除距离为0 即交易生成节点本身
			//fmt.Println("交易集生成区域周围节点距离排序数组：", sortedArray)
			//周围节点因距离顺序得分
			for i := 0; i < len(sortedArray); i++ {
				common.Node_form[sortedArray[i]].Score = float64(len(sortedArray) - i)
			}

			//排序其他节点到交易集所在区域坐标生成节点的状态信用评估值
			newArray3 := make([]float64, Node_AllArea)
			for i := 0; i < len(sortedArray); i++ {
				newArray3[i] = common.Node_form[sortedArray[i]].StatCr //用第一步中已经剔除过本身节点的数组进行赋值
			}
			// 生成新的数组根据新数组的排序变化
			indexes2 := make([]int, Node_AllArea)
			for i := range indexes2 {
				indexes2[i] = i
			}
			// 使用自定义排序将新数组按升序排列
			units.CustomSort(newArray3, indexes2)
			// 根据新数组的排序变化生成另一个新数组
			sortedArray2 := make([]int, Node_AllArea)
			for i, index := range indexes2 {
				sortedArray2[i] = All_Nodes[index]
			}
			//倒序处理
			for i := 0; i < len(sortedArray2)/2; i++ {
				// 交换 sortedArray1[i] 和 sortedArray1[len(sortedArray1)-1-i] 的值
				sortedArray2[i], sortedArray2[len(sortedArray2)-1-i] = sortedArray2[len(sortedArray2)-1-i], sortedArray2[i]
			}
			//交易集周围节点因状态信用顺序得分
			for i := 0; i < len(sortedArray2); i++ {
				common.Node_form[sortedArray2[i]].Score = float64(len(sortedArray2) - i)
			}
			//for i := 0; i < len(sortedArray2); i++ {
			//	fmt.Printf("第%d交易集 所在周围节点%d 的得分%d\n", j, common.Node_form[sortedArray2[i]].number-1, common.Node_form[sortedArray2[i]].Score)
			//}
			//处理综合得分 确定多区域共识节点
			newArray4 := make([]float64, Node_AllArea)
			for i := 0; i < len(sortedArray2); i++ {
				newArray4[i] = common.Node_form[sortedArray2[i]].Score
			}
			// 生成新的数组根据新数组的排序变化
			indexes3 := make([]int, Node_AllArea)
			for i := range indexes3 {
				indexes3[i] = i
			}
			// 使用自定义排序将新数组按升序排列
			units.CustomSort(newArray4, indexes3)
			// 根据新数组的排序变化生成另一个新数组
			sortedArray3 := make([]int, Node_AllArea)
			for i, index := range indexes3 {
				sortedArray3[i] = All_Nodes[index]
			}
			//倒序处理
			for i := 0; i < len(sortedArray3)/2; i++ {
				// 交换 sortedArray1[i] 和 sortedArray1[len(sortedArray1)-1-i] 的值
				sortedArray3[i], sortedArray3[len(sortedArray3)-1-i] = sortedArray3[len(sortedArray3)-1-i], sortedArray3[i]
			}
			if len(sortedArray3) > Connum_MaxALL {
				sortedArray3 = sortedArray3[:10] //选出综合得分前Connum_MaxALL的节点作为多区域共识节点
			}
			//fmt.Printf("第%d交易集 选择出的多区域共识节点%d\n", j, sortedArray3)
			ALLNode_Number := rand.Intn(len(sortedArray3)) //从共识节点中随机选一个作为多区域主节点N 进行投票收集与计算 2-Full
			common.Node_form[ALLNode_Number].Full = 2      //作为多区域主节点
			//fmt.Printf("第%d交易 得到的投票值%0.2f\n", j, block_message_body[j].T_vote)
			//Ep1 := 0.5 * float64(len(sortedArray3))
			//本地交易共识判断
			//if block_message_body[j].T_vote > Ep1 {
			//	block_message_body[j].Condition = 1
			//	TSuccess++
			//}
			//多区域投票共识

			for k := 0; k < config.Dataset_sum; k++ {
				if common.Block_message[j].Block_message_body[k].L_Hash != "" {
					Many_T++
					//fmt.Printf("第%d交易集 第%d的交易 的多区域交易数据%s\n", j, k, block_message[j].block_message_body[k].SData[0].EventData)
					//fmt.Printf("第%d交易集 所在区域的交易数据的 多区域交易数据%d %s\n", j, common.Node_form[block_message[j].NAddress].EveNumber, strconv.Itoa(node_form[block_message[j].NAddress].EveNumber))
					for l := 0; l < len(sortedArray3); l++ {
						common.Counttx++
						//fmt.Printf("第%d共识节点的状态信用值%0.2f\n", sortedArray3[l], node_form[sortedArray3[l]].StatCr)
						if common.Block_message[j].Block_message_body[k].SData[0].EventData == strconv.Itoa(common.Node_form[common.Block_message[j].NAddress].EveNumber) && common.Node_form[sortedArray3[l]].Rank == 0 {
							common.Block_message[j].Block_message_body[k].T_vote += 1 * common.Node_form[sortedArray3[l]].StatCr
						}
						if common.Block_message[j].Block_message_body[k].SData[0].EventData != strconv.Itoa(common.Node_form[common.Block_message[j].NAddress].EveNumber) && common.Node_form[sortedArray3[l]].Rank == 0 {
							common.Block_message[j].Block_message_body[k].T_vote -= 1 * common.Node_form[sortedArray3[l]].StatCr
						}
						if common.Node_form[sortedArray3[l]].Rank == 1 {
							common.Block_message[j].Block_message_body[k].T_vote += 2.0 * (float64(rand.Intn(2)) - 0.5) * common.Node_form[sortedArray3[l]].StatCr //随机加减
						}
					}
					//fmt.Printf("第%d交易集 第%d的交易 得到的投票值%0.2f\n", j, k, block_message[j].block_message_body[k].T_vote)
				}
			}
			Ep2 := (1.0 / 3.0) * float64(len(sortedArray3))
			//本地交易共识判断
			for k := 0; k < config.Dataset_sum; k++ {
				if common.Block_message[j].Block_message_body[k].T_vote > Ep2 {
					common.Block_message[j].Block_message_body[k].Condition = 1
					SetTSuccess++
				}
			} //block_message_body_False
			for k := 0; k < config.Dataset_sum; k++ { //整理交易集中共识失败的交易 放到下一轮中继续参与共识或剔除
				if common.Block_message[j].Block_message_body[k].Condition == 0 {
					Set_message_body_False_Number++
					Set_message_body_False = append(Set_message_body_False, common.Block_message[j].Block_message_body[k])
				}
			}
		}
	}
	a2 := 0 //更新多区域交易集中各Condition == 1的交易顺序
	b2 := 0 //统计其中Condition == 1交易的总个数
	for j := 0; j < Set_number; j++ {
		//整理共识成功的交易集 放到新的交易集Set_message_body_Success进行上链
		for k := 0; k < config.Dataset_sum; k++ {
			if common.Block_message[j].Block_message_body[k].Condition == 1 {
				common.Block_message[j].NCondition = 1
				common.Block_message[j].Set_message_body_Success[a2] = common.Block_message[j].Block_message_body[k]
				//fmt.Printf("第%d个通过共识的多区域交易 通过共识的第%d个交易 其地址为%d 状态为%d\n", j, a2, block_message[j].Set_message_body_Success[a2].Region, block_message[j].Set_message_body_Success[a2].Condition)
				a2 += 1
			}
		}
		b2 += a2
		a2 = 0
	}
	fmt.Printf("更新多区域交易集后 其中通过共识的多区域交易有%d个 未通过共识的多区域交易有%d个\n", b2, Many_T-SetTSuccess)
	//fmt.Printf("多区域交易有%d个 通过共识的多区域交易有%d个 未通过共识的多区域交易有%d个\n", Many_T, SetTSuccess, Many_T-SetTSuccess)
	Nmessage_GS = SetTSuccess + TSuccess
	fmt.Printf("总共通过共识的交易有%d个\n", Nmessage_GS)
	//双向锚定与最后上链
	Valid_False := 0   //判断是否锚定验证失败数
	Valid_Success := 0 //判断是否锚定验证成功数
	for i := 0; i < a; i++ {
		for j := 0; j < Set_number; j++ {
			common.Counttx++
			if common.Block_message_local[i].NArea == common.Block_message[j].NArea {
				//fmt.Printf("第%d个本地共识交易集地址%d 第%d个共识交易集地址%d \n", i, common.Block_message_local[i].NArea, j, block_message[j].NArea)
				// 伪随机数生成器
				seed := rand.New(rand.NewSource(42)) // 使用固定的种子，保证伪随机数一致性

				// 简单的密钥对生成（这里只是简单地生成两个伪随机密钥对，真实的密钥对生成会涉及更多的算法和步骤）
				key1 := big.NewInt(0).Rand(seed, big.NewInt(1000))
				key2 := big.NewInt(0).Rand(seed, big.NewInt(1000))

				// 多重签名（使用哈希和密钥进行签名，实际上是简化版本）
				signature1 := sha256.Sum256([]byte(common.Block_message_local[i].NTime_Stamp + fmt.Sprintf("%d", key1)))
				signature2 := sha256.Sum256([]byte(common.Block_message[j].NTime_Stamp + fmt.Sprintf("%d", key2)))

				// 双向锚定：将两组数据与签名进行结合，创建双向锚定
				anchor1 := fmt.Sprintf("%s|%x", common.Block_message_local[i].NTime_Stamp, signature1)
				anchor2 := fmt.Sprintf("%s|%x", common.Block_message[j].NTime_Stamp, signature2)

				// 验证双向锚定
				node.TrackMemUsage("ModuleAnchor-Start")
				// 验证锚定1
				isValidAnchor1 := VerifyAnchor(anchor1, common.Block_message_local[i].NTime_Stamp, key1, signature1)
				// 验证锚定2
				isValidAnchor2 := VerifyAnchor(anchor2, common.Block_message[j].NTime_Stamp, key2, signature2)
				node.TrackMemUsage("ModuleAnchor-End")

				// 输出验证结果
				if isValidAnchor1 && isValidAnchor2 {
					//fmt.Printf("第%d个本地共识交易集与第%d个共识交易集锚点已成功连接并验证\n", i, j)
					Valid_Success += 1
				} else {
					//fmt.Println("锚点验证失败未建立连接.")
					Valid_False += 1
				}
			}
		}
	}
	if Valid_False == 0 {
		fmt.Printf("所有本地交易集与多区域交易集锚定成功 一共成功%d次\n", Valid_Success)
	} else {
		fmt.Printf("锚点验证成功%d次 失败未建立连接%d次\n", Valid_Success, Valid_False)
	}

	//上链步骤
	//其次本地交易集赋值到common.Chain_message 首先多区域交易集赋值到chain_message
	for i := 0; i < a; i++ {
		common.Chain_message = append(common.Chain_message, common.Block_message_local[i])
	}

	//其次本地交易集赋值到common.Chain_message
	for i := 0; i < Set_number; i++ {
		common.Chain_message = append(common.Chain_message, common.Block_message[i])
	}
	Node_number := make([]int, a+Set_number) //共识对应节点数
	for k := 0; k < len(common.Chain_message); k++ {
		common.Chain_message[k].Number = common.Node_form[Node_number[k]].Number
		//fmt.Println(common.Chain_message[k].Number)
		common.Block_make_point = append(common.Block_make_point, common.Chain_message[k].Number) //保存区块构建节点编号（原始节点信息）

		newBlock := GenerateBlock(common.Node_form[common.Chain_message[k].Number].General_block[len(common.Node_form[common.Chain_message[k].Number].General_block)-1], config.Nmessage, common.Node_form[common.Chain_message[k].Number].Address) //产生区块

		Main_chain = append(Main_chain, newBlock)    //追加区块
		for j := 0; j < len(common.Node_form); j++ { //全网节点同步到主链上
			common.Node_form[j].General_block = append(common.Node_form[j].General_block, newBlock)
		}

		General_safe_number = General_safe_number + 1 //共识成功次数加1
		General_safe_number_temp = General_safe_number_temp + 1
	}

	node.TrackMemUsage("ModuleConsensus-end")
}

// 验证函数：验证锚定点是否有效
func VerifyAnchor(anchor, originalData string, key *big.Int, signature [32]byte) bool {

	// 提取锚定中的数据和签名部分
	parts := strings.Split(anchor, "|")
	if len(parts) != 2 {
		return false
	}

	data := parts[0]
	expectedSignature := parts[1]

	// 重新计算签名并比较
	calculatedSignature := sha256.Sum256([]byte(data + fmt.Sprintf("%d", key)))

	return fmt.Sprintf("%x", calculatedSignature) == expectedSignature

}
