package mqtt

import (
	"log"

	paho "github.com/eclipse/paho.mqtt.golang"
)

type Client struct {
	client paho.Client
}

func NewClient(brokerURL string, clientID string) (*Client, error) {
	opts := paho.NewClientOptions()
	opts.AddBroker(brokerURL)
	opts.SetClientID(clientID)

	opts.OnConnect = func(c paho.Client) {
		log.Println("MQTT connected successfully")
	}
	opts.OnConnectionLost = func(c paho.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	}

	client := paho.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, token.Error()
	}

	return &Client{client: client}, nil
}

func (c *Client) Subscribe(topic string, handler paho.MessageHandler) {
	token := c.client.Subscribe(topic, 1, handler)
	token.Wait()
	log.Printf("Subscribed to topic: %s", topic)
}

func (c *Client) Publish(topic string, payload interface{}) {
	token := c.client.Publish(topic, 1, false, payload)
	token.Wait()
}
