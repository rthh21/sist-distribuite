package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type Edge struct {
	u int
	v int
}

type Message struct {
	msg_type  string
	sender_id int
	peer_id   int
	val       float64
	val_reply chan float64
	ack       chan int
}

type Node struct {
	id    int
	x     float64
	inbox chan Message
}

func run_node(nd *Node, noduri []*Node) {
	for msg := range nd.inbox {
		switch msg.msg_type {
		case "PUSH_PULL":
			val_reply := make(chan float64, 1)
			noduri[msg.peer_id].inbox <- Message{
				msg_type:  "PUSH",
				sender_id: nd.id,
				val:       nd.x,
				val_reply: val_reply,
			}
			nd.x = <-val_reply
			msg.ack <- 1
		case "PUSH":
			medie := (nd.x + msg.val) / 2.0
			nd.x = medie
			msg.val_reply <- medie
		case "READ":
			msg.val_reply <- nd.x
		}
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m, k int
	if _, err := fmt.Fscan(in, &n, &m, &k); err != nil {
		return
	}

	noduri := make([]*Node, n)
	for i := 0; i < n; i++ {
		var x float64
		fmt.Fscan(in, &x)
		noduri[i] = &Node{
			id:    i,
			x:     x,
			inbox: make(chan Message, n*2),
		}
	}

	muchii := make([]Edge, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(in, &muchii[i].u, &muchii[i].v)
	}

	for i := 0; i < n; i++ {
		go run_node(noduri[i], noduri)
	}

	for t := 0; t < k; t++ {
		if m > 0 {
			e := muchii[rand.Intn(m)]
			if e.u != e.v {
				ack := make(chan int, 1)
				noduri[e.u].inbox <- Message{
					msg_type: "PUSH_PULL",
					peer_id:  e.v,
					ack:      ack,
				}
				<-ack
			}
		}
	}

	valori := make([]float64, n)
	for i := 0; i < n; i++ {
		val_reply := make(chan float64, 1)
		noduri[i].inbox <- Message{
			msg_type:  "READ",
			val_reply: val_reply,
		}
		valori[i] = <-val_reply
	}

	for i := 0; i < n; i++ {
		close(noduri[i].inbox)
	}

	// fmt.Println("valori:", valori)

	min_val := valori[0]
	max_val := valori[0]
	suma := 0.0
	for _, v := range valori {
		if v < min_val {
			min_val = v
		}
		if v > max_val {
			max_val = v
		}
		suma += v
	}

	eps := 0.0001
	if max_val-min_val <= eps {
		fmt.Fprintf(out, "Consens: %.4f\n", suma/float64(n))
	} else {
		for i, v := range valori {
			if i > 0 {
				fmt.Fprint(out, " ")
			}
			fmt.Fprintf(out, "%.4f", v)
		}
		fmt.Fprintln(out)
	}
}
