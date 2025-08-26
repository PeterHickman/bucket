package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
)

type int_range struct {
	start float64
	end   float64
}

func (i int_range) in(value float64) bool {
	return i.start <= value && value < i.end
}

var number_of_buckets int
var numbers []float64
var min = 0.0
var max = 0.0
var first_number = true

func init() {
	var n = flag.Int("number", 10, "The number of buckets to create")
	flag.Parse()

	if *n < 2 {
		log.Fatal("No sense in less than 2 buckets")
	}

	number_of_buckets = *n
}

func add_a_value(value float64) {
	numbers = append(numbers, value)
	if first_number {
		min = value
		max = value
		first_number = false
	} else {
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
}

func values_from_stdin() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		f, err := strconv.ParseFloat(scanner.Text(), 64)
		if err == nil {
			add_a_value(f)
		}
	}
}

func values_from_args() {
	for i := 0; i < len(flag.Args()); i++ {
		f, err := strconv.ParseFloat(flag.Arg(i), 64)
		if err == nil {
			add_a_value(f)
		}
	}
}

func main() {
	if len(flag.Args()) == 0 {
		values_from_stdin()
	} else {
		values_from_args()
	}

	interval := (max - min) / float64(number_of_buckets)

	buckets := make([]int, number_of_buckets)
	labels := make([]string, number_of_buckets)
	ranges := map[int]int_range{}

	start_from := min
	for i := 0; i < number_of_buckets; i++ {
		ranges[i] = int_range{start_from, start_from + interval}
		labels[i] = fmt.Sprintf("%f...%f", start_from, start_from+interval)

		start_from += interval
	}

	for _, f := range numbers {
		found := false
		for i, r := range ranges {
			if r.in(f) {
				buckets[i] += 1
				found = true
				break
			}
		}
		if found == false {
			buckets[len(buckets)-1] += 1
		}
	}

	for i := 0; i < number_of_buckets; i++ {
		fmt.Printf("%s,%d\n", labels[i], buckets[i])
	}
}
