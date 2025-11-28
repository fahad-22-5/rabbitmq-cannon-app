package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	amqp "github.com/rabbitmq/amqp091-go"
)

type BallEvent struct {
	Type  string `json:"type"` // "enqueued" | "dequeued"
	ID    string `json:"id"`
	Color string `json:"color,omitempty"`
}

var (
	amqpConn  *amqp.Connection
	amqpChan  *amqp.Channel
	queueName = "demo.queue"

	upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			// allow all origins for dev
			return true
		},
	}

	clients   = map[*websocket.Conn]bool{}
	broadcast = make(chan BallEvent)

	colorPool = []string{"red", "blue", "green", "purple", "orange"}
)

func main() {
	rand.Seed(time.Now().UnixNano())

	var err error
	// RabbitMQ on localhost:5672 with guest/guest
	amqpConn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatal("Failed to connect to RabbitMQ:", err)
	}
	defer amqpConn.Close()

	amqpChan, err = amqpConn.Channel()
	if err != nil {
		log.Fatal("Failed to open channel:", err)
	}
	defer amqpChan.Close()

	_, err = amqpChan.QueueDeclare(
		queueName,
		true,  // durable
		false, // auto delete
		false, // exclusive
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		log.Fatal("Failed to declare queue:", err)
	}

	go consumeMessages()
	go broadcastLoop()

	// HTTP routes
	http.HandleFunc("/produce", withCORS(handleProduce))
	http.HandleFunc("/produce-gray", withCORS(handleProduceGray))
	http.HandleFunc("/ws", handleWS)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Println("Backend running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// CORS wrapper for /produce so frontend can call it from another port
func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func handleProduceGray(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := time.Now().Format("150405.000")

	// Notify UI: gray ball entered queue
	broadcast <- BallEvent{
		Type:  "enqueued",
		ID:    id,
		Color: "gray",
	}

	bodyBytes, _ := json.Marshal(map[string]string{
		"id": id,
	})

	err := amqpChan.Publish(
		"",
		queueName,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        bodyBytes,
		},
	)
	if err != nil {
		log.Println("Failed to publish from gray:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

// POST /produce -> publish a message
func handleProduce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	id := time.Now().Format("150405.000") // simple unique-ish id

	// Notify UI: ball entered queue (white)
	broadcast <- BallEvent{
		Type:  "enqueued",
		ID:    id,
		Color: "white",
	}

	bodyBytes, _ := json.Marshal(map[string]string{
		"id": id,
	})

	err := amqpChan.Publish(
		"",        // default exchange
		queueName, // routing key
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        bodyBytes,
		},
	)
	if err != nil {
		log.Println("Failed to publish:", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

// WebSocket endpoint: frontend connects here
func handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS upgrade error:", err)
		return
	}
	defer conn.Close()

	clients[conn] = true
	log.Println("Client connected. Total:", len(clients))

	for {
		if _, _, err := conn.NextReader(); err != nil {
			delete(clients, conn)
			log.Println("Client disconnected. Total:", len(clients))
			break
		}
	}
}

// Consume messages from RabbitMQ and send 'dequeued' events
func consumeMessages() {
	// (Optional but nice) Tell RabbitMQ to give us one message at a time
	err := amqpChan.Qos(1, 0, false)
	if err != nil {
		log.Println("Failed to set QoS:", err)
	}

	msgs, err := amqpChan.Consume(
		queueName,
		"",
		true, // auto-ack
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("Failed to register consumer:", err)
	}

	for msg := range msgs {
		var payload map[string]string
		if err := json.Unmarshal(msg.Body, &payload); err != nil {
			log.Println("Error decoding msg body:", err)
			continue
		}

		id := payload["id"]

		// 🔴 simulate processing time: 1 second per message
		time.Sleep(500 * time.Millisecond)

		color := colorPool[rand.Intn(len(colorPool))]

		// Only after "processing" do we tell the UI it's dequeued
		broadcast <- BallEvent{
			Type:  "dequeued",
			ID:    id,
			Color: color,
		}
	}
}

// Fan out events to all connected WS clients
func broadcastLoop() {
	for ev := range broadcast {
		data, _ := json.Marshal(ev)
		for c := range clients {
			if err := c.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Println("WS write error:", err)
				c.Close()
				delete(clients, c)
			}
		}
	}
}
