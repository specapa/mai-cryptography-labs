package main

import (
	"fmt"
	"sort"

	"lab4/roots"
)

const upperModulus = 100000

func runRoots() error {
	var rings, total, largest, largestModulus uint64

	for modulus := uint64(2); modulus <= upperModulus; modulus++ {
		var count uint64
		var examples []uint64
		err := roots.Visit(modulus, func(root uint64) {
			count++
			if modulus <= 12 {
				examples = append(examples, root)
			}
		})
		if err != nil {
			return err
		}
		if modulus <= 12 {
			sort.Slice(examples, func(i, j int) bool { return examples[i] < examples[j] })
			fmt.Printf("n=%d: %v\n", modulus, examples)
		}
		if count > 0 {
			rings++
			total += count
			if count > largest {
				largest, largestModulus = count, modulus
			}
		}
	}
	fmt.Printf("n=2..%d: %d rings with primitive roots, %d roots in total\n", upperModulus, rings, total)
	fmt.Printf("Largest count: %d roots at n=%d\n", largest, largestModulus)
	return nil
}

func printRoots(modulus uint64) error {
	var all []uint64
	if err := roots.Visit(modulus, func(root uint64) { all = append(all, root) }); err != nil {
		return err
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	fmt.Printf("n=%d: %v\n", modulus, all)
	return nil
}
