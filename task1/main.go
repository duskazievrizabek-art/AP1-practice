package main

import (
	"fmt"
	"io"

	"github.com/duskazievrizabek-art/AP1-practice/task1/loan"
)

func main() {
	count := 0
	valid := 0
	invalid := 0
	total := 0
	maxFee := 0

	defer func() {
		fmt.Printf("Summary: %d loans, %d valid, %d invalid, total fees %d KZT, max fee %d KZT\n",
			count, valid, invalid, total, maxFee)
	}()

	for {
		var period, kept int
		_, err := fmt.Scan(&period, &kept)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("input error: expected integer")
			return
		}

		count++

		ok, msg := loan.ValidatePeriod(period)
		if !ok {
			invalid++
			fmt.Printf("#%d period=%d: invalid (%s)\n", count, period, msg)
			continue
		}
		valid++

		late := kept - period
		if late <= 0 {
			fmt.Printf("#%d period=%d kept=%d: on time, fee 0 KZT\n", count, period, kept)
			continue
		}

		fee := loan.LateFee(late)
		total += fee
		if fee > maxFee {
			maxFee = fee
		}
		fmt.Printf("#%d period=%d kept=%d: %d days late, fee %d KZT\n", count, period, kept, late, fee)
	}
}
