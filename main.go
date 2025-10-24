package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Use: go run main.go file1.txt file2.txt ...")
		return
	}

	unique := make(map[string]struct{})

	for _, path := range os.Args[1:] {
		file, err := os.Open(path)
		if err != nil {
			fmt.Printf("error open %s: %v\n", path, err)
			continue
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()

			// skip coment and empty lines
			if len(line) == 0 || line[0] == '!' {
				continue
			}

			unique[line] = struct{}{}
		}
		if err := scanner.Err(); err != nil {
			fmt.Printf("error read %s: %v\n", path, err)
		}
	}

	out, err := os.Create("merged.txt")
	if err != nil {
		fmt.Println("error write merged.txt:", err)
		return
	}
	defer out.Close()

	for line := range unique {
		fmt.Fprintln(out, line)
	}

	fmt.Printf("%d unique line", len(unique))
}
