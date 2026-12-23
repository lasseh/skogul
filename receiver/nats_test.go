package receiver_test

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/telenornms/skogul/config"
	"github.com/telenornms/skogul/receiver"
)

func TestNats(t *testing.T) {
	config, err := config.Bytes([]byte(`
	{
	  "receivers": {
	    "nats_r": {
	      "type": "nats",
	      "servers": "nats://0.0.0.0:4222",
	      "queue": "skogul_queue",
	      "subject": "test.subject",
	      "handler": "test_h"
	    }
	  },
	  "handlers": {
	    "test_h": {
	      "parser": "skogul",
	      "transformers": [],
	      "sender": "test"
	    }
	  },
	  "senders": {
	    "test": {
	      "type": "test"
	    }
	  }
	}`))

	if err != nil {
		t.Errorf("Failed to load config: %s", err)
	}

	nr := config.Receivers["nats_r"].Receiver.(*receiver.Nats)

	if nr == nil {
		t.Error("Bad config")
	}
}

// The server doesn't do TLS, so it must not get the password.
func TestNatsNoPasswordWithoutTLS(t *testing.T) {
	for name, r := range map[string]*receiver.Nats{
		"insecure": {Insecure: true},
		"bad ca":   {TLSCACert: "/nonexistent.pem"},
	} {
		t.Run(name, func(t *testing.T) {
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("failed to listen: %v", err)
			}
			defer ln.Close()
			lines := make(chan string, 10)
			go func() {
				for {
					conn, err := ln.Accept()
					if err != nil {
						return
					}
					fmt.Fprint(conn, "INFO {\"max_payload\":1000}\r\n")
					if scanner := bufio.NewScanner(conn); scanner.Scan() {
						lines <- scanner.Text()
					}
					conn.Close()
				}
			}()
			r.Servers, r.Subject, r.Username, r.Password = "nats://"+ln.Addr().String(), "test", "user", "hunter2"
			// Doesn't return once it has subscribed
			go r.Start()
			select {
			case line := <-lines:
				t.Errorf("sent without encryption: %s", line)
			case <-time.After(500 * time.Millisecond):
			}
		})
	}
}
