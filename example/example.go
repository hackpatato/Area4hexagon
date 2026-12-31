package main

import (
	"fmt"
	"log"

	"github.com/hackpatato/Area4hexagon"
)
func main() {
	var S float64 
	fmt.Println("SideLength ? ")
	fmt.Scan(&S)
	A, err := Area4hexagon.RegularHexagon(S)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(A)
}
