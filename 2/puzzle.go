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
		fmt.Println(err)
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	line, err := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	ranges := strings.Split(line, ",")
	ans := 0
	for i := range ranges {
		lower, _ := strconv.Atoi(strings.Split(ranges[i], "-")[0])
		upper, _ := strconv.Atoi(strings.Split(ranges[i], "-")[1])
		for j := lower; j <= upper; j++ {
			if len(strconv.Itoa(j))%2 == 0 {
				if strconv.Itoa(j)[:len(strconv.Itoa(j))/2] == strconv.Itoa(j)[len(strconv.Itoa(j))/2:] {
					// fmt.Println(j)
					ans += j
				}
			}

		}
	}
	fmt.Println(ans)
}
func part2() {
	file, err := os.Open("input")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	line, err := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	ranges := strings.Split(line, ",")
	ans := 0
	for i := range ranges {
		lower, _ := strconv.Atoi(strings.Split(ranges[i], "-")[0])
		upper, _ := strconv.Atoi(strings.Split(ranges[i], "-")[1])
		for j := lower; j <= upper; j++ {
			for patternLen := 1; patternLen <= len(strconv.Itoa(j))/2; patternLen++ {
				if len(strconv.Itoa(j))%patternLen == 0 {
					pattern := strconv.Itoa(j)[:patternLen]
					matched := true
					for k := patternLen; k < len(strconv.Itoa(j)); k += patternLen {
						if strconv.Itoa(j)[k:k+patternLen] != pattern {
							matched = false
							break
						}
					}
					if matched && len(strconv.Itoa(j))/patternLen >= 2 {
						ans += j
						break
					}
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
