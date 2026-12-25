package main

import "fmt"

const service = "orders-api"

func main() {
	var requests int = 1200
	var failed int
	var region string
	var healthy bool
	totalMs := 54321
	var bytesSent int64 = 9_000_000_000
	var retries uint8 = 255

	retries++ // uint8 holds 0..255. What is 255 + 1?

	avgMs := float64(totalMs) / float64(requests)
	errorRate := float64(failed) / float64(requests) * 100

	fmt.Println("service:", service, "| int division:", totalMs/requests)
	fmt.Printf("requests=%d failed=%d region=%q healthy=%v\n", requests, failed, region, healthy)
	fmt.Printf("bytesSent=%d retries=%d\n", bytesSent, retries)
	fmt.Printf("avg=%.2f ms, errorRate=%.2f%%, service=%s\n", avgMs, errorRate, service)
	fmt.Printf("%v is %T | %v is %T | %v is %T | %v is %T\n",
		totalMs, totalMs, avgMs, avgMs, retries, retries, bytesSent, bytesSent)

	// Experiment 1: uncomment the next line, run `go run .` again. A string in an int box?
	// var x int = "hello"

	// Experiment 2: uncomment the next line. Go will not mix int and float64 for you.
	// fmt.Println(totalMs / avgMs)

	// Experiment 3: uncomment the next line. A variable that nobody reads.
	// unused := 42
}
