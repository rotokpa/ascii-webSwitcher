package main 


import (
	"strings"
	"os"
)

func readBanner(filename string) ([]string, error) {
	data, err := os.ReadFile("banners/"+ filename)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil 
}

func generate(input string, banner []string) string {
	if input == "" {
		return ""
	}
	input = strings.ReplaceAll(input, "\n", "\\n")
	words := strings.Split(input, "\\n")
	var result strings.Builder 
	for _, word := range words {
		if word == "" {
			result.WriteByte('\n')
			continue
		}

		for i := range 8 {
			for _, cha := range word {
				if cha >= 32 && cha <= 126 {
					w := (int(cha)-32)*9 + 1
					if w+i < len(banner) {
						result.WriteString(banner[w+i])
					}
				}
			}
			result.WriteByte('\n')
		}
	}
	return result.String()
}