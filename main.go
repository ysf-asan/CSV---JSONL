package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// flattenJSON flattens a nested JSON object into a map with dot notation keys
func flattenJSON(obj map[string]interface{}, prefix string, result map[string]interface{}) {
	for key, value := range obj {
		newKey := key
		if prefix != "" {
			newKey = prefix + "_" + key
		}

		switch v := value.(type) {
		case map[string]interface{}:
			flattenJSON(v, newKey, result)
		case []interface{}:
			// Convert arrays to strings for CSV compatibility
			jsonBytes, err := json.Marshal(v)
			if err != nil {
				result[newKey] = fmt.Sprintf("%v", v)
			} else {
				result[newKey] = string(jsonBytes)
			}
		default:
			result[newKey] = value
		}
	}
}

// discoverSchema discovers all possible keys from JSONL file
func discoverSchema(filePath string) (map[string]bool, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	schema := make(map[string]bool)
	scanner := bufio.NewScanner(file)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			// Skip invalid JSON lines but log warning
			log.Printf("Warning: Skipping invalid JSON at line %d: %v", lineNum, err)
			continue
		}

		flattened := make(map[string]interface{})
		flattenJSON(obj, "", flattened)

		for key := range flattened {
			schema[key] = true
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return schema, nil
}

// convertJsonlToCsv converts JSONL file to CSV file
func convertJsonlToCsv(inputPath, outputPath string) error {
	// Two-pass approach: First discover schema
	log.Println("Discovering schema from JSONL file...")
	schema, err := discoverSchema(inputPath)
	if err != nil {
		return fmt.Errorf("schema discovery failed: %w", err)
	}

	// Convert schema map to sorted header list
	headers := make([]string, 0, len(schema))
	for key := range schema {
		headers = append(headers, key)
	}
	sort.Strings(headers)

	if len(headers) == 0 {
		return fmt.Errorf("no valid JSON objects found in input file")
	}

	log.Printf("Discovered %d unique columns", len(headers))

	// Open input file
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inputFile.Close()

	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Create CSV writer
	csvWriter := csv.NewWriter(outputFile)
	defer csvWriter.Flush()

	// Write header
	if err := csvWriter.Write(headers); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Create channels for pipeline
	jobs := make(chan string, 100)
	results := make(chan map[string]interface{}, 100)
	
	// Separate WaitGroups for producers (reader + workers) and writer
	var producerWg sync.WaitGroup
	var writerWg sync.WaitGroup

	// Create header map for fast lookup
	headerMap := make(map[string]int)
	for i, h := range headers {
		headerMap[h] = i
	}

	// Reader goroutine: Read lines from file
	producerWg.Add(1)
	go func() {
		defer producerWg.Done()
		defer close(jobs)

		scanner := bufio.NewScanner(inputFile)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				jobs <- line
			}
		}

		if err := scanner.Err(); err != nil {
			log.Fatalf("Error reading input file: %v", err)
		}
	}()

	// Worker goroutines: Parse JSON and flatten
	numWorkers := 4
	for i := 0; i < numWorkers; i++ {
		producerWg.Add(1)
		go func() {
			defer producerWg.Done()

			for line := range jobs {
				var obj map[string]interface{}
				if err := json.Unmarshal([]byte(line), &obj); err != nil {
					log.Printf("Warning: Failed to parse JSON line: %v", err)
					continue
				}

				flattened := make(map[string]interface{})
				flattenJSON(obj, "", flattened)

				results <- flattened
			}
		}()
	}

	// Writer goroutine: Write results to CSV
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()

		for result := range results {
			row := make([]string, len(headers))
			for key, value := range result {
				if idx, exists := headerMap[key]; exists {
					if value == nil {
						row[idx] = ""
					} else {
						row[idx] = fmt.Sprintf("%v", value)
					}
				}
			}

			if err := csvWriter.Write(row); err != nil {
				log.Fatalf("Failed to write CSV row: %v", err)
			}
		}
	}()

	// Close results channel when all producers (reader + workers) are done
	go func() {
		producerWg.Wait()
		close(results)
	}()

	// Wait for all processing to complete (reader, workers, writer)
	producerWg.Wait()
	writerWg.Wait()

	log.Printf("Successfully converted JSONL to CSV: %s -> %s", inputPath, outputPath)
	return nil
}

