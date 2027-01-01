package notify

import (
	"bufio"
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jiangbyte/acoj/common/appcfg"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type capturedMail struct {
	from string
	to   string
	data string
}

func startPlainSMTP(t *testing.T) (host string, port int, got *capturedMail, closeFn func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	got = &capturedMail{}
	var mu sync.Mutex
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
		write := func(s string) {
			_, _ = rw.WriteString(s)
			_ = rw.Flush()
		}
		write("220 localhost ESMTP\r\n")
		for {
			line, err := rw.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				write("250-localhost\r\n250 OK\r\n")
			case strings.HasPrefix(cmd, "MAIL FROM:"):
				mu.Lock()
				got.from = strings.TrimSpace(line[10:])
				mu.Unlock()
				write("250 OK\r\n")
			case strings.HasPrefix(cmd, "RCPT TO:"):
				mu.Lock()
				got.to = strings.TrimSpace(line[8:])
				mu.Unlock()
				write("250 OK\r\n")
			case cmd == "DATA":
				write("354 End data with <CR><LF>.<CR><LF>\r\n")
				var b strings.Builder
				for {
					dline, err := rw.ReadString('\n')
					if err != nil {
						return
					}
					if dline == ".\r\n" {
						break
					}
					b.WriteString(dline)
				}
				mu.Lock()
				got.data = b.String()
				mu.Unlock()
				write("250 OK\r\n")
			case cmd == "QUIT":
				write("221 Bye\r\n")
				return
			default:
				write("250 OK\r\n")
			}
		}
	}()
	addr := ln.Addr().(*net.TCPAddr)
	return "127.0.0.1", addr.Port, got, func() {
		_ = ln.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
}

func TestAppSenderSMTPUsesLatestMailConfig(t *testing.T) {
	host, port, got, closeFn := startPlainSMTP(t)
	defer closeFn()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer mr.Close()
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	loader := &memLoader{list: []appcfg.Item{
		item(appcfg.KeyMailMode, "smtp"),
		item(appcfg.KeyMailHost, host),
		item(appcfg.KeyMailPort, itoa(port)),
		item(appcfg.KeyMailFrom, "noreply@example.com"),
		item(appcfg.KeyMailSSL, "false"),
	}}
	appCfg := appcfg.New(rdb, loader, time.Minute)
	sender := NewAppSender(appCfg)
	if err := sender.Send(context.Background(), Message{
		To: "user@example.com", Subject: "验证码", Body: "654321",
	}); err != nil {
		t.Fatalf("smtp send: %v", err)
	}
	if !strings.Contains(got.data, "654321") {
		t.Fatalf("smtp body missing code: %q", got.data)
	}
	if !strings.Contains(got.to, "user@example.com") {
		t.Fatalf("smtp rcpt=%q", got.to)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
