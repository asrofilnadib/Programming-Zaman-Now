package main

import "fmt"

func main() {
	var months = [...]string{
		"Januari",
		"Februari",
		"Maret",
		"April",
		"Mei",
		"Juni",
		"Juli",
		"Agustus",
		"September",
		"Oktober",
		"November",
		"Desember",
	}

	slice1 := months[10:]
	slice1[0] = "Bulan Baru coy"

	fmt.Println(slice1)
	fmt.Println(len(slice1))
	fmt.Println(cap(slice1))

	sliceDays2 := append(slice1, "wawawa")
	
	fmt.Println(sliceDays2)
	fmt.Println(months)

	newSlice := make([]string, 2, 5)

	newSlice[0] = "Mohammad"
	newSlice[1] = "Asrofil"

	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	newSlice2 := append(newSlice, "Nadib")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))

	toSlice := make([]string, len(newSlice), cap(newSlice))
	copy(toSlice, newSlice)
	fmt.Println(toSlice)
	fmt.Println(len(toSlice))
	fmt.Println(cap(toSlice))

	iniArray := [5]int{1, 2, 3, 4, 5}
	iniSlice := []int{1, 2, 3, 4, 5}

	fmt.Println(iniArray)
	fmt.Println(iniSlice)
}