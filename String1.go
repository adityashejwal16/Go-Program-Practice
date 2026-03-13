package main
import(
	"fmt"
	"strings"
)

func main(){
	str :=" Hello GoLang "

	trimmed := strings.TrimSpace(str)

	fmt.Println("Original:", str)
	fmt.Println("Trimmed:", trimmed)
}