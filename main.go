package main

import "fmt"

func main()  {
	var name = "abdur"
	name = "aku abe"
	const location = 12

	address := "Surakarta"

	fmt.Println(name)
	fmt.Println(location)
	fmt.Println(address)

	if length := len(name); length > 5 {
		fmt.Println("nama terlalu panjang")
	} else{
		fmt.Println("nama ideal")
	}
	
	sayHello("abe")
	addition(4, 6)
}

func sayHello(firstName string){
	
	fmt.Println("Hello", firstName)
}

func addition(num1, num2 int){
	fmt.Println("The sum of", num1, "&", num2, "is = ", num1 + num2)
}