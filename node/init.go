package node

import (
	"LMNLDAG/common"
	"LMNLDAG/config"
	"LMNLDAG/models"
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// 定义函数node_init 节点初始化
func Node_init() {
	TrackMemUsage("ModuleNodeinit-Start")
	var (
		SN_pool []models.Node //移动节点池
		RN_pool []models.Node //静止节点池
		NN_pool []models.Node //新生节点池
		EV_pool []models.Node //恶意节点池
	)
	//节点信息初始化
	fmt.Printf("节点信息初始化\n")
	Stat_max := 0.0
	Cr_max := 0.0
	for i := 0; i < common.Node_sum; i++ { //节点信息初始化
		common.Node_form[i].Number = i + 1                         //节点编号
		temp_string := strconv.Itoa(i + 1)                         //转成string
		common.Node_form[i].Address = temp_string                  //生成节点身份地址为节点编号
		common.Node_form[i].Validator_key = temp_string            //生成节点身份地址为节点秘钥
		common.Node_form[i].Stay_time = 0                          //停留时间(区块数)
		common.Node_form[i].Waste_time = 0.001                     //节点生成区块所需时间
		time.Sleep(time.Millisecond)                               //暂停一秒 确保随机值不同
		rand.Seed(time.Now().UnixNano())                           //速度10-20不等
		if speed_direction := rand.Intn(2); speed_direction == 0 { //产生0或1的随机数 节点随机选择方向改进
			common.Node_form[i].Speed[0] = 10 + rand.Intn(10)
			common.Node_form[i].Speed[1] = 10 + rand.Intn(10)
		} else {
			common.Node_form[i].Speed[0] = -1 * (10 + rand.Intn(10))
			common.Node_form[i].Speed[1] = -1 * (10 + rand.Intn(10))
		}
		common.Node_form[i].OffCount = 1 + rand.Intn(10)                                                                                                                                                                                             //离线次数
		common.Node_form[i].OffTime = float64(1+rand.Intn(50)) / 100                                                                                                                                                                                 //通信延时
		common.Node_form[i].ComPow = float64(10 + rand.Intn(50))                                                                                                                                                                                     //算力大小
		common.Node_form[i].Storage = float64(5 + rand.Intn(5))                                                                                                                                                                                      //功耗情况
		common.Node_form[i].PowCon = float64(10 + rand.Intn(5))                                                                                                                                                                                      //可用存储
		common.Node_form[i].Stat = common.W1*(common.Node_form[i].ComPow+common.Node_form[i].Storage+common.Node_form[i].PowCon) - common.W2*common.W2*(float64(common.Node_form[i].OffCount)+common.Node_form[i].OffTime+common.Node_form[i].Delay) //状态评估值
		if common.Node_form[i].Stat > Stat_max {
			Stat_max = common.Node_form[i].Stat //最大状态评估值
		}

		common.Node_form[i].VerCount = 0                                                                                                                                              //参与共识验证的次数
		common.Node_form[i].ConTran = 0                                                                                                                                               //验证达成共识交易的数量
		common.Node_form[i].UnsuccTran = 0                                                                                                                                            //生成交易未达成共识的数量
		common.Node_form[i].Cr = common.W3*float64(common.Node_form[i].VerCount) + common.W4*float64(common.Node_form[i].ConTran) + common.W5*float64(common.Node_form[i].UnsuccTran) //信用评估值
		if common.Node_form[i].Cr > Cr_max {
			Cr_max = common.Node_form[i].Cr //最大信用评估值
		}

		common.Node_form[i].HisStatCr = 0.0 //上一轮历史累积状态信用值
		//node_form[i].StatCr = Y1*node_form[i].HisStatCr + Y2*node_form[i].Cr/Cr_max + Y3*node_form[i].Stat/Stat_max //状态信用评估计算
	}
	for i := 0; i < common.Node_sum; i++ {
		switch {
		case i < config.SN_number:
			common.Node_form[i].Rank = 0                                     //移动节点
			common.Node_form[i].StatCr = common.Node_form[i].Stat / Stat_max //初始状态信用评估值 由于还未进行共识 仅以物理通信状态作为依据
			common.Node_form[i].HisStatCr = common.Node_form[i].StatCr
			if common.Node_form[i].StatCr >= common.A2 {
				common.Node_form[i].Grade = 1 //诚实节点
			}
			if common.Node_form[i].StatCr >= common.A1 && common.Node_form[i].StatCr < common.A2 {
				common.Node_form[i].Grade = 2 //一般节点
			}
			if common.Node_form[i].StatCr < common.A1 {
				common.Node_form[i].Grade = 3 //异常节点
			}
			//fmt.Printf("node_form[%d].StatCr=%.2f node_form[%d].Grade=%d\n", i, node_form[i].StatCr, i, node_form[i].Grade)
			SN_pool = append(SN_pool, common.Node_form[i])
		case i >= config.SN_number && i < config.SN_number+config.RN_number:
			common.Node_form[i].Rank = 0 //留守节点
			common.Node_form[i].Speed[0] = 0
			common.Node_form[i].Speed[1] = 0
			common.Node_form[i].StatCr = common.Node_form[i].Stat / Stat_max //初始状态信用评估值 由于还未进行共识 仅以物理通信状态作为依据
			common.Node_form[i].HisStatCr = common.Node_form[i].StatCr
			if common.Node_form[i].StatCr >= common.A2 {
				common.Node_form[i].Grade = 1 //诚实节点
			}
			if common.Node_form[i].StatCr >= common.A1 && common.Node_form[i].StatCr < common.A2 {
				common.Node_form[i].Grade = 2 //一般节点
			}
			if common.Node_form[i].StatCr < common.A1 {
				common.Node_form[i].Grade = 3 //异常节点
			}
			//fmt.Printf("node_form[%d].StatCr=%.2f node_form[%d].Grade=%d\n", i, node_form[i].StatCr, i, node_form[i].Grade)
			RN_pool = append(RN_pool, common.Node_form[i])
		case i >= config.SN_number+config.RN_number && i < config.SN_number+config.RN_number+config.NN_number:
			common.Node_form[i].Rank = 0 //新生节点
			common.Node_form[i].Region = 0
			common.Node_form[i].Last_regin = 0
			common.Node_form[i].StatCr = common.Node_form[i].Stat / Stat_max //初始状态信用评估值 由于还未进行共识 仅以物理通信状态作为依据
			common.Node_form[i].HisStatCr = common.Node_form[i].StatCr
			if common.Node_form[i].StatCr >= common.A2 {
				common.Node_form[i].Grade = 1 //诚实节点
			}
			if common.Node_form[i].StatCr >= common.A1 && common.Node_form[i].StatCr < common.A2 {
				common.Node_form[i].Grade = 2 //一般节点
			}
			if common.Node_form[i].StatCr < common.A1 {
				common.Node_form[i].Grade = 3 //异常节点
			}
			//fmt.Printf("node_form[%d].StatCr=%.2f node_form[%d].Grade=%d\n", i, node_form[i].StatCr, i, node_form[i].Grade)
			NN_pool = append(NN_pool, common.Node_form[i])
		case i >= config.SN_number+config.RN_number+config.NN_number && i < config.SN_number+config.RN_number+config.NN_number+config.Bad_number:
			common.Node_form[i].Rank = 1                                     //恶意节点 生成数据随机
			common.Node_form[i].StatCr = common.Node_form[i].Stat / Stat_max //初始状态信用评估值 由于还未进行共识 仅以物理通信状态作为依据
			common.Node_form[i].HisStatCr = common.Node_form[i].StatCr
			if common.Node_form[i].StatCr >= common.A2 {
				common.Node_form[i].Grade = 1 //诚实节点
			}
			if common.Node_form[i].StatCr >= common.A1 && common.Node_form[i].StatCr < common.A2 {
				common.Node_form[i].Grade = 2 //一般节点
			}
			if common.Node_form[i].StatCr < common.A1 {
				common.Node_form[i].Grade = 3 //异常节点
			}
			//fmt.Printf("node_form[%d].StatCr=%.2f node_form[%d].Grade=%d\n", i, node_form[i].StatCr, i, node_form[i].Grade)
			EV_pool = append(EV_pool, common.Node_form[i])
		}
	}
	//设置初始位置  1000*1000，一共25个方格(固定节点数)
	//fmt.Printf("初始位置\n")
	for i := 0; i < len(SN_pool); i++ { //设置移动节点 位置随机生成
		time.Sleep(time.Millisecond) //暂停 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_x_SN := rand.Intn(1000)
		SN_pool[i].Position[0] = temp_x_SN
		time.Sleep(time.Millisecond) //暂停一秒 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_y_SN := rand.Intn(1000)
		SN_pool[i].Position[1] = temp_y_SN
		SN_pool[i].Region = Determine_location(SN_pool[i].Position[0], SN_pool[i].Position[1])
		SN_pool[i].Last_regin = Determine_location(SN_pool[i].Position[0], SN_pool[i].Position[1])
		//fmt.Printf("移动节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", SN_pool[i].Position[0], SN_pool[i].Position[1], SN_pool[i].Region SN_pool[i].speed[0], SN_pool[i].speed[1])
	}
	for i := 0; i < common.Node_sum; i++ { //同步
		for k := 0; k < len(SN_pool); k++ {
			if common.Node_form[i].Number == SN_pool[k].Number {
				common.Node_form[i] = SN_pool[k]
			}
		}
	}
	for i := 0; i < len(RN_pool); i++ { //设置静止节点 位置随机生成
		time.Sleep(time.Millisecond) //暂停 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_x_RN := rand.Intn(1000)
		RN_pool[i].Position[0] = temp_x_RN
		time.Sleep(time.Millisecond) //暂停一秒 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_y_RN := rand.Intn(1000)
		RN_pool[i].Position[1] = temp_y_RN
		RN_pool[i].Region = Determine_location(RN_pool[i].Position[0], RN_pool[i].Position[1])
		RN_pool[i].Last_regin = Determine_location(RN_pool[i].Position[0], RN_pool[i].Position[1])
		//fmt.Printf("静止节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", RN_pool[i].Position[0], RN_pool[i].Position[1], RN_pool[i].Region RN_pool[i].speed[0], RN_pool[i].speed[1])
	}
	for i := 0; i < common.Node_sum; i++ { //同步
		for k := 0; k < len(RN_pool); k++ {
			if common.Node_form[i].Number == RN_pool[k].Number {
				common.Node_form[i] = RN_pool[k]
			}
		}
	}
	for i := 0; i < len(NN_pool); i++ { //设置新生节点 位置随机生成
		time.Sleep(time.Millisecond) //暂停 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_x_NN := rand.Intn(1000)
		NN_pool[i].Position[0] = temp_x_NN
		time.Sleep(time.Millisecond) //暂停一秒 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_y_NN := rand.Intn(1000)
		NN_pool[i].Position[1] = temp_y_NN
		NN_pool[i].Region = Determine_location(NN_pool[i].Position[0], NN_pool[i].Position[1])
		NN_pool[i].Last_regin = Determine_location(NN_pool[i].Position[0], NN_pool[i].Position[1])
		//fmt.Printf("新生节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", NN_pool[i].Position[0], NN_pool[i].Position[1], NN_pool[i].Region NN_pool[i].speed[0], NN_pool[i].speed[1])
	}
	for i := 0; i < common.Node_sum; i++ { //同步
		for k := 0; k < len(NN_pool); k++ {
			if common.Node_form[i].Number == NN_pool[k].Number {
				common.Node_form[i] = NN_pool[k]
			}
		}
	}
	for i := 0; i < len(EV_pool); i++ { //设置恶意节点 位置随机生成
		time.Sleep(time.Millisecond) //暂停 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_x_EV := rand.Intn(1000)
		EV_pool[i].Position[0] = temp_x_EV
		time.Sleep(time.Millisecond) //暂停一秒 确保随机值不同
		rand.Seed(time.Now().UnixNano())
		temp_y_EV := rand.Intn(1000)
		EV_pool[i].Position[1] = temp_y_EV
		EV_pool[i].Region = Determine_location(EV_pool[i].Position[0], EV_pool[i].Position[1])
		EV_pool[i].Last_regin = Determine_location(EV_pool[i].Position[0], EV_pool[i].Position[1])
		//fmt.Printf("恶意节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", EV_pool[i].Position[0], EV_pool[i].Position[1], EV_pool[i].Region EV_pool[i].speed[0], EV_pool[i].speed[1])
	}
	for i := 0; i < common.Node_sum; i++ { //同步
		for k := 0; k < len(EV_pool); k++ {
			if common.Node_form[i].Number == EV_pool[k].Number {
				common.Node_form[i] = EV_pool[k]
			}
		}
	}
	TrackMemUsage("ModuleNodeinit-End")
}

// 调试函数：测试node_init函数
func TestNodeInit() {
	fmt.Println("开始测试 node_init 函数...")

	// 调用节点初始化
	Node_init()

	// 检查初始化结果
	fmt.Printf("节点总数: %d\n", len(common.Node_form))
	fmt.Printf("移动节点数: %d\n", config.SN_number)
	fmt.Printf("静止节点数: %d\n", config.RN_number)
	fmt.Printf("新生节点数: %d\n", config.NN_number)
	fmt.Printf("恶意节点数: %d\n", config.Bad_number)

	// 检查前几个节点的基本信息
	for i := 0; i < 5 && i < len(common.Node_form); i++ {
		node := common.Node_form[i]
		fmt.Printf("节点 %d: 地址=%s, 等级=%d, 区域=%d, 位置=(%d,%d), 速度=(%d,%d)\n",
			node.Number, node.Address, node.Grade, node.Region,
			node.Position[0], node.Position[1], node.Speed[0], node.Speed[1])
	}

	fmt.Println("node_init 函数测试完成")
}
