//go:build windows

package main

import (
	"fmt"
	"time"
)

func startMonitoring() {
	fmt.Println("Start Windows script")

	for {
		time.Sleep(10 * time.Second)
	}
}
