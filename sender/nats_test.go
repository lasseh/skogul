package sender_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/telenornms/skogul"
	"github.com/telenornms/skogul/config"
	"github.com/telenornms/skogul/sender"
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
	      "sender": "nats_s"
	    }
	  },
	  "senders": {
	    "nats_s": {
	      "type": "nats",
	      "servers": "nats://0.0.0.0:4222",
	      "subject": "nats.sender"
	    }
	  }
	}`))
	if err != nil {
		t.Errorf("Failed to load config: %s", err)
	}

	ns := config.Senders["nats_s"].Sender.(*sender.Nats)

	if ns == nil {
		t.Error("Bad config")
	}
}

// fakeNats says hello to anyone who connects, answers pings, and passes on
// every other line it receives.
func fakeNats(t *testing.T, info string) (string, chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	lines := make(chan string, 100)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				fmt.Fprintf(conn, "INFO %s\r\n", info)
				scanner := bufio.NewScanner(conn)
				for scanner.Scan() {
					if scanner.Text() == "PING" {
						fmt.Fprint(conn, "PONG\r\n")
						continue
					}
					lines <- scanner.Text()
				}
			}()
		}
	}()
	return "nats://" + ln.Addr().String(), lines
}

func TestNatsNoPasswordWithoutTLS(t *testing.T) {
	for name, s := range map[string]*sender.Nats{
		"bad certificate": {TLSClientCert: "/nonexistent.pem", TLSClientKey: "/nonexistent.key"},
		"no key":          {TLSClientCert: "/nonexistent.pem"},
		"bad ca":          {TLSCACert: "/nonexistent.pem"},
		"insecure":        {Insecure: true},
	} {
		t.Run(name, func(t *testing.T) {
			url, lines := fakeNats(t, `{"max_payload":1000}`)
			s.Servers, s.Subject, s.Username, s.Password = url, "test", "user", "hunter2"
			err := s.Send(createContainer())
			if name != "insecure" && err == nil {
				t.Errorf("Send did not fail")
			}
			select {
			case line := <-lines:
				t.Errorf("sent without encryption: %s", line)
			case <-time.After(300 * time.Millisecond):
			}
		})
	}
}

func TestNatsOddMetrics(t *testing.T) {
	url, lines := fakeNats(t, `{"max_payload":100}`)
	s := &sender.Nats{Servers: url, Subject: "test", SubjectAppend: []string{"vlan"}}
	big := &skogul.Metric{Data: map[string]any{"text": strings.Repeat("x", 100)}}
	small := &skogul.Metric{Metadata: map[string]any{"vlan": 100}, Data: map[string]any{"a": 1}}
	err := s.Send(&skogul.Container{Metrics: []*skogul.Metric{big, small}})
	if !errors.Is(err, nats.ErrMaxPayload) {
		t.Errorf("wanted an error for the metric that is too large, got: %v", err)
	}
	timeout := time.After(5 * time.Second)
	for {
		select {
		case line := <-lines:
			if strings.HasPrefix(line, "PUB test.100 ") {
				return
			}
		case <-timeout:
			t.Fatalf("the other metric was not published on test.100")
		}
	}
}
