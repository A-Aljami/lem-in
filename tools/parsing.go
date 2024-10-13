package tools

import (
	"bufio"
	// "fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Graph struct {
	edges map[string][]string
}

type Link struct {
	Source string
	Target string
}

type AntFarm struct {
	Graph     *Graph
	NumAnts   int
	StartRoom string
	EndRoom   string
	Rooms     map[string]Room
	Links_Old []Link
	Links     map[string][]string
	RawData   string
}

type Room struct {
	Name string
	X    int
	Y    int
}
type Farm struct {
	Rooms map[string]Room
	Links map[string][]string
}

const (
	red   = "\033[31m"
	reset = "\033[0m"

	green   = "\033[32m"
	blue    = "\033[34m"
	magenta = "\033[35m"
	cyan    = "\033[36m"
)

func NewGraph() *Graph {
	return &Graph{
		edges: make(map[string][]string),
	}
}

var (
	startCount int
	endCount   int
)

func Parse(fileName string) (numberOfAnts int, start, end, RawData, comment string, farm Farm) {
	sampleFile, err := os.OpenFile(fileName, os.O_RDONLY, 0644)
	if err != nil {
		log.Fatalf("%sError opening the file\nThe error is: %v%s", red, err, reset)
	}
	defer sampleFile.Close()

	scanner := bufio.NewScanner(sampleFile)

	var (
		startLine, endLine bool
		// NumAnts int
		lineCounter int = 1
		isRooms     bool
		isLink      bool
	)
	antFarm := &AntFarm{
		Graph: NewGraph(),
		Rooms: make(map[string]Room),
	}

	Farm := Farm{
		Rooms: make(map[string]Room),
		Links: make(map[string][]string),
	}

	for scanner.Scan() {
		line := scanner.Text()

		if IsComment(line) {
			// fmt.Println("comment:", line)
			comment = comment + line + "\n"
			continue
		} else if !IsValidSyntax(line) {
			continue
		}

		switch {
		case (IsValidDigit(line) && antFarm.NumAnts != 0) || (lineCounter != 1 && IsValidDigit(line) && antFarm.NumAnts != 0):
			log.Fatalf("%sERROR: invalid data format, multiple ants number found or the ants number not in the first line%s", red, reset)

		case IsValidDigit(line) && antFarm.NumAnts == 0 && lineCounter == 1:
			numAnts, antError := strconv.Atoi(line)
			if antError != nil || numAnts <= 0 || numAnts > 1000 {
				log.Fatalf("%sERROR: invalid data format, invalid number of ants%s", red, reset)
			}
			antFarm.NumAnts = numAnts

		case IsValidLinking(line) && len(antFarm.Rooms) == 0:
			log.Fatalf("%sERROR: invalid data format, wrong format (Linking)%s", red, reset)

		case IsValidRoomSyntax(line) && isLink:
			log.Fatalf("%sERROR: invalid data format, wrong format (Linking or Rooms)%s", red, reset)

		case IsValidRoomSyntax(line):
			room := ParseRoomMy(line)
			if startLine {
				if antFarm.StartRoom == "" && startCount <= 1 {
					antFarm.StartRoom = room.Name
				} else {
					log.Fatalf("%sERROR: invalid data format, multiple start rooms found%s", red, reset)
				}
				startLine = false
			}
			if endLine {
				if antFarm.EndRoom == "" && endCount <= 1  {
					antFarm.EndRoom = room.Name
				} else {
					log.Fatalf("%sERROR: invalid data format, multiple end rooms found%s", red, reset)
				}
				endLine = false
			}
			antFarm.Rooms[room.Name] = room
			antFarm.Graph.AddVertex(room.Name)
			isRooms = true

		case IsValidLinking(line) && isRooms:
			parts := strings.Split(line, "-")

			room1, room2 := parts[0], parts[1]

			Farm.Links[room1] = append(Farm.Links[room1], room2)
			Farm.Links[room2] = append(Farm.Links[room2], room1)

			link := ParseLinkMy(line)
			antFarm.Links_Old = append(antFarm.Links_Old, link)
			antFarm.Graph.AddEdge(link.Source, link.Target)
			isLink = true

		case line == "##start":
			startLine = true
			startCount++

		case line == "##end":
			endLine = true
			endCount++
		default:
			if !IsValidSyntax(line) && lineCounter != 1 {
				log.Fatalf("%sERROR: invalid data format%s", red, reset)
			}
		}

		antFarm.RawData += line + "\n"
		lineCounter++
	}

	Farm.Rooms = antFarm.Rooms

	return antFarm.NumAnts, antFarm.StartRoom, antFarm.EndRoom, antFarm.RawData, comment, Farm
}

func IsNum(str string) bool {
	_, err := strconv.Atoi(str)
	return err == nil
}
