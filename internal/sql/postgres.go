/*
 * skogul, PostgreSQL connection utilities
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

package sql

import (
	"context"
	"database/sql"
	"net"
	"time"

	"github.com/lib/pq"
)

// OpenPostgres is sql.Open for PostgreSQL, except that no single read or
// write on a connection waits longer than timeout. lib/pq only uses the
// context to ask the server to cancel, and then keeps waiting for the
// server to answer, so a context alone doesn't end a query to a server
// that has stopped answering.
func OpenPostgres(connStr string, timeout time.Duration) (*sql.DB, error) {
	connector, err := pq.NewConnector(connStr)
	if err != nil {
		return nil, err
	}
	connector.Dialer(deadlineDialer{timeout: timeout})
	return sql.OpenDB(connector), nil
}

type deadlineDialer struct {
	net.Dialer
	timeout time.Duration
}

// DialContext is what lib/pq uses, the other two only satisfy pq.Dialer.
func (d deadlineDialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := d.Dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}
	return &deadlineConn{Conn: conn, timeout: d.timeout}, nil
}

func (d deadlineDialer) Dial(network, address string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, address)
}

func (d deadlineDialer) DialTimeout(network, address string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return d.DialContext(ctx, network, address)
}

type deadlineConn struct {
	net.Conn
	timeout time.Duration
	pinned  bool
}

// SetDeadline is called by lib/pq to put connect_timeout over the whole
// handshake, and to clear it afterwards. Leave the deadline alone in
// between, or each read would extend it.
func (c *deadlineConn) SetDeadline(t time.Time) error {
	c.pinned = !t.IsZero()
	return c.Conn.SetDeadline(t)
}

func (c *deadlineConn) Read(b []byte) (int, error) {
	if !c.pinned {
		if err := c.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Read(b)
}

func (c *deadlineConn) Write(b []byte) (int, error) {
	if !c.pinned {
		if err := c.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Write(b)
}
