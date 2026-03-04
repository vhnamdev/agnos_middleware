package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	token := flag.String("token", "", "JWT Bearer Token for authorization")
	flag.Parse()

	if *token == "" {
		fmt.Println("Error: Please provide a token")
		fmt.Println("Example: You can use postman to call api login and get access token from that")
		fmt.Println("After get token, run command go run main.go -token= your token")
		os.Exit(1)
	}

	url := "http://localhost:8080/api/v1/patients/search"
	totalRequests := 10000
	concurrency := 100

	var successCount, tooManyReqCount, failCount int32
	var wg sync.WaitGroup

	ch := make(chan struct{}, concurrency)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	startTime := time.Now()

	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		ch <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-ch }()

			req, _ := http.NewRequest("GET", url, nil)

			req.Header.Set("Authorization", "Bearer "+*token)

			resp, err := client.Do(req)
			if err != nil {
				atomic.AddInt32(&failCount, 1)
				return
			}

			defer resp.Body.Close()
			switch resp.StatusCode {

			case http.StatusOK:
				atomic.AddInt32(&successCount, 1)

			case http.StatusTooManyRequests:
				atomic.AddInt32(&tooManyReqCount, 1)

			default:
				if atomic.LoadInt32(&failCount) == 0 {
					fmt.Printf("Request failed with status code: %d\n", resp.StatusCode)
				}
				atomic.AddInt32(&failCount, 1)
			}
		}()
	}

	wg.Wait()

	fmt.Printf("Finished in: %v\n", time.Since(startTime))

	fmt.Printf("Success (200 OK): %d\n", successCount)

	fmt.Printf("Blocked by Rate Limit (429): %d\n", tooManyReqCount)

	fmt.Printf("Other errors (500/502...): %d\n", failCount)
}
