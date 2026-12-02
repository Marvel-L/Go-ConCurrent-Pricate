// 本例演示：同步初始化 worker 池，异步运行消费者和策略，通过 channel 等待结果。
// 不使用 time.Sleep 保证执行顺序。
package main

import (
	"fmt"
	"sync"
)

// Job 是一次任务；result 用来把执行结果交还给提交方。
type Job struct {
	id     int
	run    func() error
	result chan error
}

// Worker 是一个内存对象。创建这个对象，并不等于启动了 goroutine。
type Worker struct {
	id   int
	jobs chan *Job
}

// JobPool 保存 worker 列表，以及当前可分配的 worker。
type JobPool struct {
	workers     []*Worker
	idleWorkers chan *Worker
	workersDone sync.WaitGroup
}

// StartupJobs 先同步创建全部对象和 channel，再异步启动消费 goroutine。
// 返回时，初始化已经完成，但不要求消费者已经执行到接收语句。
func StartupJobs(workerNum int) *JobPool {
	if workerNum <= 0 {
		panic("workerNum 必须大于 0")
	}

	// 1. 创建列表和空闲 worker channel。
	// make(slice, 0, workerNum) 的长度是 0，还没有创建任何 Worker。
	pool := &JobPool{
		workers:     make([]*Worker, 0, workerNum),
		idleWorkers: make(chan *Worker, workerNum),
	}

	// 2. 创建每个 Worker 和它独立的、无缓冲的任务 channel。
	for id := 1; id <= workerNum; id++ {
		worker := &Worker{id: id, jobs: make(chan *Job)}
		pool.workers = append(pool.workers, worker)
		pool.idleWorkers <- worker
	}
	fmt.Printf("[初始化] 已创建 %d 个 worker 和它们的任务 channel\n", workerNum)

	// 3. 全部初始化完成之后，才启动消费者。
	for _, worker := range pool.workers {
		pool.workersDone.Add(1)
		go pool.runWorker(worker)
	}
	return pool
}

func (pool *JobPool) runWorker(worker *Worker) {
	defer pool.workersDone.Done()

	// channel 中没有任务时，接收会阻塞；channel 关闭后，循环结束。
	for job := range worker.jobs {
		fmt.Printf("[worker %d] 开始任务 %d\n", worker.id, job.id)
		err := job.run()
		fmt.Printf("[worker %d] 完成任务 %d\n", worker.id, job.id)

		// 把结果交给提交方。无缓冲 channel 会等待提交方接收。
		job.result <- err

		// 归还 worker，下一位提交方才能分配到它。
		pool.idleWorkers <- worker
	}
}

// RunAsync 把任务交给 worker goroutine 执行，并同步等待它的结果。
// “异步”描述执行位置；调用方仍然会等待，不是提交完就返回。
func (pool *JobPool) RunAsync(id int, run func() error) error {
	job := &Job{id: id, run: run, result: make(chan error)}

	// 没有空闲 worker 时，阻塞等待。有空闲 worker 时，取走它的使用权。
	worker := <-pool.idleWorkers

	// 消费者还没有被调度到接收语句也没关系：这里会等待它接收。
	worker.jobs <- job

	// 等待本次任务完成，而不是等待所有任务完成。
	return <-job.result
}

// Close 在所有提交方完成之后关闭任务 channel，并等待消费者全部退出。
// 本例只关闭一次，关闭期间不再提交任务。
func (pool *JobPool) Close() {
	for _, worker := range pool.workers {
		close(worker.jobs)
	}
	pool.workersDone.Wait()
}

// StartupCore 与原项目的启动函数类似：同步初始化，然后创建策略 goroutine。
// 它不会等待策略完成，创建策略之后就可以返回。
func StartupCore(allDone chan<- struct{}) {
	pool := StartupJobs(3)

	go func() {
		var callersDone sync.WaitGroup
		for id := 1; id <= 6; id++ {
			callersDone.Add(1)
			go func(taskID int) {
				defer callersDone.Done()

				err := pool.RunAsync(taskID, func() error {
					// 模拟业务计算，不靠 Sleep 制造或控制并发。
					var sum int64
					for n := int64(1); n <= 1_000_000; n++ {
						sum += n
					}
					fmt.Printf("[任务 %d] 计算结果：%d\n", taskID, sum)
					return nil
				})
				fmt.Printf("[提交方 %d] 已收到结果：%v\n", taskID, err)
			}(id)
		}

		callersDone.Wait()
		pool.Close()
		close(allDone)
	}()
}

func main() {
	coreReturned := make(chan struct{})
	allDone := make(chan struct{})

	go func() {
		StartupCore(allDone)
		close(coreReturned)
	}()

	<-coreReturned
	fmt.Println("[main] StartupCore 已返回；创建它的 goroutine 即将退出")

	// 创建者退出，不会取消消费者和策略。main 需要等它们完成再退出。
	<-allDone
	fmt.Println("[main] 所有任务完成，消费者全部退出")
}
