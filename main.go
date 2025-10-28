package main

import (
	"bytes"
	"fmt"
	"os"
)

func main() {
	file, fileErr := os.Open("message.txt")
	if fileErr != nil {
		fmt.Println("Error opening file")
	}
	defer file.Close()

	currentLine := ""
	for {
		data := make([]byte, 8)
		n, err := file.Read(data)
		if err != nil {
			fmt.Printf("error: %s\n", err.Error())
			break
		}

		data = data[:n]
		if i := bytes.IndexByte(data, '\n'); i != -1 {
			currentLine += string(data[:i])
			fmt.Printf("read: %s\n", currentLine)
			data = data[i+1:]
			currentLine = ""
		}
		currentLine += string(data)
	}
}
