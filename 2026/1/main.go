package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	
	b, err := os.Open("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer b.Close()

	r := bufio.NewScanner(b)

	ids := []int{}

	for r.Scan() {
		line := r.Text()
		nr, _ := strconv.Atoi(line)
		ids = append(ids, nr)

	}


	type idValue struct {
		id    int
		value int
	}

	idValues := []idValue{}

	for _, nr := range ids {
		found := false
		for i := range idValues {
			if idValues[i].id == nr {
				idValues[i].value++
				found = true
				break
			}
		}
		if !found {
			idValues = append(idValues, idValue{id: nr, value: 1})
		}
	}
	sort.Slice(idValues, func(i, j int) bool {
		return idValues[i].value > idValues[j].value
	})

	for i := 0; i < 3 && i < len(idValues); i++ {
		fmt.Println("Top", i+1, "number: ", idValues[i].id, "with count: ", idValues[i].value)
	}

	fmt.Println("Multiplied: ", idValues[0].id*idValues[1].id*idValues[2].id)

	fmt.Println("Lowest 3 mulitplied: ", idValues[len(idValues)-1].id*idValues[len(idValues)-2].id*idValues[len(idValues)-3].id)
}

