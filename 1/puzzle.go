package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func part1() {
	file, err := os.Open("input")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	dial := 50
	ans := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		direction := string(line[0])
		distance, _ := strconv.Atoi(strings.TrimSpace(string(line[1:])))
		switch direction {
		case "R":
			dial = (((dial + distance) % 100) + 100) % 100

		case "L":
			dial = (((dial - distance) % 100) + 100) % 100
		}
		if dial == 0 {
			ans += 1
		}
	}
	fmt.Println(ans)
}
func part2() {
	file, err := os.Open("input")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	dial := 50
	new_dial := dial
	ans := 0
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		direction := string(line[0])
		distance, _ := strconv.Atoi(strings.TrimSpace(string(line[1:])))
		if direction == "L" {
			for i := 0; i < distance; i++ {
				new_dial = (((new_dial - 1) % 100) + 100) % 100
				if new_dial == 0 {
					ans += 1
				}
			}
		}
		if direction == "R" {
			for i := 0; i < distance; i++ {
				new_dial = (((new_dial + 1) % 100) + 100) % 100
				if new_dial == 0 {
					ans += 1
				}
			}
		}
	}
	fmt.Println(ans)
}
func main() {
	part1()
	part2()
}
