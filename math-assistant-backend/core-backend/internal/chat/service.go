package chat

import (
	"fmt"
	"net/http"
	"time"
)

func WaitForAIService(aiURL string,maxRetries int) error {
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	for i := 1; i <= maxRetries; i++ {
		resp, err := client.Get(aiURL + "/health")
		if err == nil {
			defer resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				fmt.Println("AI service ready")
				return nil
			}
		}
		fmt.Printf("Waiting for AI service... (%d/%d)\n", i, maxRetries)
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("AI service not available")
}
