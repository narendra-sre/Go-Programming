package main
import "fmt"

func main() {
	myarray := [5]string{"Narendra", "Kumar", "Sivangula", "Nani", "Ram"}
	myslice := myarray[2:4]

	fmt.Printf("myslice = %v\n", myslice)
	fmt.Printf("length = %d\n", len(myslice))
	fmt.Printf("Capacity = %d\n", cap(myslice))
}
