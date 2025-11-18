package models

type Node struct { //定义节点信息
	Number            int     //节点编号
	Block             []Block //完整区块链
	Address           string  //生成地址
	Validator_key     string  //生成密钥
	Temp_block        Block   //临时区块-作为验证信息用
	Rank              int     //节点类型 0-正常节点，1-恶意节点
	Full              int     //是否为主节点 0-不是主节点 1-是单区域主节点 2-是多区域主节点
	Object_approval   int     //节点投出赞成票的节点  在原始节点中的信息 number
	Object_opposition int     //节点投出反对票的节点  在原始节点中的信息 number
	Speed             [2]int  //节点运动速度
	Direction         int     //节点运动方向
	Position          [2]int  //节点位置
	Region            int     //节点所属区域编号
	Last_regin        int     //节点前一个所属区域编号
	Stay_time         int     //节点在区域内停留的时间 区块数
	Waste_time        float64 //节点生成区块所需时间 由节点累计等级数值与节点当前信用值共同影响
	//vote                 int     //选票信息
	//id                   bool    //false-恶意节点,ture-正常节点
	General_block []Block //节点本地存储的区块链
	HisStatCr     float64 //历史累积状态信用值
	OffCount      int     //离线次数
	OffTime       float64 //离线时间
	Delay         float64 //延时时间
	ComPow        float64 //算力大小
	Storage       float64 //功耗情况
	PowCon        float64 //可用存储
	VerCount      int     //参与共识验证次数
	ConTran       int     //验证达成共识交易的数量
	UnsuccTran    int     //生成交易未达成共识的数量
	Stat          float64 //状态评估值
	Cr            float64 //信用评估值
	StatCr        float64 //状态信用评估值
	Grade         int     //状态信用等级 1-诚实节点  2-一般节点  3-恶意节点

	Score       float64 //父节点选择过程中的得分
	EvePosition string  //区域内发生事件的节点位置
	EveNumber   int     //区域内发生事件的重要程度
}
