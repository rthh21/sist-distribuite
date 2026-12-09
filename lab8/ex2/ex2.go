package main

import (
	"bufio"
	"fmt"
	"os"
)

type Message struct {
	msg_type    string
	sender_id   int
	val         int
	new_primary int
	reply       chan int
}

type Node struct {
	id      int
	x       int
	n       int
	primary int
	inbox   chan Message
}

func bcast_primary(nd *Node, nodes []*Node, new_primary int) {
	ack_ch := make(chan int, nd.n)
	for j := 0; j < nd.n; j++ {
		if j != nd.id {
			nodes[j].inbox <- Message{
				msg_type:    "SET_PRIMARY",
				new_primary: new_primary,
				reply:       ack_ch,
			}
		}
	}
	for j := 0; j < nd.n-1; j++ {
		<-ack_ch
	}
}

func bcast_sync(nd *Node, nodes []*Node) {
	ack_ch := make(chan int, nd.n)
	for j := 0; j < nd.n; j++ {
		if j != nd.id {
			nodes[j].inbox <- Message{
				msg_type:  "W4",
				sender_id: nd.id,
				val:       nd.x,
				reply:     ack_ch,
			}
		}
	}
	for j := 0; j < nd.n-1; j++ {
		<-ack_ch
	}
}

func run_node(nd *Node, nodes []*Node) {
	for msg := range nd.inbox {
		switch msg.msg_type {
		case "R1":
			msg.reply <- nd.x
		case "W1":
			if nd.primary != nd.id {
				transfer_ch := make(chan int, 1)
				nodes[nd.primary].inbox <- Message{
					msg_type:  "W2",
					sender_id: nd.id,
					reply:     transfer_ch,
				}
				nd.x = <-transfer_ch
				nd.primary = nd.id
				bcast_primary(nd, nodes, nd.id)
			}
			nd.x = msg.val
			msg.reply <- 1
		case "W2":
			nd.primary = msg.sender_id
			msg.reply <- nd.x
		case "SET_PRIMARY":
			nd.primary = msg.new_primary
			msg.reply <- 1
		case "SYNC":
			if nd.primary != nd.id {
				nodes[nd.primary].inbox <- msg
			} else {
				bcast_sync(nd, nodes)
				msg.reply <- 1
			}
		case "W4":
			nd.x = msg.val
			msg.reply <- 1
		}
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m int
	if _, err := fmt.Fscan(in, &n, &m); err != nil {
		return
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:      i,
			x:       0,
			n:       n,
			primary: 0,
			inbox:   make(chan Message, n*2),
		}
	}
	for i := 0; i < n; i++ {
		go run_node(nodes[i], nodes)
	}

	for i := 0; i < m; i++ {
		var op string
		fmt.Fscan(in, &op)
		if op == "R" {
			var id int
			fmt.Fscan(in, &id)
			reply := make(chan int, 1)
			nodes[id].inbox <- Message{msg_type: "R1", reply: reply}
			val := <-reply
			fmt.Fprintln(out, val)
		} else if op == "W" {
			var id, val int
			fmt.Fscan(in, &id, &val)
			reply := make(chan int, 1)
			nodes[id].inbox <- Message{msg_type: "W1", val: val, reply: reply}
			<-reply
		} else if op == "SYNC" {
			reply := make(chan int, 1)
			nodes[0].inbox <- Message{msg_type: "SYNC", reply: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(nodes[i].inbox)
	}
}
