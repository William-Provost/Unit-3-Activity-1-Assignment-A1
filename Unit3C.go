/**
 * @author William Provost
 * @version 1.0.0
 * @date 2025-11-04
 * @fileoverview This program calculates and displays the area of a circle with a radius of 5.6 cm.
*/

package main

import "fmt"

func main() {
	// initialize constants
	const PI float64 = 3.1416
	const RADIUS float64 = 5.6

	// INPUT - none

	// PROCESS
	// calculate the area of the circle
	area := PI * RADIUS * RADIUS

	// OUTPUT
	// display the result
	fmt.Println("The area of a circle with a radius of", RADIUS, "cm is:", area, "cm²")

	fmt.Println("\nDone")
}
