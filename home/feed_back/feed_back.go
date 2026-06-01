package feedback_test
import ("fmt")
func Apply(name string) string {
	var message string
	message = fmt.Sprintln(name)
	return message

}

func CallName(yourName string) string {

	mess:= fmt.Sprintf("Vâng: %v", yourName )
	return mess
}
