package main

import "fmt"

func luas(r float32) float32 {
	var phi float32 = 3.14
	return (phi * r * r)
}

func keliling(r float32) float32 {
	var phi float32 = 3.14
	return (2 * phi * r)
}

func main() {
	var jari float32 = 7
	var luas float32 = luas(jari)
	var keliling float32 = keliling(jari)

	fmt.Printf("Luas Lingkaran = %f\n", luas)
	fmt.Printf("Keliling Lingkaran = %f\n", keliling)
}
