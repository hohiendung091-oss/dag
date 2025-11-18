package common

import (
	"LMNLDAG/config"
	"LMNLDAG/models"
	"time"
)

var (
	Block_message_body       = make([]models.Ebody, config.Nmessage, config.Nmessage)                                             //交易体信息
	Block_message_body_False = make([]models.Ebody, config.Nmessage, config.Nmessage)                                             //共识失败的交易
	Set_message_body_False   = make([]models.Ebody, config.Nmessage, config.Nmessage)                                             //交易集中共识失败的交易
	Set_message_body_Success = make([]models.Ebody, config.Nmessage+config.Dataset_amount, config.Nmessage+config.Dataset_amount) //交易集中共识成功的交易
	Node_sum                 = config.SN_number + config.RN_number + config.NN_number + config.Bad_number                         //节点数
	//Prepare_noise            = make([]Prepare, node_sum, node_sum)                        //预准备消息
	//Commit_noise             = make([]Commit, node_sum, node_sum)                         //预确认消息
	VoteNodesPool            = make([]models.Node, Node_sum, Node_sum)                                                                //投票节点池
	StarNodesPool            = make([]models.Node, config.StarNodes_number, config.StarNodes_number)                                  //竞选节点池
	SuperStarNodesPool       = make([]models.Node, config.SuperStarNode_number, config.SuperStarNode_number)                          //超级节点池
	Blockchain               []models.Block                                                                                           // 存放区块数据
	Node_form                = make([]models.Node, Node_sum, Node_sum)                                                                //初始化节点信息
	Block_message            = make([]models.Message, 2*(config.Nmessage/config.Dataset_sum), 2*(config.Nmessage/config.Dataset_sum)) //多区域交易集区块交易集合
	Block_message_local      = make([]models.Message, 2*(config.Nmessage/config.Dataset_sum), 2*(config.Nmessage/config.Dataset_sum)) //本地区域区块交易集合
	Block_make_point         []int                                                                                                    //构建区块时主节点编号 在原始节点中的信息
	Miner_number             = 0                                                                                                      //区块生成序号
	Tra_time                 time.Time                                                                                                //区块上链时间
	Attatck_number           = 0                                                                                                      //恶意攻击成功次数
	Attatck_number_temp      = 0                                                                                                      //观测点之间的恶意攻击次数
	Safe_number              = 0                                                                                                      //共识成功次数
	Tokens_select_temp       = 0                                                                                                      //选举次数统计
	Safe_number_temp         = 0                                                                                                      //观测点之间的共识成功次数
	Node_form_attack_address = make([]models.Node, config.Bad_number, config.Bad_number)                                              //恶意节点数量
	Result_tps               = make([]float64, config.Block_number, config.Block_number)                                              //每次区块共识的TPS
	Result_delay             = make([]float64, config.Block_number, config.Block_number)                                              //每次区块共识的延迟
	Resul_exchange           = make([]float64, config.Block_number, config.Block_number)                                              //每次区块共识的通信次数
	Connum_Max               = 50                                                                                                     //单区域共识节点数
	Connum_MaxALL            = 50                                                                                                     //多区域共识节点数
	Chain_message            = make([]models.Message, 0, config.Nmessage+config.Dataset_amount)                                       //上链交易集
	W1                       = 0.5                                                                                                    //节点自身物理状态权重
	W2                       = 0.5                                                                                                    //节点之间通信状态权重
	W3                       = 0.2                                                                                                    //共识验证次数权重
	W4                       = 0.2                                                                                                    //成功达成交易权重
	W5                       = 0.6                                                                                                    //未成功达成交易权重
	A1                       = 0.2                                                                                                    //
	A2                       = 0.5                                                                                                    //A1A2为划分三个等级的两个范围阈值
	K                        = 6                                                                                                      //通信阶层
	T_r                      = 100                                                                                                    //交易请求间隔时间（对比）
	T_p                      = 100                                                                                                    //交易请求间隔时间（对比）
	Classification_2         = config.Classification_1                                                                                //共识投票周期 与classification_1差距不能过大
	Connect_time             = 0.1                                                                                                    //网络传输所消耗时间
	Connect_waste            = 0.85                                                                                                   //网络传输所需消耗
	General_safe_number      = 0                                                                                                      //共识成功次数
	General_safe_number_temp = 0                                                                                                      //观测点之间的共识成功次数
	//Round                       = 0//轮数
	Side_chain           []models.Block //存放区块数据 侧链
	Main_chain           []models.Block //主链 紧急消息存放  固定节点 普通消费
	Chian_message_number = 0            //上链的交易数量 已共识交易量(可含有空交易)
	Counttx              = 0
	Nmessage_GS          = 0     //通过共识的交易数
	Time_score           float64 //延时时间
	Event                = make([]models.Ebody, config.Nmessage)
)
