package main

import (
	"bufio"
	"os"
	"strings"
	"time"
)

func ExtractLog(inputFileName string, start, end time.Time) ([]string, error) {
	file, err := os.Open(inputFileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var result []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		dateStr := strings.TrimSpace(line[:10])
		logDate, _ := time.Parse("02.01.2006", dateStr)
		if (logDate.Equal(start) || logDate.After(start)) &&
			(logDate.Equal(end) || logDate.Before(end)) {
			result = append(result, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, os.ErrNotExist
	}

	return result, nil
}
