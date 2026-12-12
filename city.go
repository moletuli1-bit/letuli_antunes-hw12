package main

type City struct {
	id int
	code string
	name string
	pop int
	elev int
}

func NewCity(id int, code string, name string, 
			 pop int, elev int) City {
	c := City{id, code, name, pop, elev}
	return c
}

