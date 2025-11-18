package config

const (
	SN_number              = 700                              //移动节点
	RN_number              = 200                              //静态节点
	NN_number              = 0                                //新生节点
	Bad_number             = 100                              //恶意节点数量 攻击构建区块节点 50
	Deal_amount            = 100                              //区块交易数上限  deal_sum/deal_amount为区块总数
	Difficulty             = 1                                //difficulty 代表难度系数  所产生的 Hash 前导0个数
	Adv_difficulty         = 1                                // difficult下降程度
	Check_point            = 10                               //检查点协议
	Tokens_day             = 8                                //重新选举周期，小于或等于deal_sum/deal_amount为区块总数
	Tokens_init            = 10                               //节点初始的tokens均小于tokens_init
	Bad_tokens_init        = 10                               //恶意节点的初始化tokens 累积攻击500
	Nmessage               = 1000                             //交易数量200
	Dataset_sum            = 25                               //本地交易集中交易量
	Block_number           = 10                               //区块数量100
	General_message_number = 0.7                              //普通消息的区块数量占比  紧急消息的区块数量占比为1-General_message_number 两者的和为总区块
	StarNodes_number       = 40                               //竞选节点数量 需要小于节点数 216
	SuperStarNode_number   = 30                               //超级节点数量 需要小于竞选节点数量 小于非超级节点数 要大于10 174
	Repeat_times           = 1                                //重复次数6
	Start_cal              = 0                                //多少个区块后计算指标（存在恶意节点时）
	Dataset_amount         = Dataset_sum                      //单个交易集中所要的交易量
	Dataset_amount1        = Nmessage / Dataset_sum           //本地交易集中交易量
	Classification_1       = Dataset_amount + Dataset_amount1 //父节点投票与响应周期
	Check_id_time          = 0.001                            //节点验证时间
)
