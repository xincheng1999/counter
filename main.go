package main

import (
	"fmt"
	"os"
)

func main() {
	data, _ := os.ReadFile("./word.txt")
	fmt.Println("data:", string(data))
}
