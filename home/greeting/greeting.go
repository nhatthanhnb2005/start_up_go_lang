package greeting

import (
	"fmt"
)
func Hello(name string )string {
	mess:= fmt.Sprintf("hi, %v.Wellcome!", name)
	return mess


}
