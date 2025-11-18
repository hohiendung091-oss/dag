package core

import (
	"LMNLDAG/common"
	"LMNLDAG/config"
	"LMNLDAG/models"
	"LMNLDAG/units"
	"fmt"
	"strconv"
	"time"

	"github.com/davecgh/go-spew/spew"
)

// 定义函数generateBlock 生成新区块
func GenerateBlock(oldBlock models.Block, Nmessage int, address string) models.Block {
	var newBlock models.Block //新区块

	t := time.Now()                     //获取当前时间
	newBlock.Index = oldBlock.Index + 1 //区块的增加，index也加一
	newBlock.Timestamp = t.String()     //时间戳
	newBlock.Bike = Nmessage            //区块链内交易数量
	newBlock.PrevHash = oldBlock.Hash   //新区块的PrevHash存储上一个区块的Hash
	newBlock.Validator_key = address    //验证者地址
	for i := 0; ; i++ {                 //通过循环改变 Nonce
		hex := fmt.Sprintf("%x", i) //获得字符串形式 Nonce
		newBlock.Nonce = hex        //Nonce赋值给newBlock.Nonce
		// 判断Hash的前导0个数，是否与难度系数一致
		if !IsHashValid(calculateBlockHash(newBlock), config.Difficulty-config.Adv_difficulty) { //difficulty-adv_difficulty 表示主节点会在计算哈希时降低难度值
			//fmt.Println(calculateBlockHash(newBlock), " do more work!") //继续挖矿中
			time.Sleep(time.Second) //暂停一秒
			continue
		} else {
			//a += 1
			//fmt.Printf("第%d区块上链(计算哈希赋值)：", a)
			//fmt.Println(calculateBlockHash(newBlock), " work done!") //挖矿成功
			newBlock.Hash = calculateBlockHash(newBlock) //重新计算hash并赋值
			time.Sleep(time.Microsecond)                 //暂停一微秒
			break
		}
	}
	return newBlock //返回新区块
}

// 定义函数make_genesisBlock 实现创世区块添加
func Make_genesisBlock() {
	fmt.Printf("创世区块创建...\n")
	t := time.Now()                //创世区块创建
	genesisBlock := models.Block{} //创建创世区块
	genesisBlock = models.Block{0, t.String(), 0, calculateBlockHash(genesisBlock), "", "", ""}
	spew.Dump(genesisBlock)                       //显示创世区块的信息
	Side_chain = append(Side_chain, genesisBlock) //追加创世区块
	Main_chain = append(Main_chain, genesisBlock)
	for i := 0; i < len(common.Node_form); i++ {
		common.Node_form[i].General_block = append(common.Node_form[i].General_block, genesisBlock) //节点同步 追加创世区块 即每个节点现有一个最开始的区块
	}
	fmt.Printf("创世区块创建完毕\n")
}

// 定义函数calculateBlockHash 生成区块Hash值
func calculateBlockHash(block models.Block) string {
	var temp string
	for i := 0; i < block.Bike; i++ {
		temp = temp + strconv.Itoa(block.Bike)
	}
	record := string(block.Index) + block.Timestamp + temp + block.PrevHash //区块内其他信息作为字符串   strconv.Itoa 整形变字符串
	return units.CalculateHash(record)                                      //调用函数calculateHash 生成Hash值
}
