package snowflake

//第三方库存放
import (
	sf "github.com/bwmarrin/snowflake"
	"time"
)

// 雪花算法
var node *sf.Node

func Init(startTime string, machineID int64) (err error) {
	var st time.Time //定义时间因子从哪一年开始
	st, err = time.Parse("2006-01-02", startTime)
	if err != nil {
		return
	}
	sf.Epoch = st.UnixNano() / 1000000
	node, err = sf.NewNode(machineID)
	return
}
func GenID() int64 {
	//生成id值
	return node.Generate().Int64()
}
