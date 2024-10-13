package tools

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func IsValidSyntax(s string) bool {
	if s == "##start" || s == "##end" || IsValidLinking(s) || IsValidRoomSyntax(s) || IsComment(s) || IsValidDigit(s) {
		return true
	}
	return false
}

func DuplicatesRooms(rooms map[string]Room) bool {
	roomNames := make(map[string]bool)
	for _, room := range rooms {
		if roomNames[room.Name] {
			return true
		}
		roomNames[room.Name] = true
	}
	return false
}

func DuplicatesRoomsCord(rooms map[string]Room) bool {
	coords := make(map[string]bool)
	for _, room := range rooms {
		coord := fmt.Sprintf("%d,%d", room.X, room.Y)
		if coords[coord] {
			return true
		}
		coords[coord] = true
	}
	return false
}

func IsValidDigit(NumStr string) bool {
	re := regexp.MustCompile(`^\d+$`)
	return re.MatchString(NumStr)
}

func IsValidLinking(sentence string) bool {
	re := regexp.MustCompile(`(^([^\s])+(-)([^\s])+$)`)
	return re.MatchString(sentence)
}

func IsValidRoomSyntax(sentence string) bool {
	re := regexp.MustCompile(`^[^L#].*\s\d+\s\d+$`)
	return re.MatchString(sentence)
}

func IsComment(s string) bool {
	one := false
	tow := false

	start := 1
	for _, l := range s {
		if l == '#' && start == 1 {
			one = true
		} else if start == 2 && l != '#' {
			tow = true
			break
		}
		start++
	}

	if one && tow {
		return true
	}

	return false
}

func ParseRoomMy(line string) Room {
	parts := strings.Split(line, " ")
	x, _ := strconv.Atoi(parts[1])
	y, _ := strconv.Atoi(parts[2])
	return Room{Name: parts[0], X: x, Y: y}
}

func ParseLink_V2(line string, farm Farm) (Links map[string][]string) {
	parts := strings.Split(line, "-")

	room1, room2 := parts[0], parts[1]

	farm.Links[room1] = append(farm.Links[room1], room2)
	farm.Links[room2] = append(farm.Links[room2], room1)
	return farm.Links
}
