package main

import "math"

func Dijkstra(cities []City, county County, startID int, targetID int) ([]int, int) {
	numCities := len(cities)
	dist := make([]int, numCities)
	prev := make([]int, numCities)
	visited := make([]bool, numCities)

	for cityID := range dist { // Initially, each city is unreachable
		dist[cityID] = math.MaxInt
		prev[cityID] = -1 // No previous city is known yet
	}

	dist[startID] = 0 // the distance from start is zero

	for {
		current := -1
		minDistance := math.MaxInt

		for cityID := 0; cityID < numCities; cityID++ {
			if !visited[cityID] && dist[cityID] < minDistance {
				current = cityID
				minDistance = dist[cityID]
			}
		}
		if current == -1 {
			break // no reachable unvisited cities remain
		}

		visited[current] = true

		if current == targetID {
			break
		}

		for neighbor, roadDistance := range county.roads[current] {
			// neighbor is a connected city ID.
			// roadDistance is the miles from current to neighbor.
			if visited[neighbor] {
				continue
			}

			candidateDistance := dist[current] + roadDistance // candidateDistance is the route to neighbor through current
			if candidateDistance < dist[neighbor] {           // if its shorter than the route currently recorded, it updates as the new distance
				dist[neighbor] = candidateDistance
				prev[neighbor] = current
			}
		}

	}

	if dist[targetID] == math.MaxInt {
		return nil, -1 // The target could not be reached.
	}

	path := []int{}
	for cityID := targetID; cityID != -1; cityID = prev[cityID] {
		path = append(path, cityID)
	}

	// The path was collected backwards, so reverse it.
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path, dist[targetID]
}
