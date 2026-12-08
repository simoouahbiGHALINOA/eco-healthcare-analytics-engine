package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-healthcare-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "encounter", Priority: 5},
		{ID: "secondary", Action: "encounter", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Clinical care operations: %v\n", result.Accepted)
}
