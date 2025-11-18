package models

import "LMNLDAG/config"

type Message struct { //多区域交易集结构
	NArea              int                          //交易集所属区域
	NTime_Stamp        string                       //创建交易集的时间戳
	Number             int                          //交易集内交易数量
	NCondition         int                          //交易集状态 待验证交易集、待共识交易集、已共识交易集
	NL_Hash            string                       //尾哈希 交易集自身哈希值
	NF_Hash            string                       //头哈希 连接到上一个交易集的哈希
	NAddress           int                          //数据存储地址
	Block_message_body [config.Dataset_amount]Ebody //交易集个体
	//EveNumber   string     //区域内发生事件的重要程度
	Block_message_bodylocal  [config.Dataset_amount1]Ebody //本地交易集个体
	Set_message_body_Success [config.Dataset_amount]Ebody  //通过共识的交易集个体
}

type Ebody struct { //交易结构
	Region     int    //交易所属区域
	Condition  int    //待验证状态Condition（0），待共识状态Condition（1），通过共识状态Condition（2）
	Time_Stamp string //时间戳，记录新交易发起以及上传至网关的时间点）
	L_Hash     string //尾哈希 交易自身哈希值
	F_Hash     string //头哈希 连接到上一个交易的哈希
	Address    int    //数据存储地址，该数据交易中的所有数据信息在网关中存储的物理地址

	SData [1]LNData //交易节点数据，包括节点标识符（DT）、数据所属区域类型（AreaType）、数据采集时间戳（Time）、数据类型（DataType）和数据事件（EventData）

	NodeID   int     //交易所属节点
	Index    int     //在创建者创建的交易集序列中的索引
	ECreator string  //创造者的公钥（数字签名）
	T_vote   float64 //交易票数

}

type LNData struct {
	DT        int    //节点编号/标识符
	AreaType  int    //数据所属区域类型 1-单一区域/2-多区域
	Time      string //节点采集数据时间戳
	DataType  int    //节点事件类型 单一(1-碰撞/2-着火/3-违规/4-其他) 多区域(5-事件严重程度)
	EventData string //单一(事件位置) 多区域(事件严重程度)
	Area      string //事件具体坐标
}

type WGMessage struct {
	Block_message []Message
}
