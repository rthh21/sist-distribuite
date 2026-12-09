package main

import (
	"bufio"
	"fmt"
	"os"
)

type Message struct {
	msg_type  string
	sender_id int
	val       int
	reply     chan int
}

type Node struct {
	id                    int
	x                     int
	n                     int
	inbox                 chan Message
	pending_client        chan int
	pending_primary_reply chan int
	pending_origin        int
	pending_acks          int
}

func bcast_update(nd *Node, nodes []*Node, val int) {
	for j := 1; j < nd.n; j++ {
		nodes[j].inbox <- Message{
			msg_type:  "W3",
			sender_id: 0,
			val:       val,
		}
	}
}

func run_node(nd *Node, nodes []*Node) {
	for msg := range nd.inbox {
		switch msg.msg_type {
		case "R1":
			msg.reply <- nd.x
		case "W1":
			if nd.id == 0 {
				nd.x = msg.val
				if nd.n == 1 {
					msg.reply <- 1
				} else {
					nd.pending_primary_reply = msg.reply
					nd.pending_origin = 0
					nd.pending_acks = nd.n - 1
					bcast_update(nd, nodes, nd.x)
				}
			} else {
				nd.pending_client = msg.reply
				nodes[0].inbox <- Message{
					msg_type:  "W2",
					sender_id: nd.id,
					val:       msg.val,
				}
			}
		case "W2":
			nd.x = msg.val
			nd.pending_origin = msg.sender_id
			nd.pending_acks = nd.n - 1
			bcast_update(nd, nodes, nd.x)
		case "W3":
			nd.x = msg.val
			nodes[0].inbox <- Message{
				msg_type:  "W4",
				sender_id: nd.id,
			}
		case "W4":
			nd.pending_acks--
			if nd.pending_acks == 0 {
				if nd.pending_origin == 0 {
					nd.pending_primary_reply <- 1
				} else {
					nodes[nd.pending_origin].inbox <- Message{
						msg_type:  "W5",
						sender_id: 0,
					}
				}
			}
		case "W5":
			nd.pending_client <- 1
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
			id:             i,
			x:              0,
			n:              n,
			inbox:          make(chan Message, n*2),
			pending_origin: -1,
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
		}
	}

	for i := 0; i < n; i++ {
		close(nodes[i].inbox)
	}
}
