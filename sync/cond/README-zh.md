# Sync.Cond

------



## --sync.Cond--是什么？

💡`Cond`全名：`条件变量` （Condition Variable）

它是Go语言`sync`包中提供的一种同步原语，一般结合**互斥锁**使用

用途 ==> 让若干goroutine在满足某个条件后执行，如果条件不满足，则等待

------

## Cond的结构

源代码：

```go
type Cond struct {
    noCopy noCopy 
    L Locker
    notify  notifyList
    checker copyChecker
}
```

[^noCopy]: 🎞️定义在sync包里。这个是一个零大小引用 struct {}用来阻止结构题被**错误地拷贝** -->引用传递
[^notifyList]: 📕定义在`sync/runtime.go`中用于唤醒等待中的goroutine的一个内部结构。当调用`Wait()`时，goroutine会挂在这个队列上 --> 链表+信号计数。同理，唤醒gorountine也是通过这个
[^copyChecker]: 本质是一个uintptr，作为**运行时机制**，如果监测到Cond被非法复制就会`panic`

------

## Cond的函数(func)一览

1️⃣ `func NewCond(l Locker) *Cond`

​	用途：创建一个新的Condition Variable

2️⃣ `func (c *Cond) Wait()`

​	用途：等待条件成立。调用时已经持有`c.L`的锁

​	调用过程中会自动解锁，并挂起当前goroutine。

3️⃣ `func (c *Cond) Singal()` 

​	用途：唤醒至少一个正在Wait ( ) 的goroutine，无法指定

4️⃣ `func (c *Cond) Broadcast()`

​	用途：唤醒所有正在Wait ( ) 的goroutine

------

## 代码演示 ==>

### Cond-01.go

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	cond := sync.NewCond(&sync.Mutex{})
	ready := false

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.1 is wait")
			cond.Wait()
		}
		fmt.Println("No.1 is ready")
		cond.L.Unlock()
	}()

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.2 is wait")
			cond.Wait()
		}
		fmt.Println("No.2 is ready")
		cond.L.Unlock()
	}()

	cond.L.Lock()
	fmt.Println("Main Thread is running")
	cond.Broadcast()
	cond.L.Unlock()
}
```

​	☎️这是一个简单的代码，但是会发现有很多问题

​	🛞日志只会打印 Main Thread is running。那么其他的fmt函数去哪里呢？

​	**原理：** 我们首先执行两个goroutine，这两个需要通过调度器才能执行，如果慢于主函数，那么goroutine直接终止。所以我们只能看到主函数的打印日志，因为主函数太快了，因此，我们只需要在前后添加 `time.Sleep()`就可以了

------

### Cond-02.go

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	cond := sync.NewCond(&sync.Mutex{})
	ready := false

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.1 is wait")
			cond.Wait()
		}
		fmt.Println("No.1 is ready")
		cond.L.Unlock()
	}()

	go func() {
		cond.L.Lock()
		for !ready {
			fmt.Println("No.2 is wait")
			cond.Wait()
		}
		fmt.Println("No.2 is ready")
		cond.L.Unlock()
	}()

	time.Sleep(2 * time.Second)
	cond.L.Lock()
	fmt.Println("Main Thread is running")
	cond.Broadcast()
	cond.L.Unlock()
	time.Sleep(2 * time.Second)
	fmt.Println("Main Thread over")
}
```

​	🏎️只需要在主函数前后添加`time.Sleep`就可以，不同的位置会有不同的效果



------

## 为什么Cond需要一个锁？

☝️ 保证对**共享状态**的读写是原子操作，不会出现过个goroutine同时乱改的情况

如果吧锁去掉会发生什么？？？？

​	🅰️ Wait 不安全

​		调用`Wait`的时候会操作内部的等待队列--notifyList， 这个操作本身必须在持有锁的情况下做，否则会有数据竞争，导致等待队列损坏

​	🅱️ 可能丢信号

​		1 == 主线程调用了`Broadcast`

​		2 == 某个等待的goroutine还没有真正进入**Wait** -> 因为`Wait`分两步：放入队列+挂起

​		3 == 没有上锁时，`Broadcast`可能在它没有挂起前进行 -- 它将错过这个唤醒信号，导致永久阻塞

​		这就是 **lost wakeup**问题



------

## 优化--cond-03.go

```go
package main

import (
	"fmt"
	"sync"
)

func main() {
	cond := sync.NewCond(&sync.Mutex{})
	ready := false

	var wg sync.WaitGroup
	wg.Add(2)

	var wgReady sync.WaitGroup
	wgReady.Add(2)

	go func() {
		defer wg.Done()

		cond.L.Lock()
		for !ready {
			fmt.Println("No.1 is wait")
			wgReady.Done()
			cond.Wait()
		}
		fmt.Println("No.1 is ready")
		cond.L.Unlock()
	}()

	go func() {
		defer wg.Done()

		cond.L.Lock()
		for !ready {
			fmt.Println("No.2 is wait")
			wgReady.Done()
			cond.Wait()
		}
		fmt.Println("No.2 is ready")
		cond.L.Unlock()
	}()

	wgReady.Wait()

	cond.L.Lock()
	fmt.Println("Main Thread is running")
	ready = true
	cond.Broadcast()
	cond.L.Unlock()

	wg.Wait()
	fmt.Println("all goroutine is done")
}
```

​	🚃使用两个`sync.WaitGroup`保证goroutine进入等待状态，并且完成了goroutine的全部流程 --> 无需使用`time.Sleep`更加高效