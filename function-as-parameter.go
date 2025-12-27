package main

// import "fmt"


type Filter func(string) string


func sayHelloWithFilter(name string, filter Filter) {
	filteredName := filter(name)
	println("Hello", filteredName)
}

func spamFilter(name string) string {
	badWords := []string{"anjing", "babi", "jangkrik"}

	for _, word := range badWords {
		if word == name {
			return "****"
		}
	}
	return name
}

func main() {
	sayHelloWithFilter("anjing", spamFilter)
	sayHelloWithFilter("abe", spamFilter)
	test := sayHelloWithFilter
	test("babi", spamFilter)
}