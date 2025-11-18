package node

import (
	"LMNLDAG/common"
	"LMNLDAG/config"
	"math/rand"
	"time"
)

// 定义函数 node_move 实现节点运动
func Node_move() {

	TrackMemUsage("ModuleNodemove-Start")
	//fmt.Printf("移动后\n")
	for k := 0; k < len(common.Node_form); k++ {
		rand.Seed(time.Now().UnixNano())
		time.Sleep(time.Millisecond)
		if temp := rand.Intn(2); temp == 0 { //产生0或1的随机数 节点随机选择方向改进
			common.Node_form[k].Position[0] = common.Node_form[k].Position[0] + common.Node_form[k].Speed[0]
			if common.Node_form[k].Speed[0] > 0 {
				common.Node_form[k].Direction = 0
			} else if common.Node_form[k].Speed[0] < 0 {
				common.Node_form[k].Direction = 180
			}
		} else {
			common.Node_form[k].Position[1] = common.Node_form[k].Position[1] + common.Node_form[k].Speed[1]
			if common.Node_form[k].Speed[1] > 0 {
				common.Node_form[k].Direction = 90
			} else if common.Node_form[k].Speed[1] < 0 {
				common.Node_form[k].Direction = 270
			}
		}
		if common.Node_form[k].Position[0] > 1000 { //X轴越界处理
			common.Node_form[k].Position[0] = 1000
			common.Node_form[k].Speed[0] = -1 * common.Node_form[k].Speed[0]
		} else if common.Node_form[k].Position[0] < 0 {
			common.Node_form[k].Position[0] = 0
			common.Node_form[k].Speed[0] = -1 * common.Node_form[k].Speed[0]
		}
		if common.Node_form[k].Position[1] > 1000 { //Y轴越界处理
			common.Node_form[k].Position[1] = 1000
			common.Node_form[k].Speed[1] = -1 * common.Node_form[k].Speed[1]
		} else if common.Node_form[k].Position[1] < 0 {
			common.Node_form[k].Position[1] = 0
			common.Node_form[k].Speed[1] = -1 * common.Node_form[k].Speed[1]
		}
		new_region := Determine_location(common.Node_form[k].Position[0], common.Node_form[k].Position[1]) //节点所属位置进行确认
		if common.Node_form[k].Region == new_region {
			common.Node_form[k].Stay_time = common.Node_form[k].Stay_time + 1 //一直则增加停留的时间
		} else {
			common.Node_form[k].Stay_time = 0                           //停留时间清零
			common.Node_form[k].Last_regin = common.Node_form[k].Region //节点更换上一个与当前的位置
			common.Node_form[k].Region = new_region
		}

		switch {
		case k < config.SN_number:
			//fmt.Printf("移动节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", node_form[k].position[0], node_form[k].position[1], node_form[k].region, node_form[k].speed[0], node_form[k].speed[1])
		case k >= config.SN_number && k < config.SN_number+config.RN_number:
			//fmt.Printf("静止节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", node_form[k].position[0], node_form[k].position[1], node_form[k].region, node_form[k].speed[0], node_form[k].speed[1])
		case k >= config.SN_number+config.RN_number && k < config.SN_number+config.RN_number+config.NN_number:
			//fmt.Printf("新生节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", node_form[k].position[0], node_form[k].position[1], node_form[k].region, node_form[k].speed[0], node_form[k].speed[1])
		case k >= config.SN_number+config.RN_number+config.NN_number && k < config.SN_number+config.RN_number+config.NN_number+config.Bad_number:
			//fmt.Printf("恶意节点 x=%d,y=%d %d xspeed=%d,yspeed=%d\n", node_form[k].position[0], node_form[k].position[1], node_form[k].region, node_form[k].speed[0], node_form[k].speed[1])
		}
	}
	TrackMemUsage("ModuleNodemove-End")
}

// 定义函数 Region_Adjustment 实现异构动态节点自适应区域划分
func Region_Adjustment() {
	TrackMemUsage("ModuleRegionADJ-Start")
	var AreaStat [26]float64 //各区域物理通信状态值总和
	var D_Area [26]float64   //各区域均衡负载度
	var N_Area [26]int       //各区域节点数量
	for i := 1; i < 26; i++ {
		for k := 0; k < len(common.Node_form); k++ {
			if common.Node_form[k].Region == i {
				AreaStat[i] += common.Node_form[k].Stat
				N_Area[i] += 1
			}
		}
		if N_Area[i] != 0 {
			D_Area[i] = (float64(N_Area[i]) / AreaStat[i]) * 100
		}
		//fmt.Printf("区域%d的节点数量=%d 均衡负载度=%0.2f\n", i, N_Area[i], D_Area[i])
	}
	TrackMemUsage("ModuleRegionADJ-End")
}

// 定义函数 Determine_location 生成节点所属区域编号
func Determine_location(temp_x int, temp_y int) int {
	var Area_x int = temp_x/200 + 1
	var Area_y int = temp_y/200 + 1
	var region1 int
	if Area_y == 0 && Area_x != 0 {
		if Area_x == 6 {
			region1 = Area_x - 1
		}
		if Area_x != 6 {
			region1 = Area_x
		}
	}
	if Area_x == 0 && Area_y != 0 {
		if Area_y == 6 {
			region1 = (Area_y-1)*5 + 1
		}
		if Area_y != 6 {
			region1 = Area_y*5 + 1
		}
	}
	if Area_x == 0 && Area_y == 0 {
		region1 = 1
	}
	if Area_x != 0 && Area_y != 0 {
		if Area_x == 6 {
			region1 = 5*(Area_y-1) + Area_x - 1
		}
		if Area_y == 6 {
			region1 = 5*(Area_y-2) + Area_x - 1
		}
		if Area_y != 6 && Area_x != 6 {
			region1 = 5*(Area_y-1) + Area_x
		}
	}
	return region1
}
