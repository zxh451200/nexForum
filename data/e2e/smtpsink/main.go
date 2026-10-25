// smtpsink 是最小 SMTP 接收端（仅本地 E2E）：把信封与正文追加到 mail.log，不校验认证。
// 用法：go run ./data/e2e/smtpsink -addr 127.0.0.1:2525 -file data/e2e/mail.log
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

var mu sync.Mutex

func main() {
	addr := flag.String("addr", "127.0.0.1:2525", "listen address")
	file := flag.String("file", "data/e2e/mail.log", "append messages here")
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("smtp sink listening on %s -> %s", *addr, *file)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go serve(conn, *file)
	}
}

func serve(conn net.Conn, file string) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	write := func(s string) {
		w.WriteString(s + "\r\n")
		w.Flush()
	}
	write("220 localhost ESMTP nexforum-sink")

	var from string
	rcpts := []string{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
			write("250-localhost")
			write("250 OK")
		case strings.HasPrefix(upper, "MAIL FROM:"):
			from = strings.TrimSpace(line[len("MAIL FROM:"):])
			write("250 OK")
		case strings.HasPrefix(upper, "RCPT TO:"):
			rcpts = append(rcpts, strings.TrimSpace(line[len("RCPT TO:"):]))
			write("250 OK")
		case upper == "DATA":
			write("354 End data with <CR><LF>.<CR><LF>")
			var body strings.Builder
			for {
				dl, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if strings.TrimRight(dl, "\r\n") == "." {
					break
				}
				body.WriteString(dl)
			}
			record(file, from, rcpts, body.String())
			rcpts = nil
			write("250 OK queued")
		case upper == "QUIT":
			write("221 Bye")
			return
		case upper == "RSET":
			from, rcpts = "", nil
			write("250 OK")
		case upper == "NOOP":
			write("250 OK")
		default:
			write("250 OK")
		}
	}
}

func record(file, from string, rcpts []string, body string) {
	mu.Lock()
	defer mu.Unlock()
	f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		log.Printf("open log: %v", err)
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "=== %s\nFROM: %s\nRCPT: %s\n%s\n", time.Now().UTC().Format(time.RFC3339), from, strings.Join(rcpts, ", "), body)
}
