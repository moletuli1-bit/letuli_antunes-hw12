package main

type County struct {
	roads map[int]map[int]int
	//map of from -> map of destination to multiple cities
}

func (c *County) AddRoad(from int, to int, dist int) {
	if c.roads == nil {
		c.roads = make(map[int]map[int]int)
	}
	if c.roads[from] == nil {
		c.roads[from] = make(map[int]int)
	}
	c.roads[from][to] = dist
}