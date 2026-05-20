package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Enter your age: ")
	ageStr, _ := reader.ReadString('\n')
	age, _ := strconv.Atoi(strings.TrimSpace(ageStr))

	fmt.Print("Enter your height (cm): ")
	hStr, _ := reader.ReadString('\n')
	height, _ := strconv.ParseFloat(strings.TrimSpace(hStr), 64)

	fmt.Println(BuildCard(name, age, height))
	fmt.Printf("25 C = %.2f F\n", CelsiusToFahrenheit(25))
}
