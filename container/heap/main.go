package main

import "container/heap"

func main() {
	_ = heap.Init(&Heap{})

}

type Heap struct {
	Val [][2]int
}

func (h *Heap) Len() int {
	return len(h.Val)
}

func (h *Heap) Less(i, j int) bool {
	return h.Val[i][0] < h.Val[j][0]
}
func (h *Heap) Swap(i, j int) {
	h.Val[i], h.Val[j] = h.Val[j], h.Val[i]
}

func (h *Heap) Push(x any) {
	h.Val = append(h.Val, x.([2]int))
}
func (h *Heap) Pop() any {
	x := h.Val[len(h.Val)-1]
	h.Val = h.Val[:len(h.Val)-1]
	return x
}

func topKFrequent(nums []int, k int) []int {
	mp := make(map[int]int)
	for _, v := range nums {
		mp[v]++
	}
	h := &Heap{}
	heap.Init(h)
	for k, v := range mp {
		heap.Push(h, [2]int{k, v})
	}
	res := make([]int, 0)
	for i := 0; i < k; i++ {
		res = append(res, heap.Pop(h).([2]int)[0])
	}
	return res
}
