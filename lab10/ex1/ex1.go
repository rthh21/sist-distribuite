package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
)

type Message struct {
	msg_type  string
	sender_id int
}

type Node struct {
	id     int
	state  string
	vecini []int
	inbox  chan Message
}

func run_node(nd *Node, noduri []*Node, phase_done chan<- int, round_done chan<- bool, next <-chan bool) {
	for {
		cont, ok := <-next
		if !ok || !cont {
			return
		}

		trimis := 0
		if nd.state == "I" && len(nd.vecini) > 0 {
			tinta := nd.vecini[rand.Intn(len(nd.vecini))]
			noduri[tinta].inbox <- Message{
				msg_type:  "PUSH",
				sender_id: nd.id,
			}
			trimis = 1
		}
		phase_done <- trimis

		cont, ok = <-next
		if !ok || !cont {
			return
		}

		mai_sunt := true
		for mai_sunt {
			select {
			case msg := <-nd.inbox:
				if msg.msg_type == "PUSH" {
					nd.state = "I"
				}
			default:
				mai_sunt = false
			}
		}
		round_done <- (nd.state == "I")
	}
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n, m, s int
	if _, err := fmt.Fscan(in, &n, &m, &s); err != nil {
		return
	}

	noduri := make([]*Node, n)
	next := make([]chan bool, n)
	phase_done := make(chan int, n)
	round_done := make(chan bool, n)

	for i := 0; i < n; i++ {
		stare := "S"
		if i == s {
			stare = "I"
		}
		noduri[i] = &Node{
			id:     i,
			state:  stare,
			vecini: []int{},
			inbox:  make(chan Message, n*2),
		}
		next[i] = make(chan bool)
	}

	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(in, &u, &v)
		noduri[u].vecini = append(noduri[u].vecini, v)
		noduri[v].vecini = append(noduri[v].vecini, u)
	}

	for i := 0; i < n; i++ {
		go run_node(noduri[i], noduri, phase_done, round_done, next[i])
	}

	runde := 0
	total_mesaje := 0

	if n > 1 {
		for {
			for i := 0; i < n; i++ {
				next[i] <- true
			}

			trimise_runda := 0
			for i := 0; i < n; i++ {
				trimise_runda += <-phase_done
			}
			total_mesaje += trimise_runda

			for i := 0; i < n; i++ {
				next[i] <- true
			}

			infectati := 0
			for i := 0; i < n; i++ {
				if <-round_done {
					infectati++
				}
			}

			runde++
			// fmt.Printf("runda %d: infectati=%d mesaje=%d\n", runde, infectati, total_mesaje)
			if infectati == n || trimise_runda == 0 {
				break
			}
		}
	}

	for i := 0; i < n; i++ {
		close(next[i])
		close(noduri[i].inbox)
	}

	fmt.Fprintln(out, runde)
	fmt.Fprintln(out, total_mesaje)
}
