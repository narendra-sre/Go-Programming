package main
import "fmt"

func main() {
	var arr1 = [4]int{1,2,3,4}
	arr2 := [...]int{6,7,8,9}

	fmt.Println(arr1)
	fmt.Println(arr1[0])
	fmt.Println(arr2[3])
	arr2[3] = 10
	fmt.Println(arr2)
	
	arr3 := [5]int{1:10,3:20}
	fmt.Println(arr3)

	arr4 := [4]string{"Narendra", "Kumar", "Sivangula"}
	fmt.Println(arr4)
	fmt.Println(len(arr4))
	fmt.Println(len(arr2))
}
