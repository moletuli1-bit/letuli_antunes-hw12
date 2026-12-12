package main

import (
	"bufio"
	"log"
	"os"
	"strings"
	"strconv"
	"fmt"
)

func readFiles () ([]City, County) {
	city, c_err := os.Open("city.txt")
	roads, r_err := os.Open("roads.txt")
	if c_err != nil {
		log.Fatal(c_err)
	}
	if r_err != nil {
		log.Fatal(r_err)
	}
	defer city.Close()
	defer roads.Close()

	//create readers to read line by line
	city_scanner := bufio.NewScanner(city)

	var city_info []City
	var county County

	//build list of cities with their information
	for city_scanner.Scan() {
		fields := strings.Fields(city_scanner.Text())
		if len(fields) < 5 {
			continue
		}
		id, err := strconv.Atoi(fields[0])
		if err != nil {
			log.Fatal(err)
		}
		code := fields[1]
		name := fields[2]
		population, err := strconv.Atoi(fields[3])
		if err != nil {
			log.Fatal(err)
		}
		elevation, err := strconv.Atoi(fields[4])
		if err != nil {
			log.Fatal(err)
		}

		c := NewCity(id, code, name, population, elevation)
		city_info = append(city_info, c)
	}
	if err := city_scanner.Err(); err != nil {
		log.Fatal(err)
	}

	//build a double map (like double array) where the first index
	//tells you where you are coming FROM, while the second index
	//tell you where you are heading TO, the value of that is the
	//dist (uses the city ids, not the name or code)
	//EX:
	//	county[0][1]
	road_scanner := bufio.NewScanner(roads)
	for road_scanner.Scan() {
		fields := strings.Fields(road_scanner.Text())
		if len(fields) < 3 {
			continue
		}
		from, err := strconv.Atoi(fields[0])
		to, err := strconv.Atoi(fields[1])
		dist, err := strconv.Atoi(fields[2])
		if err != nil {
			log.Fatal(err)
		}
		county.AddRoad(from, to, dist)
	}
	if err := road_scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return city_info, county
}

func main() {
	from_city_code := os.Args[1]
	to_city_code := os.Args[2]
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <FROM_CODE> <TO_CODE>")
		os.Exit(1)
	}

	city_data, county := readFiles()

	//check if given code is valid and retrieve the ids for algorithm
	to_id, from_id := -1, -1
	for i := range city_data {
		if strings.EqualFold(city_data[i].code, to_city_code) {
			to_id = i
		} 
		if strings.EqualFold(city_data[i].code, from_city_code) {
			from_id = i
		}
	}
	if from_id == -1 {
		fmt.Printf("Invalid city code: %s\n", os.Args[0])
		os.Exit(1)
	}
	if to_id == -1 {
		fmt.Printf("Invalid city code: %s\n", os.Args[1])
		os.Exit(1)
	}

	//only prints direct roads right now
	fmt.Printf("Direct road from %s to %s is: %d miles\n",
			  city_data[from_id].code, city_data[to_id].code, county.roads[from_id][to_id])

	//MOCK: testing data configuration (data retrieval works)
	// for from, tos := range county.roads {
	// 	for to, dist := range tos {
	// 		fmt.Printf("From %s to %s is: %d miles\n",
	// 					city_data[from].code, 
	// 					city_data[to].code, dist)
	// 	}
	// }
}
