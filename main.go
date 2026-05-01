package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"

	"Slava1989/LogReader/models"
	"Slava1989/LogReader/parser"
)

const top = 10

type urlStat struct {
	url     string
	count   int
	percent float32
}

func main() {
	entries, _ := readLog(os.Stdin)
	stats := topURLs(entries, top)
	printStats(stats)
}

func topURLs(entries []models.Entry, n int) []urlStat {
	countMap, percentMap := getAllURLsWithPercentage(entries)

	stats := make([]urlStat, 0, len(countMap))
	for url, pct := range percentMap {
		stats = append(stats, urlStat{url, countMap[url], pct})
	}

	sort.Slice(stats, func(i, j int) bool {
		return stats[i].percent > stats[j].percent
	})

	if len(stats) > n {
		stats = stats[:n]
	}

	return stats
}

func printStats(stats []urlStat) {
	fmt.Println("==============================================")
	fmt.Println("TOP-10 URLs")
	fmt.Printf("%-40s %-16s %s\n", "URL", "Requests", "%")
	for _, s := range stats {
		fmt.Printf("%-40s %-16d %.2f\n", s.url, s.count, s.percent)
	}
}

func getAllURLsWithPercentage(entries []models.Entry) (map[string]int, map[string]float32) {
	resultMap := make(map[string]int)
	percentURL := make(map[string]float32)
	for _, entry := range entries {
		resultMap[entry.URL]++
	}

	for key := range resultMap {
		percentURL[key] = float32(resultMap[key]) / float32(len(entries)) * 100
	}

	return resultMap, percentURL
}

func readLog(r io.Reader) ([]models.Entry, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	entries := make([]models.Entry, 0)

	var skipped int
	for scanner.Scan() {
		entry, err := parser.ParseLine(scanner.Text())
		if err != nil {
			skipped++
			continue
		}

		entries = append(entries, entry)
	}

	if err := scanner.Err(); err != nil {
		return []models.Entry{}, fmt.Errorf("scan: %w", err)
	}

	return entries, nil
}
