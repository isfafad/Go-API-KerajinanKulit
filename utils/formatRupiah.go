package utils

import "fmt"

func FormatRupiah(amount int) string {
	str := fmt.Sprintf("%d", amount)
	n := len(str)
	if n <= 3 {
		return str
	}

	var result string
	for i := 0; i < n; i++ {
		if i > 0 && (n-i)%3 == 0 {
			result += "."
		}
		result += string(str[i])
	}
	return result
}
