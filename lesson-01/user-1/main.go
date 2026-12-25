package main

import "fmt"

// formatSize turns a number of bytes into text such as "20.00 KB".
func formatSize(bytes int64) string {
	// TODO: pick B, KB, MB or GB, and return the size with two decimals.
	return "TODO"
}

func main() {
	names := []string{"favicon.ico", "app.js", "photo.jpg", "backup.tar"}
	sizes := []int64{512, 20480, 3145728, 5368709120}

	// TODO: print the heading, one aligned line per file, and the total.
	for i, name := range names {
		fmt.Println(name, sizes[i], formatSize(sizes[i]))
	}
}
