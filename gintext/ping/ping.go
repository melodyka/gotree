package ping

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"math"
	"net"
	"sync"
	"time"
)

var (
	helpFlag bool
	timeout  int64 = 1000 // 耗时
	size     int   = 32   // 大小
	count    int   = 1    // 请求次数
	typ      uint8 = 8
	code     uint8 = 0
	SendCnt  int                   // 发送次数
	RecCnt   int                   // 接收次数
	MaxTime  int64 = math.MinInt64 // 最大耗时
	MinTime  int64 = math.MaxInt64 // 最短耗时
	SumTime  int64                 // 总计耗时
	wg       sync.WaitGroup
	names3   string
	mod      int
)

// ICMP 序号不能乱
type ICMP struct {
	Type        uint8  // 类型
	Code        uint8  // 代码
	CheckSum    uint16 // 校验和
	ID          uint16 // ID
	SequenceNum uint16 // 序号
}

func Index_ping(pname string) string {

	// 获取目标 IP
	desIP := pname
	//fmt.Println(desIP)
	// 构建连接

	conn, err := net.DialTimeout("ip:icmp", desIP, time.Duration(timeout)*time.Millisecond)
	if err != nil {
		log.Println(2)
		log.Println(err.Error())

	}

	defer conn.Close()
	// 远程地址

	return Start_ping(desIP, conn, 1)

}

func Start_ping(desIP string, conn net.Conn, i int) (res string) {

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
	//conn.SetReadDeadline(time.Now().Add(time.Duration(timeout) * time.Millisecond))
	//conn.SetWriteDeadline(time.Now().Add(time.Duration(timeout) * time.Millisecond))
	// 将 data 写入连接中，
	n, err := conn.Write(data)

	if err != nil {
		log.Println(3)
		log.Println(desIP, err)

	}

	// 发送数 ++
	SendCnt++

	// 接收响应
	buf := make([]byte, 1024)
	n, err = conn.Read(buf)
	if err != nil {
		log.Println(4)
		log.Println(desIP, err)

	} else {

		// 接受数 ++
		RecCnt++
		//fmt.Println(n, err) // data：64，ip首部：20，icmp：8个 = 92 个
		// 打印信息
		t := time.Since(startTime).Milliseconds()

		res = fmt.Sprintf("(%d) %s 来自 %d.%d.%d.%d 的回复：字节=%d 时间=%d TTL=%d\n", i, desIP, buf[12], buf[13], buf[14], buf[15], n-28, t, buf[8])
		MaxTime = Max(MaxTime, t)
		MinTime = Min(MinTime, t)
		SumTime += t
	}
	return
}

// /////////////////////////////////////////////////////////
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
