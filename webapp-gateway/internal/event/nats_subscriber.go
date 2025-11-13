package event

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	ws "bnet/webapp-gateway/internal/transport/websocket"
)

type NATSSubscriber struct {
	nc  *nats.Conn
	hub *ws.Hub
}

func NewNATSSubscriber(natsURL string, hub *ws.Hub) (*NATSSubscriber, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	sub := &NATSSubscriber{
		nc:  nc,
		hub: hub,
	}

	sub.subscribeToTopics()
	return sub, nil
}

func (s *NATSSubscriber) subscribeToTopics() {
	topics := []string{
		"topology.virtual.created",
		"topology.virtual.updated",
		"topology.virtual.deleted",
		"tree.virtual.updated",
		"reporting.virtual.updated",
	}

	for _, topic := range topics {
		_, err := s.nc.Subscribe(topic, func(msg *nats.Msg) {
			s.handleMessage(topic, msg.Data)
		})
		if err != nil {
			log.Printf("failed to subscribe to topic %s: %v", topic, err)
			continue
		}
		log.Printf("subscribed to NATS topic: %s", topic)
	}
}

func (s *NATSSubscriber) handleMessage(topic string, data []byte) {
	var payload interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		log.Printf("failed to unmarshal NATS message from %s: %v", topic, err)
		return
	}

	wsTopic := mapTopicToWebSocket(topic)
	s.hub.Broadcast(wsTopic, payload)
	log.Printf("broadcasted message from %s to WebSocket topic %s", topic, wsTopic)
}

func mapTopicToWebSocket(natsTopic string) string {
	mapping := map[string]string{
		"topology.virtual.created":  "topology.updated",
		"topology.virtual.updated":  "topology.updated",
		"topology.virtual.deleted":  "topology.updated",
		"tree.virtual.updated":      "tree.updated",
		"reporting.virtual.updated": "reporting.updated",
	}

	if wsTopic, ok := mapping[natsTopic]; ok {
		return wsTopic
	}
	return "notification"
}

func (s *NATSSubscriber) Close() {
	s.nc.Close()
}

