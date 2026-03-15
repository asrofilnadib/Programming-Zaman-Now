package main

import "fmt"

func main() {
	type NoKTP string

	var KTPAsrofil NoKTP = "1234567890"

	var contoh string = "222222222"
	var contoh2 NoKTP = NoKTP(contoh)

	fmt.Println(KTPAsrofil)
	fmt.Println(contoh2)
}
