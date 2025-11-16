package main

/*单个ping不返回结果
PS C:\Users\xx\gotree\littlemod> go run main.go
2025/05/04 16:23:35 (0) www.baidu.com 来自 183.2.172.177 的回复：字节=32 时间=2 TTL=52
2025/05/04 16:23:35 (1) cn.bing.com 来自 202.89.233.101 的回复：字节=32 时间=33 TTL=116
执行成功
time cost = 1.0151528s
*/
import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"net"
	"time"
)

func timeCost(start time.Time) {
	tc := time.Since(start)
	fmt.Printf("time cost = %v\n", tc)
}

var (
	helpFlag bool
	timeout  int64 = 1000 // 耗时
	size     int   = 32   // 大小
	count    int   = 5    // 请求次数
	typ      uint8 = 8
	code     uint8 = 0
	SendCnt  int   = 0             // 发送次数
	RecCnt   int   = 0             // 接收次数
	MaxTime  int64 = math.MinInt64 // 最大耗时
	MinTime  int64 = math.MaxInt64 // 最短耗时
	SumTime  int64                 // 总计耗时
)

type ICMP struct {
	Type        uint8  // 类型
	Code        uint8  // 代码
	CheckSum    uint16 // 校验和
	ID          uint16 // ID
	SequenceNum uint16 // 序号
}

// Task 任务
type Task struct {
	name string
	id   int
}

// 消费任务
func (t *Task) run() {
	conn, err := net.DialTimeout("ip:icmp", t.name, time.Duration(timeout)*time.Millisecond)

	if err != nil {
		log.Println(err.Error())

	}

	Start_ping(t.name, conn, t.id)
	conn.Close()
}

// 缓冲池
var taskCh = make(chan Task, 10)

// 停止运行的信号
var done = make(chan struct{})

var names = []string{
	"www.baidu.com",
	"cn.bing.com",
	//"www.google.com",
}

func producer(wo chan<- Task, done chan struct{}) {
	for id, name := range names {
		t := Task{
			name: name,
			id:   id,
		}

		select {
		case wo <- t:
		case <-done:
			fmt.Println("生产者退出")
			return
		}
	}
}

// 单个生产者就可以直接关闭通道了，关闭后，消费者任然可以消费
//close(wo)

func consumer(ro <-chan Task, done chan struct{}) {
	for {
		select {
		case t := <-ro:
			if t.name != "" {
				t.run()
			}
		case <-done:
			for t := range ro {
				if t.name != "" {
					t.run()
				}
			}
			fmt.Println("消费者退出")
			return
		}
	}
}

func main() {
	defer timeCost(time.Now())

	go producer(taskCh, done)
	go producer(taskCh, done)
	go consumer(taskCh, done)
	go consumer(taskCh, done)
	time.Sleep(time.Second * 10)
	close(done)
	close(taskCh)

	fmt.Println("执行成功")

}

func Start_ping(desIP string, conn net.Conn, i int) {

	// 构建请求
	icmp := &ICMP{
		Type:        typ,
		Code:        code,
		CheckSum:    uint16(0),
		ID:          uint16(i),
		SequenceNum: uint16(i),
	}
	// 将请求转为二进制流
	var buffer bytes.Buffer
	binary.Write(&buffer, binary.BigEndian, icmp)
	// 请求的数据
	data := make([]byte, size)
	// 将请求数据写到 icmp 报文头后
	buffer.Write(data)
	data = buffer.Bytes()
	// ICMP 请求签名（校验和）：相邻两位拼接到一起，拼接成两个字节的数
	checkSum := checkSum(data)
	// 签名赋值到 data 里
	data[2] = byte(checkSum >> 8)
	data[3] = byte(checkSum)
	startTime := time.Now()
	// 设置超时时间
	conn.SetDeadline(time.Now().Add(time.Duration(timeout) * time.Millisecond))
	n, err := conn.Write(data)

	if err != nil {
		log.Println(err)

	}

	// 接收响应
	buf := make([]byte, 1024)
	n, err = conn.Read(buf)
	if err != nil {

		log.Println(err)

	} else {

		// 接受数 ++
		RecCnt++
		//fmt.Println(n, err) // data：64，ip首部：20，icmp：8个 = 92 个
		// 打印信息
		t := time.Since(startTime).Milliseconds()

		log.Printf("(%d) %s 来自 %d.%d.%d.%d 的回复：字节=%d 时间=%d TTL=%d\n", i, desIP, buf[12], buf[13], buf[14], buf[15], n-28, t, buf[8])

	}
}

// 求校验和
func checkSum(data []byte) uint16 {
	// 第一步：两两拼接并求和
	length := len(data)
	index := 0
	var sum uint32
	for length > 1 {
		// 拼接且求和
		sum += uint32(data[index])<<8 + uint32(data[index+1])
		length -= 2
		index += 2
	}
	// 奇数情况，还剩下一个，直接求和过去
	if length == 1 {
		sum += uint32(data[index])
	}
	// 第二部：高 16 位，低 16 位 相加，直至高 16 位为 0
	hi := sum >> 16
	for hi != 0 {
		sum = hi + uint32(uint16(sum))
		hi = sum >> 16
	}
	// 返回 sum 值 取反
	return uint16(^sum)
}

func Max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
func Min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
