/*
 * skogul, rabbitmq-receiver
 *
 * Copyright (c) 2023 Telenor Norge AS
 * Author(s):
 *  - Kamil Oracz <kamil.oracz@telenor.no>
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

package receiver

import (
	"errors"
	"net/url"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/telenornms/skogul"
)

var rabbitmqLog = skogul.Logger("receiver", "rabbitmq")

type Rabbitmq struct {
	Username skogul.Secret      `doc:"Username for rabbitmq instance"`
	Password skogul.Secret      `doc:"Password for rabbitmq instance"`
	Host     string             `doc:"Hostname for rabbitmq instance. Fallback is localhost"`
	Port     string             `doc:"Port for rabbitmq instance. Fallback is 5672"`
	Queue    string             `doc:"Queue to read from"`
	Handler  *skogul.HandlerRef `doc:"Handler used to parse, transform and send data. Default skogul."`
}

func (r *Rabbitmq) Start() error {
	if r.Port == "" {
		r.Port = "5672"
	}

	if r.Host == "" {
		r.Host = "localhost"
	}

	address := url.URL{
		Scheme: "amqp",
		User:   url.UserPassword(r.Username.Expose(), r.Password.Expose()),
		Host:   r.Host + ":" + r.Port,
		Path:   "/",
	}
	conn, err := amqp.Dial(address.String())
	if err != nil {
		return err
	}

	ch, err := conn.Channel()

	if err != nil {
		return err
	}

	_, err = ch.QueueDeclare(
		r.Queue,
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return err
	}

	msgs, err := ch.Consume(
		r.Queue,
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return err
	}

	return r.consume(msgs)
}

// consume handles messages until the connection is lost.
func (r *Rabbitmq) consume(msgs <-chan amqp.Delivery) error {
	for message := range msgs {
		if err := r.Handler.H.Handle(message.Body); err != nil {
			rabbitmqLog.WithError(err).Warn("Unable to handle RabbitMQ message")
		}
	}
	return errors.New("lost the connection to RabbitMQ")
}

func (r *Rabbitmq) Verify() error {
	if r.Handler == nil || r.Handler.Name == "" {
		return skogul.MissingArgument("Handler")
	}

	if r.Username.Expose() == "" {
		return skogul.MissingArgument("Username")
	}

	if r.Password.Expose() == "" {
		return skogul.MissingArgument("Password")
	}

	if r.Queue == "" {
		return skogul.MissingArgument("Queue")
	}

	return nil
}
