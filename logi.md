### go-ping

https://blog.csdn.net/whatday/article/details/115200092

### go-fastping

github.com/tatsushid/go-fastping

```
p := fastping.NewPinger()
ra, err := net.ResolveIPAddr("ip4:icmp", add)
p.AddIPAddr(ra)
p.OnRecv = func(addr *net.IPAddr, rtt time.Duration) {
		fmt.Printf("IP Addr: %s receive, RTT: %v\n", addr.String(), rtt)}

```

### rangping

https://gitee.com/learning-sharing/go-ping

1. 用 flag 接受首字段，进行 255 范围 ping
2. 设定并发数量
3. 解析字段
4. 解析 ip
5. 调用并发函数
6. 初始化池
7. 用 ip 数量进行调用 goroutine
8. 根据 add 数量调用管道并释放

### goroutine 顺序

```go
for _, name := range names {
go func() {
    p.Run(&np)
	fmt.Println(1)
	wg.Done()
	fmt.Println(2)
	}()
}
    fmt.Println(3)
	wg.Wait()
	p.Shutdown()
}
```

```
1
2
3
1
2
```

规范

```
for i := 0; i < 5; i++ {
waitGroup.Add(1)
go func() {defer waitGroup.Done()}
}
waitGroup.Wait()
```

需求
两个 goroutine 在运行的时候，分别有独立的 channel 接受各自的 sen 和 rec

1. 传入域名
2. 运行两个域名的 goroutine
   1. 建立连接
   2. 运行多个 goroutine 进行 ping
      1. icmp 处理
      2. sen++
      3. rec++
      4. 打印结果

### icmp 原理

ICMP 报文包含 8 位 type，8 位 code，16 位校验和，16 位 ID，16 位序号

1. 将相邻两个 8 字节的字符拼接在一起，组成 16 字节累加求和，剩余一个奇数直接累加
2. 将高 16 位和低 16 位不断求和，直到高 16 位位 0
3. 取反返回值

### flag 使用

flag 定义与使用

```
func GetCommandArgs() {
	flag.Int64Var(&timeout, "w", 1000, "请求超时时间")
	flag.IntVar(&size, "l", 32, "发送字节数")
	flag.Var(&names, "addr", "hosts")
	flag.IntVar(&count, "n", 5, "请求次数")
	flag.BoolVar(&helpFlag, "h", false, "显示帮助信息")
	flag.Parse()
}

func displayHelp() {
	fmt.Println(`选项：
    -n count       要发送的回显请求数。
    -l size        发送缓冲区大小。
    -w timeout     等待每次回复的超时时间(毫秒)。
    -h         帮助选项`)
}

GetCommandArgs()
	//打印帮助信息

if helpFlag {
   displayHelp()
   os.Exit(0)
}

```

flag 传其他变量
[数组](https://cloud.tencent.com/developer/article/1174479)

[map](https://monkeywie.cn/2019/09/03/go-flag-slice-map/)

[flag 包一般说明](https://cloud.tencent.com/developer/section/1141707)

### log 包使用

设置 log 模式
`log.SetFlags(log.Llongfile)`

[log 包格式](https://blog.csdn.net/xmcy001122/article/details/119916227)

[ping 与 telnet](https://blog.csdn.net/ambzheng/article/details/106730348)

[github 搜索官方文档](https://docs.github.com/zh/search-github/github-code-search/understanding-github-code-search-syntax)

[优先搜索](https://github.com/search/advanced)

[vs 快捷键](https://blog.csdn.net/Hi_KER/article/details/127138507)

### 计时器

```
// @brief：耗时统计函数
func timeCost(start time.Time) {
	tc := time.Since(start)
	fmt.Printf("time cost = %v\n", tc)
}
```

### one to n

一个域名多个 ping 包

1. 调用 work 模块新建一个进程
2. 创建 wg，加入
3. 循环域名列表，传入 name，用 go func 运行 p.Run 并 wg.Done
   1. 用 Index_ping 传入域名
   2. 建立连接
   3. 根据 count 循环调用 go Start_ping
      1. 构造请求打印每一个 ping 包
4. wg.Wait，运行 p.Shutdown

### n to n

相比 one to n 恢复 flag 模式进行传参
定义一个 flag 类进行传入数组
优化：新建 2 个通道给发送包和接受包使用

1. 调用 work 模块新建一个进程
2. 创建 wg，加入
3. 循环域名列表，传入 name，用 go func 运行 p.Run 并 wg.Done
   优化：初始化发送包，接收包，最大最小总计三个时间，先检测连接是否超时
   1. 用 Index_ping 传入域名
   2. 建立连接
   3. 根据 count 循环调用 go
   4. 接收发送包和接受包
4. Start_ping
   1. 构造请求打印每一个 ping 包
      问题：在遇到连接超时时，如果打印 error 后用 return 会导致后面堵塞
   2. 增加接收发送包和接受包
   3. 如果超时则只打印错误
5. 打印汇总数据
6. wg.Wait，运行 p.Shutdown，关闭通道

**延伸**
producer 循环 names 列表，将 name 传入 task
select 通道传递 task

consumer 循环接收 task，如果 name 不为空运行函数
接收 done，如果 name 不为空运行函数

生产者生产 name，传递给通道
运输接收管道，进行连接 name，传输 conn 给消费者
消费者接受管道，处理数据 ping 包，判断容量返回
处理者对上次 ping 包数据进行汇总，输出
