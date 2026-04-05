package main

import (
	"fmt"
	"github.com/gorilla/websocket"
	"math/rand"
	"net/http"
	"strconv"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	Conn *websocket.Conn
	ID   int
	Position
}

type Position struct {
	Left  int    `json:"left"`
	Top   int    `json:"top"`
	ID    int    `json:"id"`
	Color string `json:"color"`
	Type  string `json:"type"`
}

var clients []Client

func websocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	id := rand.Intn(100)
	c := Client{conn, id, Position{0, 0, id, getColor(), "init"}}
	for _, client := range clients {
		conn.WriteJSON(Position{
			client.Position.Left,
			client.Position.Top,
			client.Position.ID,
			client.Position.Color,
			"",
		})
		client.Conn.WriteJSON(Position{
			c.Left,
			c.Top,
			c.ID,
			c.Color,
			"",
		})
	}

	err = conn.WriteJSON(c.Position)
	if err != nil {
		c.Conn.Close()
		return
	}

	clients = append(clients, c)

	for {
		var position Position
		err = conn.ReadJSON(&position)
		if err != nil {
			var disconnectId int
			for idx, client := range clients {
				if client.Conn == conn {
					disconnectId = client.ID
					clients = append(clients[:idx], clients[idx+1:]...)
					break
				}
			}

			fmt.Println("disconnect")
			conn.Close()

			for _, client := range clients {
				client.Conn.WriteJSON(Position{0, 0, disconnectId, "", "delete"})
			}

			fmt.Println(err)
			return
		}

		fmt.Printf("top: " + strconv.Itoa(position.Top) + ", left: " + strconv.Itoa(position.Left))
		fmt.Printf(", ID: %d, Color %v\n", position.ID, position.Color)

		for idx, client := range clients {
			if client.ID == position.ID {
				clients[idx].Top = position.Top
				clients[idx].Left = position.Left
				clients[idx].Color = position.Color
				continue
			}

			err = client.Conn.WriteJSON(Position{
				Left:  position.Left,
				Top:   position.Top,
				ID:    position.ID,
				Color: position.Color})
			if err != nil {
				fmt.Println("disconnect")
				client.Conn.Close()
				clients = append(clients[:idx], clients[idx+1:]...)
				continue
			}
		}
	}
}

func getColor() string {
	colors := []string{"blue", "green", "red", "yellow", "orange"}
	randomColorIdx := rand.Intn(len(colors))
	return colors[randomColorIdx]
}

func main() {
	http.HandleFunc("/ws", websocketHandler)

	fmt.Println("start server on :8080")
	http.ListenAndServe(":8080", nil)
}
