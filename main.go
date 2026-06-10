package main

import "fmt"

const LoginToken string = "Ghodi" //this is public

func main() {

	var username string = "Mansi Patil"
	fmt.Println(username)
	fmt.Printf("Variable is of type : %T \n", username)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("Variable is of type : %T \n", isLoggedIn)
	
	var smallVal uint8 = 255
	fmt.Println(smallVal)
	fmt.Printf("Variable is of type : %T \n", smallVal)

	var anotherSmallVal uint16 = 256
	fmt.Println(anotherSmallVal)
	fmt.Printf("Variable is of type : %T \n",  anotherSmallVal)

	var SmallFloat float32 = 256.0
	fmt.Println(SmallFloat)
	fmt.Printf("Variable is of type : %T \n",  SmallFloat)

	//default values and aliasing
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type : %T \n",  anotherVariable)

	//implicit variable declaration
	var website = "www.mansipatil.com"
	fmt.Println(website)
 
	//no var style
	numberOfUsers := 3000.084
	fmt.Println(numberOfUsers)

	fmt.Println(LoginToken)
	fmt.Printf("Variable is of type : %T \n",  LoginToken)

	var a = "intial value"
	fmt.Println(a)
	
	var b, c int = 1, 2
	fmt.Println(b, c)

	var d, e, f = 1, false, "string"
	fmt.Println(d, e, f)

	var g = false
	fmt.Println(g)

	var h int
	fmt.Println(h)

	var MP int
	fmt.Println(MP)
}



