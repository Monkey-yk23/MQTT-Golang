package mqtt

import (
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Subscriber struct {
	client  mqtt.Client
	start   mqtt.ClientOptions
	handler SubscribeI
}
type SubscribeI interface {
	Handle(topic string, msg []byte) error
}

var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
	fmt.Printf("Connection lost: %v", err.Error())
}

func NewSubscriber(broker string, h SubscribeI) *Subscriber {
	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID("iot-go").
		SetAutoReconnect(true).
		SetMaxReconnectInterval(30 * time.Second)
	s := &Subscriber{
		handler: h,
	}
	opts.OnConnect = func(c mqtt.Client) {
		log.Println("Connected")
		topic := "devices/+/readings"
		token := c.Subscribe(topic, 0, func(c mqtt.Client, m mqtt.Message) {
			if err := s.handler.Handle(m.Topic(), m.Payload()); err != nil {
				log.Println("handler error:", err)
			}
		})
		token.Wait()
		if err := token.Error(); err != nil {
			log.Println("subscribe error:", err)
		}
	}
	opts.OnConnectionLost = connectLostHandler
	return &Subscriber{
		client:  mqtt.NewClient(opts),
		handler: h,
	}
}
func (s *Subscriber) Start() error {
	token := s.client.Connect()
	token.Wait()
	return token.Error()
}
