package models

type Block struct { //Block 代表组成区块链的每一个块的数据模型    //PRE-PREPARE 信息结构
	Index         int    //区块链中数据记录的位置
	Timestamp     string //时间戳，是自动确定的，并且是写入数据的时间
	Bike          int    //交易信息 Bike就是一定区域内的节点数量
	Hash          string //是代表这个数据记录的SHA256标识符
	PrevHash      string //是链中上一条记录的SHA256标识符
	Nonce         string //PoW中符合条件的数字
	Validator_key string //验证节点密钥
}

type Area struct {
	Node []Node //区域内全部节点
}
