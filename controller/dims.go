package controller

import "math"

var IconH = 40
var IconW = 40
var IconS = 32.0
var LargeIconS = 48.0
var LargeIconD = 60.0

// LargeIconW is the horizontal distance of large icons, LargeIconD is the vertical.
var LargeIconW = 60.0

// secondRowTop is where the icons below the main icons of the control panel start.
func secondRowTop() float64 {
	return firstRowTop() + LargeIconD
}

// topBarSY is the height of the bar with the date and the money.
func topBarSY() float64 {
	return IconS + 9
}

// firstRowTop is where the main icons start, with the same space above them as between the rows.
func firstRowTop() float64 {
	return topBarSY() + math.Max(LargeIconD-LargeIconS, 10)
}
