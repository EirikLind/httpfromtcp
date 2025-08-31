package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, openErr := os.Open("messages.txt")
	if openErr != nil {
		log.Fatal("Unable to open file 'messages.txt'")
	}

	byte_slice := [8]byte{}
	current_line := make([]byte, 128)
	next_line := make([]byte, 128)
	bytes_read_counter := 0

	for {
		read_bytes, readErr := file.ReadAt(byte_slice[:], int64(bytes_read_counter))
		if read_bytes == 0 {
			break
		}

		bytes_read_counter += read_bytes
		// Need to get the current non zero index as we're adding chunks together now
		current_line_pos := lastNonZeroIndex(&current_line)
		next_line_pos := lastNonZeroIndex(&next_line)
		addToNextLine := false

		for _, b := range byte_slice[:read_bytes] {
			// If current byte is line break, start writing to next line
			if b == '\n' {
				addToNextLine = true
				continue
			}

			if addToNextLine {
				next_line_pos++
				ensureBufferSize(&next_line, current_line_pos)
				next_line[next_line_pos] = b
			} else {
				current_line_pos++
				ensureBufferSize(&current_line, current_line_pos)
				current_line[current_line_pos] = b
			}
		}

		if addToNextLine {
			fmt.Printf("read: %s\n", current_line)
			copy(current_line, next_line)
			next_line = make([]byte, 128)
		}

		if readErr == io.EOF {
			// This should be improved, somehow. Check if slice is empty
			if lastNonZeroIndex(&current_line) >= 0 {
				fmt.Printf("read: %s\n", current_line)
			}
			break
		}
		if readErr != nil {
			log.Fatal("Unable to read file")
			break
		}
	}
}

func lastNonZeroIndex(slice *[]byte) int {
	derefSlice := *slice
	for i := len(derefSlice) - 1; i >= 0; i-- {
		if derefSlice[i] != 0 {
			return i
		}
	}
	return -1
}

// Ensure the buffer is big enough, if not double it
func ensureBufferSize(slice *[]byte, neededSize int) {
	if neededSize >= len(*slice) {
		newSlice := make([]byte, (neededSize+1)*2)
		copy(newSlice, *slice)
		*slice = newSlice
	}
}
