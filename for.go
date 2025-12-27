package main

import (
	"fmt"
)

func main(){
	
	students := []string{"abe", "abdur", "fikri"}
	
	for i := 0; i < len(students); i++ {
		fmt.Println(students[i])
	}
	students = append(students, "agus")
	fmt.Println("hasil loop baru")
	for i := 0; i < len(students); i++ {
		fmt.Println(students[i])
	}
	
	//for range
	for nomer, student := range students{
		fmt.Println("index ke - ", nomer, "=", student)
	}
}