package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/aiden0439/log-systema/pkg/common"
)

func main() {
    serviceName := "mock-payment-service"
	fmt.Printf("Starting %s...\n",serviceName)
	for{
		entry :=common.LogEntry{
			Time:    time.Now(),
			Level:   getRandomLevel(),
			Service: serviceName,
			Content: "Processing payment transaction...",
			TraceId: fmt.Sprintf("trace-%d", time.Now().UnixNano()),
			Host:    "localhost",
		}
		jsonBytes, err := json.Marshal(&entry)
		if err != nil {
			fmt.Printf("err is %s",err)
		}
		fmt.Fprintln(os.Stdout,string(jsonBytes))
		time.Sleep(1 * time.Second)
	}
}

func getRandomLevel() string {
	levels := []string{"INFO", "WARN", "ERROR", "DEBUG"}
	return levels[rand.Intn(len(levels))]
}