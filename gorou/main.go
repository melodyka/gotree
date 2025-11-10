package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"
	"work"

	_ "github.com/go-ping/ping"
	"github.com/tatsushid/go-fastping"
)

func fast(add string) {
	p := fastping.NewPinger()
	ra, err := net.ResolveIPAddr("ip4:icmp", add)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	p.AddIPAddr(ra)
	p.OnRecv = func(addr *net.IPAddr, rtt time.Duration) {
		fmt.Printf("IP Addr: %s receive, RTT: %v\n", addr.String(), rtt)
	}
	p.OnIdle = func() {
		fmt.Println("finish")
	}
	err = p.Run()
	if err != nil {
		fmt.Println(err)
	}
}

/*
var names = []string{
	"lili",
	"yingying",
}

// Worker实现类型
type namePrinter struct {
	name string
}

func (n *namePrinter) Task(goid int) {
	log.Printf("goroutineID:%d，打印名字为：%s\n", goid, n.name)
	time.Sleep(time.Second)
}
*/

var names = []string{
	"www.baidu.com",
	"cn.bing.com",
}

type namePrinter struct {
	name string
}

func (n *namePrinter) Task(goid int) {
	log.Printf("goroutineID:%d，打印名字为：%s\n", goid, n.name)
	/*fast(n.name)
	
		pinger, err := ping.NewPinger(n.name)
		if err != nil {
			panic(err)
		}
		pinger.Count = 10
		pinger.Run()                 // blocks until finished
		stats := pinger.Statistics() // get send/receive/rtt stats
		fmt.Println(stats)
		log.Printf("goroutineID:%d，打印名字为：%s\n", goid, n.name)
		time.Sleep(time.Second)
	*/

}

func main() {

	p := work.New(2)
	//启动多少个go
	var wg sync.WaitGroup
	wg.Add(6)
	//应该等于运行次数*go数量

	//每个go运行多少次，如每个name打印2次，结果共6个信息
	for i := 0; i < 3; i++ {
		for _, name := range names {
			//任务实例
			//wg.Add(1)
			np := namePrinter{
				name: name,
			}

			go func() {
				p.Run(&np)
				defer wg.Done()
			}()
		}
	}
	wg.Wait()
	p.Shutdown()
	//stats := pinger.Statistics() // get send/receive/rtt stats
	//fmt.Println(stats)

}
