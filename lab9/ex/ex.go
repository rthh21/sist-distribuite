package main

import (
	"bufio"
	"fmt"
	"os"
)

type Operation struct {
	op_type string
	pos     int
	ch      rune
	id      int
}

type Message struct {
	msg_type  string
	sender_id int
	op        Operation
	pos       int
	ch        rune
	reply     chan string
	ack       chan int
}

type Client struct {
	id     int
	doc    []rune
	buffer []Operation
	inbox  chan Message
}

func aplica_op(doc []rune, op Operation) []rune {
	if op.op_type == "INS" {
		if op.pos < 0 || op.pos > len(doc) {
			return doc
		}
		rez := make([]rune, 0, len(doc)+1)
		rez = append(rez, doc[:op.pos]...)
		rez = append(rez, op.ch)
		rez = append(rez, doc[op.pos:]...)
		return rez
	}
	if op.op_type == "DEL" {
		if op.pos < 0 || op.pos >= len(doc) {
			return doc
		}
		rez := make([]rune, 0, len(doc)-1)
		rez = append(rez, doc[:op.pos]...)
		rez = append(rez, doc[op.pos+1:]...)
		return rez
	}
	return doc
}

func it(o1 Operation, o2 Operation) Operation {
	if o1.op_type == "NOOP" || o2.op_type == "NOOP" {
		return o1
	}
	if o1.op_type == "INS" && o2.op_type == "INS" {
		if o2.pos < o1.pos || (o2.pos == o1.pos && o2.id < o1.id) {
			return Operation{op_type: "INS", pos: o1.pos + 1, ch: o1.ch, id: o1.id}
		}
		return o1
	}
	if o1.op_type == "INS" && o2.op_type == "DEL" {
		if o2.pos < o1.pos {
			return Operation{op_type: "INS", pos: o1.pos - 1, ch: o1.ch, id: o1.id}
		}
		return o1
	}
	if o1.op_type == "DEL" && o2.op_type == "INS" {
		if o2.pos <= o1.pos {
			return Operation{op_type: "DEL", pos: o1.pos + 1, id: o1.id}
		}
		return o1
	}
	if o1.op_type == "DEL" && o2.op_type == "DEL" {
		if o2.pos < o1.pos {
			return Operation{op_type: "DEL", pos: o1.pos - 1, id: o1.id}
		}
		if o2.pos == o1.pos {
			return Operation{op_type: "NOOP", id: o1.id}
		}
		return o1
	}
	return o1
}

func run_server(server_ch chan Message, clienti []*Client) {
	doc := []rune{}
	for msg := range server_ch {
		if msg.msg_type == "CLIENT_OP" {
			doc = aplica_op(doc, msg.op)
			// fmt.Println("doc:", string(doc))
			for i, cl := range clienti {
				if i != msg.sender_id {
					ack := make(chan int, 1)
					cl.inbox <- Message{msg_type: "SERVER_OP", op: msg.op, ack: ack}
					<-ack
				}
			}
			msg.ack <- 1
		}
	}
}

func run_client(cl *Client, server_ch chan Message) {
	for msg := range cl.inbox {
		switch msg.msg_type {
		case "LOCAL_INS":
			op := Operation{op_type: "INS", pos: msg.pos, ch: msg.ch, id: cl.id}
			cl.doc = aplica_op(cl.doc, op)
			cl.buffer = append(cl.buffer, op)
			msg.ack <- 1
		case "LOCAL_DEL":
			op := Operation{op_type: "DEL", pos: msg.pos, id: cl.id}
			cl.doc = aplica_op(cl.doc, op)
			cl.buffer = append(cl.buffer, op)
			msg.ack <- 1
		case "READ":
			msg.reply <- string(cl.doc)
		case "SYNC_START":
			for _, op := range cl.buffer {
				if op.op_type == "NOOP" {
					continue
				}
				ack := make(chan int, 1)
				server_ch <- Message{
					msg_type:  "CLIENT_OP",
					sender_id: cl.id,
					op:        op,
					ack:       ack,
				}
				<-ack
			}
			cl.buffer = []Operation{}
			msg.ack <- 1
		case "SERVER_OP":
			s := msg.op
			buf_nou := make([]Operation, 0, len(cl.buffer))
			for _, l := range cl.buffer {
				buf_nou = append(buf_nou, it(l, s))
				s = it(s, l)
			}
			cl.buffer = buf_nou
			cl.doc = aplica_op(cl.doc, s)
			// fmt.Printf("client %d doc: %s\n", cl.id, string(cl.doc))
			msg.ack <- 1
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

	server_ch := make(chan Message)
	clienti := make([]*Client, n)
	for i := 0; i < n; i++ {
		clienti[i] = &Client{
			id:     i,
			doc:    []rune{},
			buffer: []Operation{},
			inbox:  make(chan Message),
		}
	}

	go run_server(server_ch, clienti)
	for i := 0; i < n; i++ {
		go run_client(clienti[i], server_ch)
	}

	for i := 0; i < m; i++ {
		var cmd string
		fmt.Fscan(in, &cmd)
		if cmd == "INS" {
			var id, pos int
			var str string
			fmt.Fscan(in, &id, &pos, &str)
			ch := []rune(str)[0]
			ack := make(chan int, 1)
			clienti[id].inbox <- Message{msg_type: "LOCAL_INS", pos: pos, ch: ch, ack: ack}
			<-ack
		} else if cmd == "DEL" {
			var id, pos int
			fmt.Fscan(in, &id, &pos)
			ack := make(chan int, 1)
			clienti[id].inbox <- Message{msg_type: "LOCAL_DEL", pos: pos, ack: ack}
			<-ack
		} else if cmd == "READ" {
			var id int
			fmt.Fscan(in, &id)
			reply := make(chan string, 1)
			clienti[id].inbox <- Message{msg_type: "READ", reply: reply}
			rez := <-reply
			fmt.Fprintf(out, "\"%s\"\n", rez)
		} else if cmd == "SYNC" {
			for id := 0; id < n; id++ {
				ack := make(chan int, 1)
				clienti[id].inbox <- Message{msg_type: "SYNC_START", ack: ack}
				<-ack
			}
		}
	}

	for i := 0; i < n; i++ {
		close(clienti[i].inbox)
	}
	close(server_ch)
}
