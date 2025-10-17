package main
import "fmt"

// import "rsc.io/quote"
func main(){
	fmt.Println("Helllo World")
	// fmt.Println(quote.Go())
	value();
}

// Go by Example: Values
func value(){
	fmt.Println(1+2)
	fmt.Println("Jai Shiv Shankar"+" "+"Har Har Gange", 1+1, 1>2, 2<3, false==false, true==!false, 1/3, 1.0/3, 1.0/3.0)
}