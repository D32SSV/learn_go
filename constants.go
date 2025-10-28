package main

import (
	"fmt"
	"math"
)

const c = 50

func testConst() {
	const c int64 = 99
	degrees := 45.0
    
	radians := degrees * math.Pi / 180.0
	fmt.Println("This is const testing", c, math.Tan(radians))
}
