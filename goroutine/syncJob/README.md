# 同步初始化，异步执行，同步等待结果

这是 `historytradev2/exg_loop` 并发模型的学习示例。只使用 Go 标准库，不使用
`time.Sleep` 控制执行顺序。

从项目根目录运行：

```bash
go run ./goroutine/syncJob
```

本项目的 `go.mod` 声明 Go 1.26.7。没有把 Go 加入 PATH 时，也可以通过现有 SDK
选择这个版本运行：

```bash
GOTOOLCHAIN=go1.26.7 /Users/yuean/sdk/go1.26.2/bin/go run ./goroutine/syncJob
```

## 先读这几个位置

1. `Worker` 和 `JobPool`：内存中要创建哪些东西。
2. `StartupJobs`：先创建对象和 channel，再通过 `go` 启动消费者。
3. `runWorker` 和 `RunAsync`：任务如何交接，结果如何交还。
4. `StartupCore` 和 `main`：创建者可以返回，main 等待全部任务结束。

## “初始化队列”具体做了什么

本例创建 3 个 worker。每个 worker 是一个对象，里面有一个独立的任务 channel。
`workers` 列表保存这些对象，不保存待执行任务。

初始化之前没有可用的 worker。`StartupJobs` 按顺序执行：

```go
// 创建空列表，长度是 0，容量是 3。
workers := make([]*Worker, 0, 3)

// 创建对象、创建 channel，再把对象放进列表。
worker := &Worker{jobs: make(chan *Job)}
workers = append(workers, worker)
```

实际代码循环创建 3 次。之后列表长度变成 3，每个对象的 channel 都已经存在。
这一步只是在内存中准备资源，还没有执行任务。

接下来，`go pool.runWorker(worker)` 才会为每个对象创建一个消费 goroutine。
`Worker` 对象和执行它的 goroutine 是两回事。

## 为什么外面没有再给 StartupJobs 加 go

后面的策略需要使用已经初始化好的 worker 池。同步调用保证初始化先完成：

```go
pool := StartupJobs(3)
go 启动策略(pool)
```

上面第二行是说明执行顺序的伪代码；可运行的写法在 `StartupCore` 中。

如果把初始化也单独异步执行，又把尚未初始化的共享池交给策略，就无法保证策略
使用它时，列表和 channel 已经创建好。本例在 `StartupJobs` 内部异步启动长期
运行的消费者，初始化部分保留同步执行。

## 任务和结果怎么交接

三个 channel 各负责一件事：

| Channel | 是否有缓冲 | 用途 |
| --- | --- | --- |
| `idleWorkers` | 有，容量为 worker 数量 | 保存当前可分配的 worker |
| `worker.jobs` | 无 | 把一项任务交给指定 worker |
| `job.result` | 无 | 把这项任务的执行结果交还给提交方 |

`RunAsync` 的执行顺序是：

```go
worker := <-pool.idleWorkers // 等到一个空闲 worker
worker.jobs <- job           // 等到这个 worker 接收任务
return <-job.result         // 等到任务执行结果
```

不要求接收方先运行。发送先到就等接收，接收先到就等发送。
只要对象和 channel 已经初始化，消费者暂时还没被调度到接收语句也可以完成交接。

虽然方法叫 `RunAsync`，它仍然等待这次任务的结果：任务在 worker goroutine
执行，提交方在自己的 goroutine 中等待。因此 main 示例把 6 个提交方各自
通过 `go` 启动；只有 3 个 worker 同时执行任务，其余提交方等待空闲 worker。

## 为什么用 idleWorkers，而不是 isRunning

原代码遍历 worker，读取 `isRunning` 来寻找空闲 worker。本例用 channel 分配：
取走一个 worker 后，其他提交方就不能再取到它；直到任务完成，worker 才被归还。
这样不需要并发读写一个普通的 bool，也不需要循环扫描和 Sleep 重试。

保留的模型是：固定 worker 数量、每个 worker 一个任务 channel、通过结果
channel 同步返回。空闲 worker 的分配方式做了这个小调整。

## 创建者退出和 main 退出

`StartupCore` 创建策略 goroutine 后立即返回。创建它的 goroutine 随后也可以
退出，已经创建的消费者和策略继续由 Go runtime 调度。

`coreReturned` 通知 main：启动函数已经返回。
`allDone` 通知 main：全部提交方已经收到结果，消费 goroutine 也全部退出。
main 等待 `allDone` 后才结束，避免整个进程提前退出。

日志的交错顺序没有保证。后台任务可能在 main 打印“StartupCore 已返回”之前就
开始执行，也可能在之后执行；不影响初始化顺序和任务交接。

`Close` 在全部提交方完成后调用，关闭每个任务 channel，再通过 `WaitGroup`
等待消费者退出。关闭后不再提交任务。
