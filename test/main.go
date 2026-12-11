package main

type Node struct {
	Val int
}

func changePointer(n *Node) {
	n = &Node{Val: 100}
}

func main() {
	//x := Node{Val: 1}
	//changePointer(&x)
	//fmt.Println(x.Val) // 1
	resultingString("abc")
}

func resultingString(s string) string {
	// adcz
	skt := make([]byte, 0)
	for i, _ := range s {
		if len(skt) == 0 {
			skt = append(skt, s[i])
			continue
		}
		top := skt[len(skt)-1]
		print(s[i])
		if abs(top-s[i]) == 1 || (top == 'z' && s[i] == 'a') || (top == 'a' && s[i] == 'z') {
			skt = skt[:len(skt)-1]
			continue
		}
		skt = append(skt, s[i])
	}
	return string(skt)
}

func abs(x byte) byte {
	if x < 0 {
		return -x
	}
	return x
}
