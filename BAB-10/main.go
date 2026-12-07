package main

import "fmt"

func main() {
	var angkaArray [3]int
	angkaArray[0] = 10
	angkaArray[1] = 20
	angkaArray[2] = 30

	angkaArrayLangsung := [3]int{10, 20, 30}

	fmt.Println("=== ARRAY ===")
	fmt.Println("Array manual:", angkaArray)
	fmt.Println("Array langsung:", angkaArrayLangsung)
	fmt.Println("Elemen indeks 1:", angkaArrayLangsung[1])

	angkaSlice := []int{10, 20, 30}
	angkaSlice = append(angkaSlice, 40)

	arr := [5]int{1, 2, 3, 4, 5}
	sliceDariArray := arr[1:4]

	fmt.Println("\n=== SLICE ===")
	fmt.Println("Slice:", angkaSlice)
	fmt.Println("Slice dari array arr[1:4]:", sliceDariArray)

	nilai := map[string]int{
		"Andi": 90,
		"Budi": 85,
	}
	nilai["Citra"] = 88
	delete(nilai, "Budi")

	fmt.Println("\n=== MAP ===")
	fmt.Println("Nilai Andi:", nilai["Andi"])
	fmt.Println("Isi map:", nilai)

	val, ok := nilai["Dina"]
	if ok {
		fmt.Println("Dina ditemukan:", val)
	} else {
		fmt.Println("Dina tidak ditemukan")
	}
}
