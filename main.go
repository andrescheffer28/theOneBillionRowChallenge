package main

import (
	"bufio"
	"os"
	"strings"
)

type Measurement struct {
	Nome  string
	Min   float64
	Max   float64
	Sum   float64
	Count int64
}

func main() {
	measurement, err := os.Open("measurements.txt")
	if err != nil {
		panic(err)
	}
	defer measurement.Close()

	scanner := bufio.NewScanner(measurement)
	for scanner.Scan() {
		rawData := scanner.Text()
		semicolon := strings.Index(rawData, ";")
		location := rawData[:semicolon]
		tmp := rawData[semicolon+1:]
	}
}