// autoParseType attempts to parse a string to its most appropriate type
func autoParseType(s string) interface{} {
	s = strings.TrimSpace(s)

	// Empty string
	if s == "" {
		return ""
	}

	// Try boolean
	if b, err := strconv.ParseBool(s); err == nil {
		return b
	}

	// Try integer first (for whole numbers)
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}

	// Try float (for decimal numbers)
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		// If the float can be represented as an integer, return as int
		if f == float64(int64(f)) {
			return int64(f)
		}
		return f
	}

	// Return as string
	return s
}

// convertCsvToJsonl converts CSV file to JSONL file
func convertCsvToJsonl(inputPath, outputPath string) error {
	// Open input file
	inputFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inputFile.Close()

	// Create output file
	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outputFile.Close()

	// Create CSV reader
	csvReader := csv.NewReader(inputFile)

	// Read header
	headers, err := csvReader.Read()
	if err != nil {
		return fmt.Errorf("failed to read CSV header: %w", err)
	}

	if len(headers) == 0 {
		return fmt.Errorf("CSV file has no headers")
	}

	log.Printf("Reading CSV with %d columns", len(headers))

	// Create channels for pipeline
	jobs := make(chan []string, 100)
	results := make(chan map[string]interface{}, 100)
	
	// Separate WaitGroups for producers (reader + workers) and writer
	var producerWg sync.WaitGroup
	var writerWg sync.WaitGroup

	// Reader goroutine: Read CSV rows
	producerWg.Add(1)
	go func() {
		defer producerWg.Done()
		defer close(jobs)

		for {
			record, err := csvReader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				log.Fatalf("Error reading CSV record: %v", err)
			}
			jobs <- record
		}
	}()

	// Worker goroutines: Convert CSV rows to maps with type inference
	numWorkers := 4
	for i := 0; i < numWorkers; i++ {
		producerWg.Add(1)
		go func() {
			defer producerWg.Done()

			for record := range jobs {
				obj := make(map[string]interface{})

				for i, header := range headers {
					var value interface{}
					if i < len(record) {
						value = autoParseType(record[i])
					} else {
						value = ""
					}
					obj[header] = value
				}

				results <- obj
			}
		}()
	}

	// Writer goroutine: Convert maps to JSONL and write to file
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()

		for result := range results {
			jsonBytes, err := json.Marshal(result)
			if err != nil {
				log.Fatalf("Failed to marshal JSON: %v", err)
			}

			if _, err := outputFile.Write(jsonBytes); err != nil {
				log.Fatalf("Failed to write to output file: %v", err)
			}

			if _, err := outputFile.WriteString("\n"); err != nil {
				log.Fatalf("Failed to write newline: %v", err)
			}
		}
	}()

	// Close results channel when all producers (reader + workers) are done
	go func() {
		producerWg.Wait()
		close(results)
	}()

	// Wait for all processing to complete (reader, workers, writer)
	producerWg.Wait()
	writerWg.Wait()

	log.Printf("Successfully converted CSV to JSONL: %s -> %s", inputPath, outputPath)
	return nil
}

func main() {
	// Check command line arguments
	if len(os.Args) != 3 {
		log.Fatal("Usage: datamorph input.file output.file")
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]

	// Get file extensions
	inputExt := strings.ToLower(filepath.Ext(inputPath))
	outputExt := strings.ToLower(filepath.Ext(outputPath))

	// Determine conversion direction
	if inputExt == ".jsonl" && outputExt == ".csv" {
		if err := convertJsonlToCsv(inputPath, outputPath); err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}
	} else if inputExt == ".csv" && outputExt == ".jsonl" {
		if err := convertCsvToJsonl(inputPath, outputPath); err != nil {
			log.Fatalf("Conversion failed: %v", err)
		}
	} else {
		log.Fatalf("Unsupported file format combination: %s -> %s\nSupported: .jsonl -> .csv or .csv -> .jsonl", inputExt, outputExt)
	}
}
