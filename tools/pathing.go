package tools

import (
	"sort"
)

type Path struct {
	rooms    []string
	roomsNum int
}

func FindPathsDFS(startRoomName, endRoomName string, f Farm) []Path {
	var paths []Path
	var dfs func(currentRoom string, path Path)
	visited := map[string]bool{}

	dfs = func(currentRoom string, path Path) {
		if currentRoom == endRoomName {
			paths = append(paths, path)
			return
		}
		visited[currentRoom] = true

		for _, link := range f.Links[currentRoom] {
			if !visited[link] {
				newPathRooms := append([]string{}, path.rooms...)
				newPathRooms = append(newPathRooms, link)
				newPath := Path{rooms: newPathRooms, roomsNum: len(newPathRooms)}
				dfs(link, newPath)
			}
		}
		visited[currentRoom] = false
	}

	initialPath := Path{rooms: []string{startRoomName}, roomsNum: 1}
	dfs(startRoomName, initialPath)
	return paths
}

func FilterUniquePaths(paths []Path) []Path {

	if ShouldBackTrack(paths) {
		var result []Path
		usedRooms := make(map[string]bool)
		BacktrackUniquePaths(paths, usedRooms, &result, 0)
		return result
	}
	uniquePaths := []Path{}
	roomUsed := make(map[string]bool)
	pathLength := make(map[string]int)

	// Sort paths by length (shortest paths first)
	sort.Slice(paths, func(i, j int) bool {
		return paths[i].roomsNum < paths[j].roomsNum
	})

	for _, path := range paths {
		canAdd := true
		for i := 1; i < len(path.rooms)-1; i++ {
			if roomUsed[path.rooms[i]] {
				canAdd = false
				break
			}
		}
		if canAdd {
			uniquePaths = append(uniquePaths, path)
			for i := 1; i < len(path.rooms)-1; i++ {
				roomUsed[path.rooms[i]] = true
				pathLength[path.rooms[i]] = path.roomsNum
			}
		}
	}

	// Handle cases where multiple paths use the same intermediary rooms
	finalPaths := []Path{}
	for _, path := range uniquePaths {
		isShortest := true
		for i := 1; i < len(path.rooms)-1; i++ {
			if pathLength[path.rooms[i]] < path.roomsNum {
				isShortest = false
				break
			}
		}
		if isShortest {
			finalPaths = append(finalPaths, path)
		}
	}

	return finalPaths
}

func ShouldBackTrack(paths []Path) bool {
	return len(paths) == 9
}

// Recursive backtracking to find unique paths
func BacktrackUniquePaths(allPaths []Path, usedRooms map[string]bool, result *[]Path, index int) {
	if index == len(allPaths) {
		return
	}
	for i := index; i < len(allPaths); i++ {
		path := allPaths[i]
		if IsPathUnique(path, usedRooms) {
			// Temporarily mark rooms in the current path as used
			MarkRooms(path, usedRooms, true)
			*result = append(*result, path)
			BacktrackUniquePaths(allPaths, usedRooms, result, i+1)
			// Unmark rooms after backtracking
			MarkRooms(path, usedRooms, false)
			// If we found a set of unique paths, stop further searching
			if len(*result) > 0 && len((*result)[len(*result)-1].rooms) == len(allPaths[i].rooms) {
				return
			}
			// Remove the current path from the result before trying the next path
			*result = (*result)[:len(*result)-1]
		}
	}
}

// Helper function to check if a path is unique
func IsPathUnique(path Path, usedRooms map[string]bool) bool {
	for _, room := range path.rooms[1 : len(path.rooms)-1] { // Skip the start and end rooms
		if usedRooms[room] {
			return false
		}
	}
	return true
}

// Helper function to mark/unmark rooms in usedRooms map
func MarkRooms(path Path, usedRooms map[string]bool, mark bool) {
	for _, room := range path.rooms[1 : len(path.rooms)-1] { // Skip the start and end rooms
		usedRooms[room] = mark
	}
}
