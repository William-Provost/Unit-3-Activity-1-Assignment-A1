/**
 * @author William Provost
 * @version 1.0.0
 * @date 2025-11-04
 * @fileoverview This program displays and calculates the area of a circle with a radius of 5.6 cm.
*/

// initialize numbers
const PI: number = 3.1416;
const RADIUS: number = 5.6;

// INPUT - none (radius is already defined)

// PROCESS
// calculate the area of the circle
let area: number = PI * RADIUS * RADIUS;

// OUTPUT
// display the result
console.log(
  "The area of a circle with a radius of " + RADIUS + " cm is: " + area + " cm²"
);

console.log("\nDone");