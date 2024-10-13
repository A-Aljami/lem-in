package tools

import (
	"fmt"
	"strings"
)

// AddVertex adds a vertex to the graph.
func (g *Graph) AddVertex(vertex string) {
	g.edges[vertex] = []string{}
}

// AddEdge adds an edge between two vertices in the graph.
func (g *Graph) AddEdge(source, target string) {
	g.edges[source] = append(g.edges[source], target)
	g.edges[target] = append(g.edges[target], source) // Because it's an undirected graph
}

// BFS performs a breadth-first search from source to target.
func (g *Graph) BFS(source, target string) ([]string, map[string]int, map[string]string) {
	dist := make(map[string]int)
	pred := make(map[string]string)
	for vertex := range g.edges {
		dist[vertex] = -1
	}
	dist[source] = 0

	queue := []string{source}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]

		for _, v := range g.edges[u] {
			if dist[v] == -1 {
				dist[v] = dist[u] + 1
				pred[v] = u
				queue = append(queue, v)
				if v == target {
					return reconstructPath(pred, source, target), dist, pred
				}
			}
		}
	}

	return []string{}, dist, pred
}

func reconstructPath(pred map[string]string, source, target string) []string {
	path := []string{}
	for at := target; at != ""; at = pred[at] {
		path = append([]string{at}, path...)
		if at == source {
			break
		}
	}
	return path
}

func (g *Graph) RemoveEdge(source, target string) {
	for i, v := range g.edges[source] {
		if v == target {
			g.edges[source] = append(g.edges[source][:i], g.edges[source][i+1:]...)
			break
		}
	}
	for i, v := range g.edges[target] {
		if v == source {
			g.edges[target] = append(g.edges[target][:i], g.edges[target][i+1:]...)
			break
		}
	}
}

func findKShortestPaths(g *Graph, source, target string, k int) [][]string {
	shortestPaths := [][]string{}
	originalEdges := copyEdges(g.edges)

	for len(shortestPaths) < k {
		path, _, _ := g.BFS(source, target)
		if len(path) == 0 {
			break // No more paths found
		}
		shortestPaths = append(shortestPaths, path)

		for i := 0; i < len(path)-1; i++ {
			g.RemoveEdge(path[i], path[i+1])
		}
	}

	fmt.Println(shortestPaths)

	g.edges = originalEdges
	return shortestPaths
}

func copyEdges(edges map[string][]string) map[string][]string {
	newEdges := make(map[string][]string)
	for key, value := range edges {
		newEdges[key] = append([]string{}, value...)
	}
	return newEdges
}

// ParseLink parses a link definition from a string.
func ParseLinkMy(line string) Link {
	parts := strings.Split(line, "-")
	return Link{Source: parts[0], Target: parts[1]}
}

// DuplicatesLinking checks for duplicate links.
func DuplicatesLinking(links []Link) bool {
	seen := make(map[string]bool)
	for _, link := range links {
		key := fmt.Sprintf("%s-%s", link.Source, link.Target)
		reverseKey := fmt.Sprintf("%s-%s", link.Target, link.Source)
		if seen[key] || seen[reverseKey] {
			return true
		}
		seen[key] = true
	}
	return false
}

// LinkingNotFound checks if any links reference unknown rooms.
func LinkingNotFound(links []Link, rooms map[string]Room) bool {
	for _, link := range links {
		if _, ok := rooms[link.Source]; !ok {
			return false
		}
		if _, ok := rooms[link.Target]; !ok {
			return false
		}
	}
	return true
}

// MoveAnts moves the ants through the shortest paths.
func (af *AntFarm) MoveAnts() {
	k := 1000 // Number of shortest paths to find
	paths := findKShortestPaths(af.Graph, af.StartRoom, af.EndRoom, k)

	if len(paths) == 0 {
		fmt.Println("No path found from start to end.")
		return
	}

	// Output the ants' moves
	antPosition := make(map[int]string)
	for i := 1; i <= af.NumAnts; i++ {
		antPosition[i] = af.StartRoom
	}

	moveCount := 0
	for {
		moveCount++
		moves := []string{}
		for i := 1; i <= af.NumAnts; i++ {
			for _, path := range paths {
				for j := 0; j < len(path)-1; j++ {
					if antPosition[i] == path[j] {
						nextRoom := path[j+1]
						if !antInRoom(antPosition, nextRoom) || nextRoom == af.EndRoom {
							antPosition[i] = nextRoom
							moves = append(moves, fmt.Sprintf("L%d-%s", i, nextRoom))
							break
						}
					}
				}
			}
		}

		if len(moves) == 0 {
			break
		}

		fmt.Println(strings.Join(moves, " "))
	}

	fmt.Printf("\nTotal moves: %d\n", moveCount)
}

func antInRoom(antPosition map[int]string, room string) bool {
	for _, pos := range antPosition {
		if pos == room {
			return true
		}
	}
	return false
}
