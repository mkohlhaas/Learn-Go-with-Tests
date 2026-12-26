package main

import (
	"context"
	"fmt"
	"time"
)

// fetchDatabaseData simulates a slow database query that honors context cancellation.
func fetchDatabaseData(ctx context.Context) (string, error) {
	// Simulate a database query that takes 3 seconds to complete
	dbQueryDuration := 3 * time.Second

	select {
	case <-time.After(dbQueryDuration):
		// The query completed successfully before the context timed out
		return "Successfully fetched data from database!", nil

	case <-ctx.Done():
		// The context timed out or was manually canceled before the query finished
		return "", ctx.Err()
	}
}

func main() {
	parent := context.Background()

	{
		fmt.Println("===========")
		fmt.Println("With Cancel")
		fmt.Println("===========")
		fmt.Println()

		ctx, cancel := context.WithCancel(parent)

		go func() {
			defer cancel()
			fmt.Println("Sleeping for a second ... 😪")
			time.Sleep(1 * time.Second)
		}()

		<-ctx.Done()
		fmt.Println("Slept for a second!")
	}

	{
		fmt.Println()
		fmt.Println("============")
		fmt.Println("With Timeout")
		fmt.Println("============")
		fmt.Println()

		ctx, cancel := context.WithTimeout(parent, time.Second)
		defer cancel()
		<-ctx.Done()
		fmt.Println("Context timed out after a second!")
	}

	{
		fmt.Println()
		fmt.Println("==========================")
		fmt.Println("Starting database query...")
		fmt.Println("==========================")
		fmt.Println()

		// Create a base context and wrap it with a 2-second timeout.
		// Since our simulated query takes 3 seconds, this will trigger a timeout.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

		// Always defer the cancel function. This releases resources associated
		// with the context as soon as this *function (main)* (not block) finishes,
		// preventing resource leaks.
		defer cancel()

		startTime := time.Now()

		// Pass the context as the first argument to the concurrent/slow function
		data, err := fetchDatabaseData(ctx)
		// Handle the result or the timeout error
		if err != nil {
			fmt.Printf("Error: %v (Took: %v)\n", err, time.Since(startTime).Round(time.Millisecond))
			return
		}

		fmt.Printf("Success: %s (Took: %v)\n", data, time.Since(startTime).Round(time.Millisecond))
	}
}
