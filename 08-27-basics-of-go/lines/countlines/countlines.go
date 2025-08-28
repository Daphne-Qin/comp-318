package countlines

import (
	"bufio"
	"os"
)

func Count(filename *string) (int, error) {
	// open file
	file, err := os.Open(*filename)
	if err != nil {
		return -1, err
	}

	// count
	result := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		result += 1
	}

	file.Close()
	return result, nil
}
