package main

import( "fmt")
func main() {
	// message := greeting.Hello("Thanh")
	// fmt.Println(message)
	// fedback := feedback_test.Apply("Câu trả lời của bạn")
	// fmt.Print(fedback)
	// fedback = feedback_test.CallName(feedback_test.Apply(" Câu trả lời đã ho nhận"))
	// fmt.Print(fedback)
	// sum()
	// minus()
	caculation()
}

//	func sum() {
//		a:= 10
//		b:= 20
//		total:= a+b
//		fmt.Print(total)
//	 }
func minus() {
	a := 20
	b := 30
	mus := a - b
	fmt.Print(mus)

}

func caculation(){
	number:=9
	if number %2 == 0 {
	 fmt.Printf("The vald %d is even number", number) }
	 if number% 2 == 1 {
	 fmt.Printf("The vaild %d is odd", number) }
}
