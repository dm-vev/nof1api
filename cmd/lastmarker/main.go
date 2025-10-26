package main

import (
	"context"
	"fmt"
	"log"

	"github.com/dm-vev/nof1api"
)

func main() {
	client := nof1api.NewClient()

	marker, err := client.LastMarker(context.Background())
	if err != nil {
		log.Fatalf("fetch last marker: %v", err)
	}

	fmt.Printf("Последний доступный маркер: %d\n", marker)
}
