package fetch

import (
	"bufio"
	"fmt"
	"os"
)

func testing() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		fmt.Println("Received line:", scanner.Text())
	}
}
