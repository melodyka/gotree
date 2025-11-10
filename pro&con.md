### 生产者消费者模式

#### one to one

**producer**
循环数量将值传给ch

**consumer**
循环ch，调用类方法处理值

**main**
```
wg.Add(2)
go func
    defer wg.Done
    producer(ch)
go func
    defer wg.Done
    consumer(ch)
wg.Wait()
```

#### one to n

**main**
```
wg.Add(1)
go func
    defer wg.Done
    producer(ch)
循环要生产数量，判断多少个产品时调用消费者
wg.Add(1)
go func
    defer wg.Done
    consumer(ch)
wg.Wait()
```
#### n to one

**producer**
从当前任务编号开始生产，生产 nums 个
循环数量将值传给ch

**consumer**
循环ch，调用类方法处理值

**main**
```
wg.Add(1)
nums个产品创建一个生产者
wg.Add(1)
pwg.Add(1)
go func
    defer wg.Done
    defer pwg.Done
    producer(ch,i,nums)
go func
    defer wg.Done
    consumer(ch)
pwg.Wait()
go close(taskCh)
wg.Wait()
```

#### n to n

**producer**
循环
```
for {
    if i >= taskNum {
        i = 0
    }
    i++
    t := Task{
        ID: i,
    }

    select {
    case wo <- t:
    case <-done:
        fmt.Println("生产者退出")
        return
    }
}
```


**consumer**
循环
```
for {
    select {
    case t := <-ro:
        if t.ID != 0 {
            t.run()
        }
    case <-done:
        for t := range ro {
            if t.ID != 0 {
                t.run()
            }
        }
        fmt.Println("消费者退出")
        return
    }
}
```

**main**
```
go producer(taskCh, done)
go consumer(taskCh, done)
time.Sleep(time.Second * 5)
close(done)
close(taskCh)
```
