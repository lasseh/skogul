/*
 * skogul, cmd/skogul tests
 *
 * Copyright (c) 2026 Telenor Norge AS
 * Author(s):
 *  - Lasse Haugen
 *
 * This library is free software; you can redistribute it and/or
 * modify it under the terms of the GNU Lesser General Public
 * License as published by the Free Software Foundation; either
 * version 2.1 of the License, or (at your option) any later version.
 *
 * This library is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the GNU
 * Lesser General Public License for more details.
 *
 * You should have received a copy of the GNU Lesser General Public
 * License along with this library; if not, write to the Free Software
 * Foundation, Inc., 51 Franklin Street, Fifth Floor, Boston, MA
 * 02110-1301  USA
 */

package main

import (
	"errors"
	"testing"
	"time"

	"github.com/telenornms/skogul/config"
)

type fakeReceiver func() error

func (f fakeReceiver) Start() error { return f() }

func TestRunReceivers(t *testing.T) {
	failure := errors.New("no")
	finishes := fakeReceiver(func() error { return nil })
	fails := fakeReceiver(func() error { return failure })
	blocks := fakeReceiver(func() error { select {} })
	for name, c := range map[string]struct {
		receivers []fakeReceiver
		want      error
	}{
		"all finish":              {[]fakeReceiver{finishes, finishes}, nil},
		"one fails, one goes on":  {[]fakeReceiver{fails, blocks}, failure},
		"one fails, one finishes": {[]fakeReceiver{finishes, fails}, failure},
	} {
		t.Run(name, func(t *testing.T) {
			receivers := make(map[string]*config.Receiver)
			for i, r := range c.receivers {
				receivers[string(rune('a'+i))] = &config.Receiver{Receiver: r}
			}
			got := make(chan error, 1)
			go func() { got <- runReceivers(receivers) }()
			select {
			case err := <-got:
				if !errors.Is(err, c.want) {
					t.Errorf("got %v, want %v", err, c.want)
				}
			case <-time.After(5 * time.Second):
				t.Error("still running")
			}
		})
	}
}
